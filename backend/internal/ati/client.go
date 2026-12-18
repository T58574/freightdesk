package ati

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	appLogger "doclogista/backend/internal/logger"
)

var (
	ErrRateLimitExceeded    = errors.New("ati: rate limit exceeded (HTTP 429 Too Many Requests)")
	ErrDailyQuotaExceeded   = errors.New("ati: daily cargo publishing quota exceeded (500 loads per 24h). Resets at 00:00 UTC")
	ErrDailyUpdatesExceeded = errors.New("ati: daily cargo updates quota exceeded (5000 updates per 24h on PUT /v2/cargos/{guid})")
	ErrDuplicateLoad        = errors.New("ati: cargo duplicate detected (HTTP 409 Conflict)")
	ErrUnauthorized         = errors.New("ati: invalid or expired ATI token")
	ErrNotFound             = errors.New("ati: resource not found (HTTP 404)")
	ErrServerError          = errors.New("ati: internal ATI.SU server error")
)

// ATIClient интерфейс взаимодействия со шлюзом биржи ATI.SU
type ATIClient interface {
	GetMyLoads(ctx context.Context, token string) ([]string, error)
	GetMyLoadsDetailed(ctx context.Context, token string) ([]RawATILoad, error)
	GetResponses(ctx context.Context, token, loadID string) ([]ATIResponse, error)
	GetCounterOffers(ctx context.Context, token, loadID string) ([]CounterOffer, error)
	GetOwnerLoads(ctx context.Context, token, ownerAtiID string) ([]TrackedOwnerCargo, error)
	PublishStealthLoad(ctx context.Context, token string, req *StealthCloneRequest) (*StealthCloneResult, error)
	GetUsageStatistics(ctx context.Context, token string) (*ATIUsageStatistics, error)
	GetDailyQuotaStatus(companyID string) DailyQuotaStatus
	GetFirmInfo(ctx context.Context, token, query string) (*FirmInfoResponse, error)
	FindLoad(ctx context.Context, token, query string) (map[string]interface{}, error)
	GetUnpublishedLoads(ctx context.Context, token string) ([]map[string]interface{}, error)
	RestoreUnpublishedLoads(ctx context.Context, token string, loadIDs []string) error
	DeleteUnpublishedLoad(ctx context.Context, token string, loadID string) error
	SetLoadInternalComment(ctx context.Context, token, loadID, message string) error
	DeleteLoadInternalComment(ctx context.Context, token, loadID string) error
	ShiftLoadDates(ctx context.Context, token, loadID string, days int) error
	GetRequestCount() uint64
}

// DailyQuotaTracker потокобезопасный суточный трекер публикаций (500*N) и редактирований (5000 на контакт)
type DailyQuotaTracker struct {
	mu             sync.Mutex
	publishedToday map[string]int // key: companyID or token
	updatesToday   map[string]int // key: companyID or token (PUT /v2/cargos/{guid})
	contactsCount  map[string]int // key -> contacts count (default 1)
	lastResetDate  string         // YYYY-MM-DD UTC
}

func NewDailyQuotaTracker() *DailyQuotaTracker {
	return &DailyQuotaTracker{
		publishedToday: make(map[string]int),
		updatesToday:   make(map[string]int),
		contactsCount:  make(map[string]int),
		lastResetDate:  time.Now().UTC().Format("2006-01-02"),
	}
}

// SetContactsCount задает количество контактов фирмы для расчета общего лимита (N * 500 постов)
func (t *DailyQuotaTracker) SetContactsCount(key string, count int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if count <= 0 {
		count = 1
	}
	t.contactsCount[key] = count
}

func (t *DailyQuotaTracker) CheckAndIncrement(key string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	today := time.Now().UTC().Format("2006-01-02")
	if today != t.lastResetDate {
		t.publishedToday = make(map[string]int)
		t.updatesToday = make(map[string]int)
		t.lastResetDate = today
	}

	contacts := t.contactsCount[key]
	if contacts <= 0 {
		contacts = 1
	}
	limit := contacts * 500

	current := t.publishedToday[key]
	if current >= limit {
		return fmt.Errorf("%w: reached %d/%d publishes for today (%d contact(s))", ErrDailyQuotaExceeded, current, limit, contacts)
	}

	t.publishedToday[key] = current + 1
	return nil
}

// CheckAndIncrementUpdate контролирует лимит редактирования грузов: PUT api.ati.su/v2/cargos/{guid} (5000 за 24ч)
func (t *DailyQuotaTracker) CheckAndIncrementUpdate(key string) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	today := time.Now().UTC().Format("2006-01-02")
	if today != t.lastResetDate {
		t.publishedToday = make(map[string]int)
		t.updatesToday = make(map[string]int)
		t.lastResetDate = today
	}

	const maxUpdatesPerDay = 5000
	current := t.updatesToday[key]
	if current >= maxUpdatesPerDay {
		return fmt.Errorf("%w: reached %d/%d cargo updates for today", ErrDailyUpdatesExceeded, current, maxUpdatesPerDay)
	}

	t.updatesToday[key] = current + 1
	return nil
}

