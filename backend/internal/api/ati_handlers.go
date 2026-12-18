package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"doclogista/backend/internal/ati"
	appLogger "doclogista/backend/internal/logger"
	"doclogista/backend/internal/middleware"
	"doclogista/backend/internal/models"

	"github.com/go-chi/chi/v5"
)

// StealthCloneOrder клонирует заявку донора, вычищает прямые контакты, выставляет маржу и публикует
func (h *Handler) StealthCloneOrder(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	var req ati.StealthCloneRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON запрос")
		return
	}

	if req.DonorRate <= 0 || req.OurRate <= 0 || req.DonorLoadID == "" {
		respondError(w, http.StatusBadRequest, "missing_fields", "ID донора, ставка заказчика и ставка перевозчику обязательны")
		return
	}

	// 1. Очистка примечаний по правилам ATI.SU и извлечение конфиденциальных условий
	cleanedNotes, internalNotes := ati.SanitizeNoteDetailed(req.RawNotes)
	marginRub, marginPct := ati.CalculateMargin(req.DonorRate, req.OurRate)
	donorInternalComment := strings.TrimSpace(req.InternalComment)
	if donorInternalComment == "" {
		donorInternalComment = ati.BuildDonorInternalComment(
			req.DonorFirmName,
			req.DonorLogistName,
			req.DonorPhone,
			req.DonorEmail,
			req.DonorATIID,
			req.DonorRate,
			internalNotes,
		)
	}

	// Защита от дубликатов на бирже ATI: проверяем, не клонировалась ли уже эта заявка
	existingOrders, _ := h.storage.GetOrders(r.Context(), claims.CompanyID)
	for _, eo := range existingOrders {
		if eo.DonorLoadID == req.DonorLoadID {
			respondError(w, http.StatusConflict, "already_cloned", fmt.Sprintf("Заявка донора %s уже была клонирована ранее (№ %s). Повторное размещение дубликата заблокировано для защиты от штрафов биржи ATI.SU", req.DonorLoadID, eo.OrderNumber))
			return
		}
	}

	// Получаем боевой токен ATI.SU из базы данных
	atiToken := "mock-token"
	if creds, _ := h.storage.GetATICredentials(r.Context(), claims.CompanyID); creds != nil && len(creds.EncryptedToken) > 0 {
		dec, err := h.cryptoService.Decrypt(creds.EncryptedToken)
		if err == nil && len(dec) > 0 {
			atiToken = string(dec)
		}
		if setter, ok := h.atiClient.(interface{ SetDefaultAtiID(string) }); ok && creds.ATIID != "" {
			setter.SetDefaultAtiID(creds.ATIID)
		}
	}

	// Проверяем суточный лимит создания грузов (500 постов в сутки на пользователя в SQLite)
	userQuota, _ := h.storage.GetUserDailyQuota(r.Context(), claims.UserID, "")
	if userQuota != nil && userQuota.PublishedCount >= 500 {
		respondError(w, http.StatusTooManyRequests, "daily_quota_exceeded", "Превышен суточный лимит создания грузов на бирже ATI.SU (500 заявок за 24ч на пользователя). Лимит обнулится в 00:00 UTC.")
		return
	}

	// 2. Публикация через ATI клиент с защитой суточной квоты (500 постов) и детекцией дубликатов
	cloneResult, err := h.atiClient.PublishStealthLoad(r.Context(), atiToken, &req)
	if err != nil {
		if errors.Is(err, ati.ErrDailyQuotaExceeded) {
			respondError(w, http.StatusTooManyRequests, "daily_quota_exceeded", "Превышен суточный лимит создания грузов на бирже ATI.SU (500 заявок за 24ч на контакт). Лимит обнулится в 00:00 UTC.")
			return
		}
		if errors.Is(err, ati.ErrDuplicateLoad) {
			respondError(w, http.StatusConflict, "duplicate_error", fmt.Sprintf("Биржа ATI.SU отклонила публикацию: обнаружен дубликат груза (%v)", err))
			return
		}
		if errors.Is(err, ati.ErrRateLimitExceeded) {
			respondError(w, http.StatusTooManyRequests, "rate_limit_exceeded", "Превышен лимит частоты запросов к бирже ATI.SU (HTTP 429). Включен защитный интервал Circuit Breaker.")
			return
		}
		respondError(w, http.StatusInternalServerError, "ati_error", "Ошибка публикации на бирже ATI.SU: "+err.Error())
		return
	}

	// Персистируем суточный счетчик пользователя в SQLite
	_, _ = h.storage.IncrementUserDailyQuota(r.Context(), claims.UserID, "", "publish")

	// 3. Сохранение заявки в базу данных со связкой с донором и маржой
	shipperDesc := fmtShipperInfo(cleanedNotes, marginPct)
	if internalNotes != "" {
		shipperDesc += " [" + internalNotes + "]"
	}

	routeFrom := req.RouteFrom
	if routeFrom == "" && req.Loading != nil {
		if req.Loading.City != "" {
			routeFrom = req.Loading.City
		} else if req.Loading.CityID > 0 {
			routeFrom = ati.ResolveCityName(req.Loading.CityID)
		}
	}
	routeTo := req.RouteTo
	if routeTo == "" && req.Unloading != nil {
		if req.Unloading.City != "" {
			routeTo = req.Unloading.City
		} else if req.Unloading.CityID > 0 {
			routeTo = ati.ResolveCityName(req.Unloading.CityID)
		}
	}
	cargoInfo := req.CargoInfo
	if cargoInfo == "" && req.Cargo != nil && req.Cargo.CargoType != "" {
		cargoInfo = req.Cargo.CargoType
		if req.Cargo.Weight > 0 || req.Cargo.Volume > 0 {
			cargoInfo += fmt.Sprintf(", %.1fт / %.0fм³", req.Cargo.Weight, req.Cargo.Volume)
		}
	}

	rateNDS := req.OurRate
	rateNoNDS := req.OurRate
	if req.Payment != nil {
		if req.Payment.SumWithNDS > 0 {
			rateNDS = req.Payment.SumWithNDS
		}
		if req.Payment.SumWithoutNDS > 0 {
			rateNoNDS = req.Payment.SumWithoutNDS
		}
	}

	order := models.ATIOrder{
		CompanyID:   claims.CompanyID,
		ATIOrderID:  cloneResult.ClonedLoadID,
		OrderNumber: "CLONE-" + cloneResult.ClonedLoadID,
		Status:      "new",
		RouteFrom:   routeFrom,
		RouteTo:     routeTo,
		CargoInfo:   cargoInfo,
		RateNDS:     rateNDS,
		RateNoNDS:   rateNoNDS,
		DonorLoadID: req.DonorLoadID,
		DonorRate:   req.DonorRate,
		MarginRub:   marginRub,
		ShipperInfo: shipperDesc,
		StateHash:   "initial",
	}

	if err := h.storage.CreateOrder(r.Context(), &order); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка сохранения клонированного заказа: "+err.Error())
		return
	}

	// Автоматически создаем экспедиторскую связку (донор ➔ наш груз) для трекинга изменений
	link := models.ClonedLoadLink{
		CompanyID:        claims.CompanyID,
		OurLoadID:        cloneResult.ClonedLoadID,
		OurLoadNumber:    order.OrderNumber,
		DonorLoadID:      req.DonorLoadID,
		DonorFirmID:      req.DonorATIID,
		DonorFirmName:    req.DonorFirmName,
		DonorLogistName:  req.DonorLogistName,
		DonorLogistPhone: req.DonorPhone,
		DonorLogistEmail: req.DonorEmail,
		DonorRateNDS:     req.DonorRate,
		DonorRateNoNDS:   req.DonorRate,
		OurRate:          req.OurRate,
		Margin:           marginRub,
		RouteFrom:        routeFrom,
		RouteTo:          routeTo,
		RawDonorJSON:     internalNotes,
	}
	_ = h.storage.SaveLoadLink(r.Context(), &link)

	if donorInternalComment != "" {
		_ = h.atiClient.SetLoadInternalComment(r.Context(), atiToken, cloneResult.ClonedLoadID, donorInternalComment)
		_ = h.storage.SaveLoadQuickNotes(r.Context(), claims.CompanyID, cloneResult.ClonedLoadID, donorInternalComment, "В работе")
		_ = h.storage.SaveLoadQuickNotes(r.Context(), claims.CompanyID, order.ID, donorInternalComment, "В работе")
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"success":        true,
		"order":          order,
		"cloned_load_id": cloneResult.ClonedLoadID,
		"donor_load_id":  req.DonorLoadID,
		"margin_rub":     marginRub,
		"margin_percent": marginPct,
		"cleaned_notes":  cleanedNotes,
		"internal_notes": donorInternalComment,
	})
}