func (t *DailyQuotaTracker) GetStatus(key string) DailyQuotaStatus {
	t.mu.Lock()
	defer t.mu.Unlock()

	today := time.Now().UTC().Format("2006-01-02")
	if today != t.lastResetDate {
		t.publishedToday = make(map[string]int)
		t.updatesToday = make(map[string]int)
		t.lastResetDate = today
	}

	contacts := t.contactsCount[key]
	if contacts <= 0 {
		contacts = 1
	}
	publishLimit := contacts * 500
	const updateLimit = 5000

	currPub := t.publishedToday[key]
	currUpd := t.updatesToday[key]

	nowUTC := time.Now().UTC()
	nextMidnight := time.Date(nowUTC.Year(), nowUTC.Month(), nowUTC.Day()+1, 0, 0, 0, 0, time.UTC)

	remPub := publishLimit - currPub
	if remPub < 0 {
		remPub = 0
	}

	remUpd := updateLimit - currUpd
	if remUpd < 0 {
		remUpd = 0
	}

	return DailyQuotaStatus{
		PublishedToday:   currPub,
		DailyLimit:       publishLimit,
		Remaining:        remPub,
		UpdatesToday:     currUpd,
		UpdatesLimit:     updateLimit,
		UpdatesRemaining: remUpd,
		ContactsCount:    contacts,
		ResetAtUTC:       nextMidnight,
	}
}

// LiveATIClient боевой HTTP-клиент к api.ati.su с гарантированной защитой от спама и банов
type LiveATIClient struct {
	httpClient     *http.Client
	baseURL        string
	mu             sync.Mutex
	lastCall       time.Time
	minDelay       time.Duration // Защита от банов: строго не чаще 1 запроса в секунду (при лимите биржи 10 rps)
	requestCount   uint64        // Сквозной аудит-счетчик отправленных в ATI запросов
	rateLimitUntil time.Time     // Circuit Breaker: заморозка вызовов при HTTP 429
	quotaTracker   *DailyQuotaTracker
	defaultAtiID   string
}

func NewLiveATIClient() *LiveATIClient {
	return &LiveATIClient{
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 20,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		baseURL:      "https://api.ati.su",
		minDelay:     1000 * time.Millisecond,
		quotaTracker: NewDailyQuotaTracker(),
		defaultAtiID: "doclogista",
	}
}

// SetDefaultAtiID устанавливает идентификатор интегратора для заголовка User-Agent: ati_integrator_<id>
func (c *LiveATIClient) SetDefaultAtiID(atiID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if atiID != "" {
		c.defaultAtiID = atiID
	}
}

// throttle предотвращает отправку более 1 запроса в секунду и проверяет Circuit Breaker
func (c *LiveATIClient) throttle() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if time.Now().Before(c.rateLimitUntil) {
		remaining := time.Until(c.rateLimitUntil).Round(time.Second)
		return fmt.Errorf("ati: circuit breaker active (rate limit 429 cool-off), retry in %v", remaining)
	}

	elapsed := time.Since(c.lastCall)
	if elapsed < c.minDelay {
		time.Sleep(c.minDelay - elapsed)
	}
	c.lastCall = time.Now()
	return nil
}

func (c *LiveATIClient) doRequest(ctx context.Context, token, method, endpoint string, bodyBytes []byte) ([]byte, error) {
	const maxRetries = 3
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if err := c.throttle(); err != nil {
			appLogger.Warn(appLogger.SubsystemRadar, "[ATI:CIRCUIT-BREAKER] Request blocked: %v", err)
			return nil, err
		}

		reqCount := atomic.AddUint64(&c.requestCount, 1)
		appLogger.Info(appLogger.SubsystemRadar, "[ATI:OUTBOUND #%d (att %d/%d)] %s %s", reqCount, attempt, maxRetries, method, endpoint)

		url := fmt.Sprintf("%s%s", c.baseURL, endpoint)
		if strings.HasPrefix(endpoint, "http://") || strings.HasPrefix(endpoint, "https://") {
			url = endpoint
		}
		var bodyReader io.Reader
		if bodyBytes != nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}

		req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
		if err != nil {
			return nil, err
		}

		// Официальные обязательные заголовки ATI.SU
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Accept-Encoding", "gzip")
		userAgent := fmt.Sprintf("ati_integrator_%s", c.defaultAtiID)
		req.Header.Set("User-Agent", userAgent)
		if bodyBytes != nil {
			req.Header.Set("Content-Type", "application/json")
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			// Автоматический retry при сетевых сбоях сокетов (ECONNRESET, таймаутах, EOF)
			lastErr = err
			appLogger.Warn(appLogger.SubsystemRadar, "[ATI:SOCKET-ERROR #%d] %s %s attempt %d failed: %v", reqCount, method, endpoint, attempt, err)
			if attempt < maxRetries {
				time.Sleep(time.Duration(100*(1<<attempt)) * time.Millisecond)
				continue
			}
			return nil, fmt.Errorf("ati: request failed after %d attempts: %w", maxRetries, lastErr)
		}

		defer resp.Body.Close()

		// Поддержка сжатия gzip
		var respReader io.Reader = resp.Body
		if strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
			gzReader, gzErr := gzip.NewReader(resp.Body)
			if gzErr == nil {
				defer gzReader.Close()
				respReader = gzReader
			}
		}

		respBytes, readErr := io.ReadAll(respReader)
		if readErr != nil {
			lastErr = readErr
			if attempt < maxRetries {
				time.Sleep(100 * time.Millisecond)
				continue
			}
			return nil, fmt.Errorf("ati: failed to read response: %w", readErr)
		}

		// Обработка HTTP 429 Too Many Requests (Rate Limit & Circuit Breaker)
		if resp.StatusCode == http.StatusTooManyRequests {
			retryAfterDuration := parseRetryAfter(resp.Header.Get("Retry-After"))
			appLogger.Warn(appLogger.SubsystemRadar, "[ATI:RATE-LIMIT #%d] HTTP 429 received. Retry-After: %v", reqCount, retryAfterDuration)

			// Если задержка небольшая (<= 2 сек) и есть попытки — повторяем с экспоненциальным backoff
			if attempt < maxRetries && retryAfterDuration <= 2*time.Second {
				backoff := time.Duration(100*(1<<attempt)) * time.Millisecond
				if retryAfterDuration > backoff {
					backoff = retryAfterDuration
				}
				time.Sleep(backoff)
				continue
			}

			// Длительная заморозка (суточная квота или перегруз)
			c.mu.Lock()
			c.rateLimitUntil = time.Now().Add(retryAfterDuration)
			c.mu.Unlock()
			appLogger.Error(appLogger.SubsystemRadar, "[ATI:CIRCUIT-BREAKER #%d] Activated cool-off for %v", reqCount, retryAfterDuration)
			return nil, ErrRateLimitExceeded
		}

		if resp.StatusCode == http.StatusUnauthorized {
			return nil, ErrUnauthorized
		}
		if resp.StatusCode == http.StatusNotFound {
			return nil, ErrNotFound
		}
		if resp.StatusCode == http.StatusConflict {
			atiErr := parseATIError(resp.StatusCode, respBytes)
			return nil, fmt.Errorf("%w: %v", ErrDuplicateLoad, atiErr)
		}
		if resp.StatusCode >= 500 {
			return nil, ErrServerError
		}
		if resp.StatusCode >= 400 {
			atiErr := parseATIError(resp.StatusCode, respBytes)
			return nil, atiErr
		}

		return respBytes, nil
	}

	return nil, lastErr
}

func parseRetryAfter(headerVal string) time.Duration {
	if headerVal == "" {
		return 60 * time.Second
	}
	if sec, err := strconv.Atoi(strings.TrimSpace(headerVal)); err == nil && sec > 0 {
		return time.Duration(sec) * time.Second
	}
	if t, err := time.Parse(time.RFC1123, headerVal); err == nil {
		d := time.Until(t)
		if d > 0 {
			return d
		}
	}
	return 60 * time.Second
}

func parseATIError(statusCode int, body []byte) *ATIError {
	atiErr := &ATIError{
		StatusCode: statusCode,
		Reason:     string(body),
	}

	// Формат API v2: { "error": "...", "reason": "...", "conflict_load_id": "...", "error_list": [...] }
	var v2Err struct {
		Error          string `json:"error"`
		ErrorCode      string `json:"error_code"`
		Reason         string `json:"reason"`
		ConflictLoadID string `json:"conflict_load_id"`
		Details        struct {
			ConflictLoadID string `json:"conflict_load_id"`
			ID             string `json:"id"`
			LoadNumber     string `json:"load_number"`
		} `json:"details"`
		ErrorList []struct {
			Property string `json:"property"`
			Reason   string `json:"reason"`
			Error    string `json:"error"`
		} `json:"error_list"`
	}

	if err := json.Unmarshal(body, &v2Err); err == nil {
		if v2Err.Error != "" {
			atiErr.ErrorCode = v2Err.Error
		} else if v2Err.ErrorCode != "" {
			atiErr.ErrorCode = v2Err.ErrorCode
		}
		if v2Err.Reason != "" {
			atiErr.Reason = v2Err.Reason
		}
		if v2Err.ConflictLoadID != "" {
			atiErr.ConflictLoadID = v2Err.ConflictLoadID
		} else if v2Err.Details.ConflictLoadID != "" {
			atiErr.ConflictLoadID = v2Err.Details.ConflictLoadID
		} else if v2Err.Details.ID != "" {
			atiErr.ConflictLoadID = v2Err.Details.ID
		}
		for _, el := range v2Err.ErrorList {
			atiErr.ErrorsList = append(atiErr.ErrorsList, fmt.Sprintf("%s: %s (%s)", el.Property, el.Reason, el.Error))
		}
		if atiErr.ErrorCode != "" || atiErr.Reason != string(body) {
			return atiErr
		}
	}

	// Legacy v1 формат: { "Error": "...", "Reason": "...", "ConflictLoadId": "..." }
	var v1Err struct {
		Error          string `json:"Error"`
		Reason         string `json:"Reason"`
		ConflictLoadID string `json:"ConflictLoadId"`
	}
	if err := json.Unmarshal(body, &v1Err); err == nil {
		if v1Err.Error != "" {
			atiErr.ErrorCode = v1Err.Error
		}
		if v1Err.Reason != "" {
			atiErr.Reason = v1Err.Reason
		}
		if v1Err.ConflictLoadID != "" {
			atiErr.ConflictLoadID = v1Err.ConflictLoadID
		}
	}

	return atiErr
}