// GetRadarStatus возвращает текущий статус подключения, радара ATI.SU, суточной квоты и лицензии
func (h *Handler) GetRadarStatus(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	creds, _ := h.storage.GetATICredentials(r.Context(), claims.CompanyID)
	configured := false
	atiID := ""
	status := "no_token"
	pollingEnabled := false
	var lastPollAt *time.Time
	atiToken := "mock-token"

	if creds != nil && len(creds.EncryptedToken) > 0 {
		dec, err := h.cryptoService.Decrypt(creds.EncryptedToken)
		if err == nil && len(dec) > 0 {
			configured = true
			atiID = creds.ATIID
			status = creds.TokenStatus
			if status == "" {
				status = "active"
			}
			pollingEnabled = creds.PollingEnabled
			lastPollAt = creds.LastPollAt
			atiToken = string(dec)
		}
	}

	orders, _ := h.storage.GetOrders(r.Context(), claims.CompanyID)
	dailyQuota, err := h.storage.GetUserDailyQuotaStatus(r.Context(), claims.UserID, 1)
	if err != nil {
		dailyQuota = h.atiClient.GetDailyQuotaStatus(claims.CompanyID)
	}
	if h.atiClient != nil {
		liveReqs := int(h.atiClient.GetRequestCount())
		if liveReqs > dailyQuota.APIRequestsToday {
			dailyQuota.APIRequestsToday = liveReqs
		}
	}
	usageStats, _ := h.atiClient.GetUsageStatistics(r.Context(), atiToken)

	isRunning := h.radarService.IsRunning(claims.CompanyID)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"configured":       configured,
		"ati_id":           atiID,
		"status":           status,
		"polling_enabled":  pollingEnabled,
		"is_running":       isRunning,
		"last_poll_at":     lastPollAt,
		"orders_count":     len(orders),
		"daily_quota":      dailyQuota,
		"usage_statistics": usageStats,
	})
}