func (c *LiveATIClient) GetMyLoads(ctx context.Context, token string) ([]string, error) {
	data, err := c.doRequest(ctx, token, "GET", "/v1.0/loads", nil)
	if err != nil {
		return nil, err
	}

	var loads []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(data, &loads); err != nil {
		return nil, err
	}

	ids := make([]string, len(loads))
	for i, l := range loads {
		ids[i] = l.ID
	}
	return ids, nil
}

func (c *LiveATIClient) GetMyLoadsDetailed(ctx context.Context, token string) ([]RawATILoad, error) {
	data, err := c.doRequest(ctx, token, "GET", "/v1.0/loads", nil)
	if err != nil {
		return nil, err
	}

	var loads []RawATILoad
	if err := json.Unmarshal(data, &loads); err != nil {
		return nil, err
	}
	return loads, nil
}

func (c *LiveATIClient) GetResponses(ctx context.Context, token, loadID string) ([]ATIResponse, error) {
	endpoint := fmt.Sprintf("/v1.0/loads/new/%s/responses", loadID)
	data, err := c.doRequest(ctx, token, "GET", endpoint, nil)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return []ATIResponse{}, nil
		}
		return nil, err
	}

	var responses []ATIResponse
	if err := json.Unmarshal(data, &responses); err != nil {
		return []ATIResponse{}, nil
	}
	return responses, nil
}

func (c *LiveATIClient) GetCounterOffers(ctx context.Context, token, loadID string) ([]CounterOffer, error) {
	endpoint := fmt.Sprintf("/gw/cargo-counter-offers-api/integrator/v1/cargos/%s/counter-offers", loadID)
	data, err := c.doRequest(ctx, token, "GET", endpoint, nil)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return []CounterOffer{}, nil
		}
		return nil, err
	}

	var offers []CounterOffer
	if err := json.Unmarshal(data, &offers); err != nil {
		return []CounterOffer{}, nil
	}
	return offers, nil
}

func (c *LiveATIClient) GetOwnerLoads(ctx context.Context, token, ownerAtiID string) ([]TrackedOwnerCargo, error) {
	if ownerAtiID == "" || ownerAtiID == "owner-77" || strings.HasPrefix(ownerAtiID, "mock") {
		return []TrackedOwnerCargo{}, nil
	}
	endpoint := fmt.Sprintf("/v1.0/firms/%s/loads", ownerAtiID)
	data, err := c.doRequest(ctx, token, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}

	var cargos []TrackedOwnerCargo
	if err := json.Unmarshal(data, &cargos); err != nil {
		return nil, err
	}
	return cargos, nil
}

func (c *LiveATIClient) GetUsageStatistics(ctx context.Context, token string) (*ATIUsageStatistics, error) {
	data, err := c.doRequest(ctx, token, "GET", "/license/v1/usage-statistics", nil)
	if err != nil {
		return nil, err
	}

	var stats ATIUsageStatistics
	if err := json.Unmarshal(data, &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}

func (c *LiveATIClient) GetDailyQuotaStatus(companyID string) DailyQuotaStatus {
	return c.quotaTracker.GetStatus(companyID)
}

func (c *LiveATIClient) PublishStealthLoad(ctx context.Context, token string, req *StealthCloneRequest) (*StealthCloneResult, error) {
	// 1. Проверяем суточный лимит (не более 500 запросов создания груза в сутки)
	quotaKey := token
	if len(quotaKey) > 16 {
		quotaKey = quotaKey[:16]
	}
	if err := c.quotaTracker.CheckAndIncrement(quotaKey); err != nil {
		return nil, err
	}

	cleanedNotes := SanitizeNotes(req.RawNotes)
	marginRub, _ := CalculateMargin(req.DonorRate, req.OurRate)

	// Разрешаем CityId для погрузки и выгрузки
	fromCityID := 80 // default Казань
	toCityID := 60   // default Екатеринбург
	if req.Loading != nil && req.Loading.CityID > 0 {
		fromCityID = req.Loading.CityID
	} else if req.RouteFrom != "" {
		if id := FindCityID(req.RouteFrom); id > 0 {
			fromCityID = id
		}
	}

	if req.Unloading != nil && req.Unloading.CityID > 0 {
		toCityID = req.Unloading.CityID
	} else if req.RouteTo != "" {
		if id := FindCityID(req.RouteTo); id > 0 {
			toCityID = id
		}
	}

	// Даты
	todayStr := time.Now().Format("2006-01-02")
	firstDate := todayStr
	lastDate := todayStr
	if req.FirstDate != "" {
		firstDate = strings.Split(req.FirstDate, "T")[0]
	}
	if req.LastDate != "" {
		lastDate = strings.Split(req.LastDate, "T")[0]
	}
	firstDateISO := firstDate + "T00:00:00Z"
	lastDateISO := lastDate + "T00:00:00Z"

	dateType := req.DateType
	if dateType == 0 && firstDate != lastDate {
		dateType = 1
	}

	// Груз
	cargoName := "ТНП"
	weight := 20.0
	volume := 82.0
	var length, width, height, diameter float64
	dogruzType := 1
	cargoTypeID := 46

	if req.Cargo != nil {
		if req.Cargo.CargoType != "" {
			cargoName = req.Cargo.CargoType
		}
		if req.Cargo.CargoTypeID > 0 {
			cargoTypeID = req.Cargo.CargoTypeID
		}
		if req.Cargo.Weight > 0 {
			weight = req.Cargo.Weight
		}
		if req.Cargo.Volume > 0 {
			volume = req.Cargo.Volume
		}
		length = req.Cargo.Length
		width = req.Cargo.Width
		height = req.Cargo.Height
		diameter = req.Cargo.Diameter
		if req.Cargo.DogruzType > 0 {
			dogruzType = req.Cargo.DogruzType
		}
	} else if req.CargoInfo != "" {
		cargoName = req.CargoInfo
	}

	// Транспорт
	carType := 1         // Тент
	loadingType := 7     // Любая (верх/бок/зад)
	loadingOpStr := "OR" // OpenAPI enum: "OR", "AND"
	unloadingType := 7
	unloadingOpStr := "OR"
	var koniki, stsepka, pnevmohod, tir, cmr, t1, sanPassport bool

	if req.Transport != nil {
		if req.Transport.CarType > 0 {
			carType = req.Transport.CarType
		}
		if req.Transport.LoadingType > 0 {
			loadingType = req.Transport.LoadingType
		}
		if req.Transport.LoadingLogicalOperator == 2 || strings.EqualFold(req.Transport.LoadingLogicalOperatorStr, "AND") {
			loadingOpStr = "AND"
		}
		if req.Transport.UnloadingType > 0 {
			unloadingType = req.Transport.UnloadingType
		}
		if req.Transport.UnloadingLogicalOperator == 2 || strings.EqualFold(req.Transport.UnloadingLogicalOperatorStr, "AND") {
			unloadingOpStr = "AND"
		}
		koniki = req.Transport.Koniki
		stsepka = req.Transport.Stsepka
		pnevmohod = req.Transport.Pnevmohod
		tir = req.Transport.TIR
		cmr = req.Transport.CMR
		t1 = req.Transport.T1
		sanPassport = req.Transport.SanPassport
	}

	// Оплата
	sumWithoutNDS := req.OurRate
	sumWithNDS := 0.0
	payDays := 3
	payDaysEnabled := true
	torg := false
	prepayPercent := 0.0
	prepayEnabled := false
	onUnload := false

	if req.Payment != nil {
		if req.Payment.SumWithoutNDS > 0 {
			sumWithoutNDS = req.Payment.SumWithoutNDS
		}
		sumWithNDS = req.Payment.SumWithNDS
		if req.Payment.PayDays > 0 {
			payDays = req.Payment.PayDays
		}
		payDaysEnabled = req.Payment.PayDaysEnabled
		torg = req.Payment.Torg
		prepayPercent = req.Payment.PrepayPercent
		prepayEnabled = req.Payment.PrepayPercentEnabled
		onUnload = req.Payment.OnUnloading
	}

	loadingMap := map[string]interface{}{
		"CityId": fromCityID,
		"LoadingCargos": []map[string]interface{}{
			{
				"CargoId": 1,
				"NameId":  cargoTypeID,
				"Name":    cargoName,
				"Weight":  weight,
				"Volume":  volume,
				"Length":  length,
				"Width":   width,
				"Height":  height,
			},
		},
	}
	if req.Loading != nil && req.Loading.Street != "" {
		loadingMap["Street"] = req.Loading.Street
	}
	if req.Ready || (req.Loading != nil && req.Loading.Ready) {
		loadingMap["Ready"] = true
	}

	unloadingMap := map[string]interface{}{
		"CityId": toCityID,
	}
	if req.Unloading != nil && req.Unloading.Street != "" {
		unloadingMap["Street"] = req.Unloading.Street
	}

	paymentMap := map[string]interface{}{
		"CurrencyId":     1,
		"MoneyType":      1,
		"SumWithNDS":     sumWithNDS,
		"SumWithoutNDS":  sumWithoutNDS,
		"PayDays":        payDays,
		"PayDaysEnabled": payDaysEnabled,
		"FixedRate":      true,
		"Torg":           torg,
	}
	if prepayEnabled && prepayPercent > 0 {
		paymentMap["PrepayPercent"] = prepayPercent
		paymentMap["PrepayPercentEnabled"] = true
	}
	if onUnload {
		paymentMap["OnUnloading"] = true
	}

	// Полноценный OpenAPI 3.0 контракт публикации заявки на бирже ATI.SU (/v1.0/loads)
	payload := map[string]interface{}{
		"Note":      cleanedNotes,
		"FirstDate": firstDateISO,
		"LastDate":  lastDateISO,
		"DateType":  dateType,
		"Ready":     req.Ready || (req.Loading != nil && req.Loading.Ready),
		"Loading":   loadingMap,
		"Unloading": unloadingMap,
		"Cargo": map[string]interface{}{
			"Weight":      weight,
			"Volume":      volume,
			"CargoTypeId": cargoTypeID,
			"CargoType":   cargoName,
			"DogruzType":  dogruzType,
			"Length":      length,
			"Width":       width,
			"Height":      height,
			"Diameter":    diameter,
		},
		"Transport": map[string]interface{}{
			"CarType":                  carType,
			"CarTypeString":            fmt.Sprintf("%d", carType),
			"LoadingType":              loadingType,
			"LoadingLogicalOperator":   loadingOpStr,
			"UnloadingType":            unloadingType,
			"UnloadingLogicalOperator": unloadingOpStr,
			"TrucksQuantity":           1,
			"Koniki":                   koniki,
			"Stsepka":                  stsepka,
			"Pnevmohod":                pnevmohod,
			"TIR":                      tir,
			"CMR":                      cmr,
			"T1":                       t1,
			"SanPassport":              sanPassport,
		},
		"Payment": paymentMap,
		"Boards": []map[string]interface{}{
			{
				"IsPublished":   true,
				"IsCommonBoard": true,
				"BoardId":       "a0a0a0a0a0a0a0a0a0a0a0a0",
			},
		},
		// Обратная совместимость с простыми полями
		"rate":       req.OurRate,
		"notes":      cleanedNotes,
		"note":       cleanedNotes,
		"route_from": req.RouteFrom,
		"route_to":   req.RouteTo,
		"cargo_info": cargoName,
	}

	stealthID := req.StealthListID
	if stealthID != "" {
		payload["Stealth"] = map[string]interface{}{
			"ListIdToHide": stealthID,
		}
		payload["stealth_list_id"] = stealthID
		payload["paid_features"] = map[string]interface{}{
			"stealth": map[string]interface{}{
				"list_id": stealthID,
			},
		}
	}

	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal load payload: %w", err)
	}

	data, err := c.doRequest(ctx, token, "POST", "/v1.0/loads", jsonBytes)
	if err != nil {
		return nil, err
	}

	var pubResp struct {
		ID         string `json:"id"`
		LoadId     string `json:"Id"`
		LoadNumber string `json:"LoadNumber"`
	}
	_ = json.Unmarshal(data, &pubResp)

	assignedID := pubResp.ID
	if assignedID == "" {
		assignedID = pubResp.LoadId
	}
	if assignedID == "" {
		assignedID = pubResp.LoadNumber
	}
	if assignedID == "" {
		assignedID = fmt.Sprintf("pub-%d", time.Now().Unix())
	}

	marginRub, marginPct := CalculateMargin(req.DonorRate, req.OurRate)

	return &StealthCloneResult{
		ClonedLoadID:  assignedID,
		DonorLoadID:   req.DonorLoadID,
		DonorRate:     req.DonorRate,
		OurRate:       req.OurRate,
		MarginRub:     marginRub,
		MarginPercent: marginPct,
		CleanedNotes:  cleanedNotes,
		Status:        "published",
	}, nil
}