// ToggleRadarPollingRequest тело запроса на переключение автоопроса
type ToggleRadarPollingRequest struct {
	Enabled *bool `json:"enabled"`
}

// ToggleRadarPolling включает или выключает фоновый опрос биржи ATI.SU
func (h *Handler) ToggleRadarPolling(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	creds, err := h.storage.GetATICredentials(r.Context(), claims.CompanyID)
	if err != nil || creds == nil {
		respondError(w, http.StatusNotFound, "credentials_not_found", "Учетные данные ATI.SU не найдены")
		return
	}

	var req ToggleRadarPollingRequest
	_ = json.NewDecoder(r.Body).Decode(&req)

	targetEnabled := !creds.PollingEnabled
	if req.Enabled != nil {
		targetEnabled = *req.Enabled
	}

	creds.PollingEnabled = targetEnabled
	if err := h.storage.SaveATICredentials(r.Context(), creds); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка обновления статуса опроса: "+err.Error())
		return
	}

	tokenStr := h.getCompanyATIToken(r.Context(), claims.CompanyID)
	if targetEnabled && tokenStr != "" {
		h.radarService.StartRadar(claims.CompanyID, tokenStr, 60*time.Second, 3*time.Minute)
		appLogger.Info(appLogger.SubsystemRadar, "User %s enabled ATI auto-polling for company %s", claims.Email, claims.CompanyID)
	} else {
		h.radarService.StopRadar(claims.CompanyID)
		appLogger.Info(appLogger.SubsystemRadar, "User %s stopped ATI auto-polling for company %s", claims.Email, claims.CompanyID)
	}

	isRunning := h.radarService.IsRunning(claims.CompanyID)
	msg := "Автоопрос биржи ATI.SU включен"
	if !targetEnabled {
		msg = "Автоопрос биржи ATI.SU остановлен. Фоновые запросы не отправляются."
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":         true,
		"polling_enabled": creds.PollingEnabled,
		"is_running":      isRunning,
		"status":          creds.TokenStatus,
		"message":         msg,
	})
}