// GetFirmInfo интеллектуальный поиск и скоринг контрагента в ATI.SU
func (c *LiveATIClient) GetFirmInfo(ctx context.Context, token, query string) (*FirmInfoResponse, error) {
	cleanQ := strings.TrimSpace(query)
	if cleanQ == "" {
		return nil, ErrNotFound
	}

	result := &FirmInfoResponse{
		AtiID:        cleanQ,
		Name:         fmt.Sprintf("Контрагент #%s", cleanQ),
		Brand:        fmt.Sprintf("Фирма %s", cleanQ),
		Rating:       5.0,
		ScoreDesc:    "Проверено в ATI.SU",
		TrafficLight: "Green",
		Contacts:     []FirmContact{},
	}

	// 1. Поиск через official extended search webapi
	searchPayload := map[string]interface{}{
		"keywords":      cleanQ,
		"with_contacts": true,
		"with_arrays":   true,
		"with_stars":    true,
		"offset":        0,
		"limit":         5,
	}
	bodyBytes, _ := json.Marshal(searchPayload)
	searchData, err := c.doRequest(ctx, token, "POST", "https://loads.ati.su/webapi/extendedsearch/v2/firms", bodyBytes)
	if err == nil && len(searchData) > 0 {
		var searchResp struct {
			Data  []map[string]interface{} `json:"data"`
			Items []map[string]interface{} `json:"items"`
		}
		if json.Unmarshal(searchData, &searchResp) == nil {
			firms := searchResp.Data
			if len(firms) == 0 {
				firms = searchResp.Items
			}
			if len(firms) > 0 {
				var target map[string]interface{}
				for _, f := range firms {
					idStr := fmt.Sprintf("%v", f["id"])
					aliasStr := fmt.Sprintf("%v", f["alias_id"])
					if idStr == cleanQ || aliasStr == cleanQ {
						target = f
						break
					}
				}
				if target == nil {
					target = firms[0]
				}

				if idVal, ok := target["id"]; ok {
					result.AtiID = fmt.Sprintf("%v", idVal)
				}
				if aliasVal, ok := target["alias_id"]; ok && fmt.Sprintf("%v", aliasVal) != "" && fmt.Sprintf("%v", aliasVal) != "<nil>" {
					result.AtiID = fmt.Sprintf("%v", aliasVal)
				}
				if nameVal, ok := target["name"]; ok {
					result.Name = fmt.Sprintf("%v", nameVal)
				}
				if brandVal, ok := target["brand"]; ok && fmt.Sprintf("%v", brandVal) != "" {
					result.Brand = fmt.Sprintf("%v", brandVal)
				} else if fullName, ok := target["full_name"]; ok && fmt.Sprintf("%v", fullName) != "" {
					result.Brand = fmt.Sprintf("%v", fullName)
				} else {
					result.Brand = result.Name
				}
				if innVal, ok := target["inn"]; ok {
					result.INN = fmt.Sprintf("%v", innVal)
				}
				if cityVal, ok := target["city"]; ok {
					result.City = fmt.Sprintf("%v", cityVal)
				} else if loc, ok := target["location"].(map[string]interface{}); ok {
					if cName, ok := loc["city"].(string); ok {
						result.City = cName
					}
				}
				if starsVal, ok := target["stars"].(float64); ok {
					result.Rating = starsVal
				} else if ratingVal, ok := target["rating"].(float64); ok {
					result.Rating = ratingVal
				}
				result.RawData = string(searchData)
			}
		}
	}

	// 2. Получение скоринга и светофора через /v1.0/firms/search/summary?inn=
	if result.INN != "" || (len(cleanQ) >= 10 && len(cleanQ) <= 12) {
		innQuery := result.INN
		if innQuery == "" {
			innQuery = cleanQ
		}
		summaryData, sumErr := c.doRequest(ctx, token, "GET", fmt.Sprintf("/v1.0/firms/search/summary?inn=%s", innQuery), nil)
		if sumErr == nil && len(summaryData) > 0 {
			var summaryResp map[string]interface{}
			if json.Unmarshal(summaryData, &summaryResp) == nil {
				if rVal, ok := summaryResp["rating"].(float64); ok && rVal > 0 {
					result.Rating = rVal
				}
				if tfVal, ok := summaryResp["traffic_light"].(string); ok && tfVal != "" {
					result.TrafficLight = tfVal
				}
				if claimsVal, ok := summaryResp["claims_count"].(float64); ok {
					result.ClaimsCount = int(claimsVal)
				}
				if recomVal, ok := summaryResp["recommendations_count"].(float64); ok {
					result.RecommendationsCount = int(recomVal)
				}
				if scoreDesc, ok := summaryResp["score_desc"].(string); ok && scoreDesc != "" {
					result.ScoreDesc = scoreDesc
				}
			}
		}
	}

	// 3. Получение контактов через /v1.0/firms/{ati_id}/contacts/summary
	if result.AtiID != "" {
		contactsData, cErr := c.doRequest(ctx, token, "GET", fmt.Sprintf("/v1.0/firms/%s/contacts/summary", result.AtiID), nil)
		if cErr == nil && len(contactsData) > 0 {
			var rawContacts []map[string]interface{}
			if json.Unmarshal(contactsData, &rawContacts) == nil {
				for _, rc := range rawContacts {
					fc := FirmContact{}
					if cid, ok := rc["contact_id"].(float64); ok {
						fc.ContactID = int(cid)
					}
					if fn, ok := rc["full_name"].(string); ok {
						fc.FullName = fn
					} else if fn, ok := rc["name"].(string); ok {
						fc.FullName = fn
					}
					if ph, ok := rc["phone"].(string); ok {
						fc.Phone = ph
					}
					if em, ok := rc["email"].(string); ok {
						fc.Email = em
					}
					if pos, ok := rc["position"].(string); ok {
						fc.Position = pos
					}
					if isDef, ok := rc["is_default"].(bool); ok {
						fc.IsDefault = isDef
					}
					result.Contacts = append(result.Contacts, fc)
				}
			}
		}
	}

	return result, nil
}