// PollRadarManual ручной запуск проверки откликов АТИ с защитой от лавинных запросов и спама кнопкой
func (h *Handler) PollRadarManual(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	// 1. Защита от спама и DoS внешнего API биржи: Cooldown 20 секунд на компанию
	h.pollMu.Lock()
	lastPoll, hasPolled := h.lastPollTime[claims.CompanyID]
	cooldown := 20 * time.Second
	if hasPolled && time.Since(lastPoll) < cooldown {
		h.pollMu.Unlock()
		remaining := int((cooldown - time.Since(lastPoll)).Seconds())
		orders, _ := h.storage.GetOrders(r.Context(), claims.CompanyID)
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success":              true,
			"new_orders_count":     0,
			"updated_orders_count": len(orders),
			"total_loads":          len(orders),
			"events":               []interface{}{},
			"count":                0,
			"message":              fmt.Sprintf("Данные актуальны. Повторный опрос биржи ATI.SU будет доступен через %d сек (защита от лимитов биржи)", remaining),
			"is_demo":              false,
			"throttled":            true,
		})
		return
	}
	h.lastPollTime[claims.CompanyID] = time.Now()
	h.pollMu.Unlock()

	atiToken := ""
	var credsATIID string
	if creds, _ := h.storage.GetATICredentials(r.Context(), claims.CompanyID); creds != nil && len(creds.EncryptedToken) > 0 {
		dec, err := h.cryptoService.Decrypt(creds.EncryptedToken)
		if err == nil && len(dec) > 0 {
			atiToken = string(dec)
			credsATIID = creds.ATIID
		}
	}

	isDemo := false
	if atiToken == "" {
		isDemo = true
		atiToken = "mock-token"
		appLogger.Info(appLogger.SubsystemRadar, "Company %s has no ATI.SU token configured; falling back to demo mode", claims.CompanyID)
	} else {
		appLogger.Info(appLogger.SubsystemRadar, "Manual radar poll initiated for company %s (ATI ID: %s)", claims.CompanyID, credsATIID)
	}

	newOrdersCount := 0
	updatedOrdersCount := 0

	// 2. Ровно ОДИН внешний запрос к бирже: забираем активные грузы
	rawLoads, err := h.atiClient.GetMyLoadsDetailed(r.Context(), atiToken)
	if err != nil {
		appLogger.Error(appLogger.SubsystemRadar, "Failed to fetch loads from ATI.SU: %v", err)
		respondError(w, http.StatusBadGateway, "ati_fetch_failed", fmt.Sprintf("Ошибка получения грузов с биржи ATI.SU: %v", err))
		return
	}

	appLogger.Info(appLogger.SubsystemRadar, "Fetched %d raw loads from ATI.SU for company %s", len(rawLoads), claims.CompanyID)

	existingOrders, _ := h.storage.GetOrders(r.Context(), claims.CompanyID)
	existingMap := make(map[string]bool)
	for _, eo := range existingOrders {
		existingMap[eo.ATIOrderID] = true
	}

	for _, ld := range rawLoads {
		if !existingMap[ld.ID] {
			var ratePerKM float64
			if ld.Distance > 0 && ld.Payment.SumWithoutNDS > 0 {
				ratePerKM = ld.Payment.SumWithoutNDS / ld.Distance
			}
			routeFrom := ati.ResolveCityName(ld.Loading.CityId)
			routeTo := ati.ResolveCityName(ld.Unloading.CityId)
			cargoInfo := ld.Cargo.CargoType
			if cargoInfo == "" {
				cargoInfo = "ТНП"
			}
			if ld.Cargo.Weight > 0 || ld.Cargo.Volume > 0 {
				cargoInfo += fmt.Sprintf(", %.1fт / %.0fм³", ld.Cargo.Weight, ld.Cargo.Volume)
			}
			ordNumber := ld.LoadNumber
			if ordNumber == "" {
				ordNumber = "ATI-" + ld.ID
				if len(ld.ID) > 8 {
					ordNumber = "ATI-" + ld.ID[:8]
				}
			}

			order := models.ATIOrder{
				CompanyID:   claims.CompanyID,
				ATIOrderID:  ld.ID,
				OrderNumber: ordNumber,
				Status:      "new",
				RouteFrom:   routeFrom,
				RouteTo:     routeTo,
				CargoInfo:   cargoInfo,
				RateNDS:     ld.Payment.SumWithNDS,
				RateNoNDS:   ld.Payment.SumWithoutNDS,
				DistanceKm:  int(ld.Distance),
				RatePerKm:   ratePerKM,
				ShipperInfo: fmt.Sprintf("Рейс биржи ATI.SU (%s)", ordNumber),
				StateHash:   "ati-live",
			}
			if err := h.storage.CreateOrder(r.Context(), &order); err == nil {
				newOrdersCount++
			}
		} else {
			updatedOrdersCount++
		}
	}

	// 3. Опрос откликов и торгов СТРОГО для тех грузов, где есть отклики (ResponseCount > 0 или OfferCount > 0)
	// Не делаем повторных запросов GetMyLoadsDetailed! При отсутствии откликов делается 0 внешних HTTP-запросов!
	radarCtx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	events, radarErr := h.radarService.CheckResponsesForLoads(radarCtx, claims.CompanyID, atiToken, rawLoads)
	cancel()
	if radarErr != nil {
		appLogger.Warn(appLogger.SubsystemRadar, "Radar carrier responses poll warning: %v", radarErr)
	}

	appLogger.Info(appLogger.SubsystemRadar, "Radar poll completed: %d new, %d updated, %d events",
		newOrdersCount, updatedOrdersCount, len(events))

	msg := fmt.Sprintf("Синхронизировано %d грузов ATI.SU (новых: %d, обновлено: %d)", len(rawLoads), newOrdersCount, updatedOrdersCount)
	if isDemo {
		msg = "Демо-режим: токен биржи не настроен. Загружены демонстрационные заявки. Укажите токен в Настройках для подключения к бирже ATI.SU."
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":              true,
		"new_orders_count":     newOrdersCount,
		"updated_orders_count": updatedOrdersCount,
		"total_loads":          len(rawLoads),
		"events":               events,
		"count":                len(events),
		"message":              msg,
		"is_demo":              isDemo,
	})
}

func fmtShipperInfo(notes string, marginPct float64) string {
	info := map[string]interface{}{
		"notes":          notes,
		"margin_percent": marginPct,
		"type":           "stealth_expedition",
	}
	b, _ := json.Marshal(info)
	return string(b)
}

// GetLoadResponses возвращает список откликов перевозчиков по грузу
func (h *Handler) GetLoadResponses(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	loadID := chi.URLParam(r, "load_id")
	if loadID == "" {
		respondError(w, http.StatusBadRequest, "missing_load_id", "ID груза обязателен")
		return
	}

	atiID := loadID
	if ord, err := h.storage.GetOrderByID(r.Context(), loadID); err == nil && ord != nil && ord.CompanyID == claims.CompanyID && ord.ATIOrderID != "" {
		atiID = ord.ATIOrderID
	}

	token := h.getCompanyATIToken(r.Context(), claims.CompanyID)
	resps, err := h.atiClient.GetResponses(r.Context(), token, atiID)
	if err != nil {
		respondError(w, http.StatusBadGateway, "ati_error", "Ошибка получения откликов: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"load_id":   loadID,
		"count":     len(resps),
		"responses": resps,
	})
}

// GetLoadCounterOffers возвращает встречные ценовые предложения (торги) по грузу
func (h *Handler) GetLoadCounterOffers(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	loadID := chi.URLParam(r, "load_id")
	if loadID == "" {
		respondError(w, http.StatusBadRequest, "missing_load_id", "ID груза обязателен")
		return
	}

	atiID := loadID
	if ord, err := h.storage.GetOrderByID(r.Context(), loadID); err == nil && ord != nil && ord.CompanyID == claims.CompanyID && ord.ATIOrderID != "" {
		atiID = ord.ATIOrderID
	}

	token := h.getCompanyATIToken(r.Context(), claims.CompanyID)
	offers, err := h.atiClient.GetCounterOffers(r.Context(), token, atiID)
	if err != nil {
		respondError(w, http.StatusBadGateway, "ati_error", "Ошибка получения предложений: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"load_id": loadID,
		"count":   len(offers),
		"offers":  offers,
	})
}

// LookupCities выполняет поиск городов по названию с ранжированием релевантности
func (h *Handler) LookupCities(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		q = r.URL.Query().Get("query")
	}

	limit := 20
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 && l <= 50 {
			limit = l
		}
	}

	cities := ati.LookupCities(q, limit)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"query":   q,
		"count":   len(cities),
		"cities":  cities,
	})
}