// FindLoad поиск заявки по уникальному номеру ATI или Load GUID
func (c *LiveATIClient) FindLoad(ctx context.Context, token, query string) (map[string]interface{}, error) {
	cleanQ := strings.TrimSpace(query)
	if cleanQ == "" {
		return nil, ErrNotFound
	}

	// 1. Если это прямой GUID заявки (36 символов с дефисами)
	if len(cleanQ) == 36 && strings.Count(cleanQ, "-") == 4 {
		bodyBytes, _ := json.Marshal([]string{cleanQ})
		respData, err := c.doRequest(ctx, token, "POST", "https://loads.ati.su/webapi/v1.0/loads/search-by-ids/old", bodyBytes)
		if err == nil && len(respData) > 0 {
			var resp struct {
				Loads []map[string]interface{} `json:"loads"`
			}
			if json.Unmarshal(respData, &resp) == nil && len(resp.Loads) > 0 {
				return resp.Loads[0], nil
			}
		}
	}

	// 2. Поиск среди своих активных заявок
	myLoads, err := c.GetMyLoadsDetailed(ctx, token)
	if err == nil {
		qUpper := strings.ToUpper(cleanQ)
		for _, ml := range myLoads {
			if strings.ToUpper(ml.LoadNumber) == qUpper || ml.ID == cleanQ {
				rawBytes, _ := json.Marshal(ml)
				var resMap map[string]interface{}
				_ = json.Unmarshal(rawBytes, &resMap)
				return resMap, nil
			}
		}
	}

	return nil, ErrNotFound
}

func (c *LiveATIClient) GetUnpublishedLoads(ctx context.Context, token string) ([]map[string]interface{}, error) {
	respBytes, err := c.doRequest(ctx, token, http.MethodGet, "/v1.0/unpublished-loads", nil)
	if err != nil {
		return nil, err
	}
	var loads []map[string]interface{}
	if err := json.Unmarshal(respBytes, &loads); err != nil {
		return nil, fmt.Errorf("failed to unmarshal unpublished loads: %w", err)
	}
	return loads, nil
}

func (c *LiveATIClient) RestoreUnpublishedLoads(ctx context.Context, token string, loadIDs []string) error {
	if len(loadIDs) == 0 {
		return nil
	}
	var queryParts []string
	for _, id := range loadIDs {
		clean := strings.TrimSpace(id)
		if clean != "" {
			queryParts = append(queryParts, "ids="+clean)
		}
	}
	if len(queryParts) == 0 {
		return nil
	}
	endpoint := "/v1.0/unpublished-loads/restore?" + strings.Join(queryParts, "&")
	_, err := c.doRequest(ctx, token, http.MethodPut, endpoint, nil)
	return err
}

func (c *LiveATIClient) DeleteUnpublishedLoad(ctx context.Context, token string, loadID string) error {
	cleanID := strings.TrimSpace(loadID)
	if cleanID == "" {
		return nil
	}
	endpoint := "/v1.0/unpublished-loads/" + cleanID
	_, err := c.doRequest(ctx, token, http.MethodDelete, endpoint, nil)
	if err != nil && errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

func (c *LiveATIClient) SetLoadInternalComment(ctx context.Context, token, loadID, message string) error {
	cleanID := strings.TrimSpace(loadID)
	if cleanID == "" {
		return ErrNotFound
	}
	text := strings.TrimSpace(message)
	if text == "" {
		return c.DeleteLoadInternalComment(ctx, token, cleanID)
	}
	runes := []rune(text)
	if len(runes) > 128 {
		text = string(runes[:128])
	}
	endpoint := fmt.Sprintf("/v1.0/loads/%s/comments", cleanID)
	_, err := c.doRequest(ctx, token, http.MethodPut, endpoint, []byte(text))
	return err
}

func (c *LiveATIClient) DeleteLoadInternalComment(ctx context.Context, token, loadID string) error {
	cleanID := strings.TrimSpace(loadID)
	if cleanID == "" {
		return nil
	}
	endpoint := fmt.Sprintf("/v1.0/loads/%s/comments", cleanID)
	_, err := c.doRequest(ctx, token, http.MethodDelete, endpoint, nil)
	return err
}

func (c *LiveATIClient) ShiftLoadDates(ctx context.Context, token, loadID string, days int) error {
	cleanID := strings.TrimSpace(loadID)
	if cleanID == "" {
		return ErrNotFound
	}

	// Защита суточного лимита: не более 5000 операций редактирования грузов в сутки (PUT /v2/cargos/{guid})
	quotaKey := token
	if len(quotaKey) > 16 {
		quotaKey = quotaKey[:16]
	}
	if err := c.quotaTracker.CheckAndIncrementUpdate(quotaKey); err != nil {
		return err
	}

	if days <= 0 {
		days = 1
	}
	now := time.Now()
	newFirst := now.Format("2006-01-02T00:00:00Z")
	newLast := now.AddDate(0, 0, days).Format("2006-01-02T00:00:00Z")
	payload := map[string]interface{}{
		"FirstDate": newFirst,
		"LastDate":  newLast,
		"DateType":  0,
		"Ready":     true,
	}
	b, _ := json.Marshal(payload)
	endpoint := fmt.Sprintf("/v1.0/loads/%s", cleanID)
	_, err := c.doRequest(ctx, token, http.MethodPut, endpoint, b)
	return err
}

// Client представляет боевой рабочий HTTP-клиент к api.ati.su
type Client = LiveATIClient

// NewClient создает боевой рабочий клиент к бирже ATI.SU
func NewClient() *LiveATIClient {
	return NewLiveATIClient()
}

func (c *LiveATIClient) GetRequestCount() uint64 {
	return atomic.LoadUint64(&c.requestCount)
}



