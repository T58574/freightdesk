package analyzer

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"doclogista/backend/internal/ati"
	"doclogista/backend/internal/models"
)

// Сибирский узел спроса
var SiberiaCities = map[string]bool{
	"новосибирск": true, "толмачево": true, "томск": true, "кемерово": true, "красноярск": true,
	"ачинск": true, "юрга": true, "барнаул": true, "новокузнецк": true, "омск": true, "северск": true,
	"бердск": true, "искитим": true, "анжеро-судженск": true, "бийск": true, "прокопьевск": true,
}

// Уральский узел (Екатеринбург и города-спутники)
var UralCities = map[string]bool{
	"екатеринбург": true, "березовский": true, "первоуральск": true, "верхняя пышма": true,
	"полевской": true, "арамиль": true, "ревда": true, "сысерть": true, "свердловская": true,
	"среднеуральск": true, "новоуральск": true, "асбест": true, "заречный": true,
}

// Московский узел
var MoscowCities = map[string]bool{
	"москва": true, "обухово": true, "истра": true, "ногинск": true, "подольск": true, "домодедово": true,
	"балашиха": true, "электросталь": true, "клин": true, "чехов": true, "московская": true, "мытищи": true,
	"люберцы": true, "коломна": true, "раменское": true, "серпухов": true, "видное": true,
}

// CityHubCoordinates координаты ключевых логистических центров РФ для расчета радиуса (широта, долгота)
var CityHubCoordinates = map[string][2]float64{
	"москва":          {55.7558, 37.6173},
	"санкт-петербург": {59.9343, 30.3351},
	"питер":           {59.9343, 30.3351},
	"спб":             {59.9343, 30.3351},
	"новосибирск":     {55.0084, 82.9357},
	"екатеринбург":    {56.8389, 60.6057},
	"екб":             {56.8389, 60.6057},
	"казань":          {55.7887, 49.1221},
	"нижний новгород": {56.3269, 44.0059},
	"челябинск":       {55.1644, 61.4368},
	"самара":          {53.1959, 50.1002},
	"омск":            {54.9885, 73.3242},
	"ростов-на-дону":  {47.2225, 39.7187},
	"ростов":          {47.2225, 39.7187},
	"уфа":             {54.7388, 55.9721},
	"красноярск":      {56.0153, 92.8932},
	"воронеж":         {51.6608, 39.2003},
	"пермь":           {58.0105, 56.2502},
	"волгоград":       {48.7080, 44.5133},
	"краснодар":       {45.0355, 38.9753},
	"саратов":         {51.5336, 46.0343},
	"тюмень":          {57.1530, 65.5343},
	"тольятти":        {53.5078, 49.4204},
	"барнаул":         {53.3548, 83.7698},
	"ижевск":          {56.8528, 53.2115},
	"ульяновск":       {54.3142, 48.4031},
	"иркутск":         {52.2871, 104.3050},
	"ярославль":       {57.6261, 39.8845},
	"томск":           {56.4977, 84.9744},
	"оренбург":        {51.7682, 55.0970},
	"кемерово":        {55.3552, 86.0868},
	"новокузнецк":     {53.7596, 87.1216},
	"рязань":          {54.6292, 39.7366},
	"набережные челны": {55.7436, 52.4089},
	"челны":           {55.7436, 52.4089},
	"астрахань":       {46.3497, 48.0408},
	"пенза":           {53.1951, 45.0183},
	"киров":           {58.6035, 49.6679},
	"липецк":          {52.6103, 39.5947},
	"чебоксары":       {56.1439, 47.2489},
	"тула":            {54.1931, 37.6173},
	"курск":           {51.7304, 36.1927},
	"ставрополь":      {45.0445, 41.9691},
	"тверь":           {56.8587, 35.9176},
	"магнитогорск":    {53.4186, 58.9733},
	"сочи":            {43.6028, 39.7342},
	"иваново":         {56.9972, 40.9714},
	"брянск":          {53.2424, 34.3639},
	"белгород":        {50.5954, 36.5873},
	"сургут":          {61.2540, 73.3962},
	"владимир":        {56.1290, 40.4066},
	"чита":            {52.0317, 113.5009},
	"калуга":          {54.5138, 36.2612},
	"смоленск":        {54.7903, 32.0504},
	"череповец":       {59.1323, 37.9082},
	"саранск":         {54.1874, 45.1839},
	"вологда":         {59.2205, 39.8915},
	"тамбов":          {52.7212, 41.4523},
	"кострома":        {57.7665, 40.9269},
	"новороссийск":    {44.7154, 37.7619},
	"дзержинск":       {56.2389, 43.4631},
	"таганрог":        {47.2362, 38.8969},
	"сызрань":         {53.1558, 48.4682},
	"шахты":           {47.7089, 40.2158},
	"орск":            {51.2294, 58.5383},
	"великий новгород": {58.5215, 31.2755},
	"псков":           {57.8194, 28.3323},
	"бийск":           {52.5364, 85.2072},
	"прокопьевск":     {53.8847, 86.7219},
	"армавир":         {44.9969, 41.1239},
	"абакан":          {53.7212, 91.4424},
	"ногинск":         {55.8553, 38.4419},
	"подольск":        {55.4312, 37.5458},
	"домодедово":      {55.4414, 37.7554},
	"обухово":         {55.8292, 38.2736},
	"электросталь":    {55.7928, 38.4419},
	"коломна":         {55.0939, 38.7783},
	"клин":            {56.3333, 36.7333},
	"чехов":           {55.1481, 37.4722},
	"серпухов":        {54.9167, 37.4167},
	"раменское":       {55.5786, 38.2289},
	"мытищи":          {55.9116, 37.7308},
	"люберцы":         {55.6772, 37.8932},
	"балашиха":        {55.7963, 37.9381},
	"видное":          {55.5511, 37.7058},
	"одинцово":        {55.6789, 37.2647},
	"красногорск":     {55.8311, 37.3294},
	"химки":           {55.8887, 37.4304},
	"лобня":           {56.0125, 37.4753},
	"юрга":            {55.7236, 84.8861},
	"ачинск":          {56.2694, 90.4994},
	"кисловодск":      {43.9056, 42.7169},
	"пятигорск":       {44.0486, 43.0594},
	"ессентуки":       {44.0441, 42.8606},
	"сысерть":         {56.5000, 60.8200},
	"первоуральск":    {56.9100, 59.9500},
	"березовский":     {56.9100, 60.8000},
	"верхняя пышма":   {56.9700, 60.5800},
}

// CalcHaversineKm рассчитывает геодезическое расстояние между двумя координатами в км
func CalcHaversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

// CleanCityName очищает название города от префиксов и знаков препинания
func CleanCityName(name string) string {
	c := strings.ToLower(strings.TrimSpace(name))
	c = strings.ReplaceAll(c, "ё", "е")
	c = strings.TrimPrefix(c, "г.")
	c = strings.TrimPrefix(c, "г ")
	c = strings.TrimPrefix(c, "город ")
	c = strings.TrimPrefix(c, "рп.")
	c = strings.TrimPrefix(c, "п.")
	c = strings.TrimPrefix(c, "пос.")
	c = strings.TrimPrefix(c, "с.")
	c = strings.TrimPrefix(c, "село ")
	c = strings.TrimSpace(c)
	if idx := strings.Index(c, ","); idx != -1 {
		c = strings.TrimSpace(c[:idx])
	}
	if idx := strings.Index(c, "("); idx != -1 {
		c = strings.TrimSpace(c[:idx])
	}
	return c
}

// MatchCityWithRadius проверяет попадание города в заданную точку с учетом радиуса в км
func MatchCityWithRadius(city string, targetCity string, radiusKm int) bool {
	cleanTarget := CleanCityName(targetCity)
	if cleanTarget == "" {
		return true
	}
	cleanCity := CleanCityName(city)
	if cleanCity == cleanTarget || strings.Contains(cleanCity, cleanTarget) || strings.Contains(cleanTarget, cleanCity) {
		return true
	}
	if radiusKm <= 0 {
		return false
	}
	coords1, ok1 := CityHubCoordinates[cleanCity]
	coords2, ok2 := CityHubCoordinates[cleanTarget]
	if ok1 && ok2 {
		dist := CalcHaversineKm(coords1[0], coords1[1], coords2[0], coords2[1])
		return dist <= float64(radiusKm)
	}
	return false
}

// GoldenTenFilter расширенный фильтр для поиска лучших 10 маршрутов
type GoldenTenFilter struct {
	Mode              string  `json:"mode"`
	FromCity          string  `json:"from_city"`
	FromRadiusKm      int     `json:"from_radius_km"`
	ToCity            string  `json:"to_city"`
	ToRadiusKm        int     `json:"to_radius_km"`
	CityFilter        string  `json:"city_filter"`
	MinWeight         float64 `json:"min_weight"`
	MaxWeight         float64 `json:"max_weight"`
	TruckType         string  `json:"truck_type"`
	PaymentType       string  `json:"payment_type"` // "all", "nds", "nonds"
	MinRubKm          float64 `json:"min_rub_km"`
	MinRate           float64 `json:"min_rate"`
	MarketplaceFilter string  `json:"marketplace_filter"`
	SortBy            string  `json:"sort_by"` // "margin", "rate", "rub_km", "score"
	TopN              int     `json:"top_n"`
}

// GoldenTenCargo скоринговая карточка высокомаржинального груза
type GoldenTenCargo struct {
	Score           float64     `json:"score"`
	Category        string      `json:"category"`
	FirmName        string      `json:"firm_name"`
	ATIID           string      `json:"ati_id"`
	LoadNum         string      `json:"load_num"`
	LoadID          string      `json:"load_id"`
	Route           string      `json:"route"`
	CityFrom        string      `json:"city_from"`
	CityTo          string      `json:"city_to"`
	DistanceKm      int         `json:"dist_km"`
	DonorPrice      int         `json:"donor_price"`
	DonorNDS        int         `json:"donor_nds"`
	DonorNoNDS      int         `json:"donor_nonds"`
	DonorRubKm      float64     `json:"donor_rub_km"`
	DriverRate      int         `json:"driver_rate"`
	MarginRub       int         `json:"margin_rub"`
	DriverRubKm     float64     `json:"driver_rub_km"`
	WeightTon       float64     `json:"weight_ton"`
	VolumeM3        float64     `json:"volume_m3"`
	CargoType       string      `json:"cargo_type"`
	TruckType       string      `json:"truck_type"`
	FirstDate       string      `json:"first_date"`
	LastDate        string      `json:"last_date"`
	MarketplaceTag  string      `json:"marketplace_tag,omitempty"`
	MarketplaceName string      `json:"marketplace_name,omitempty"`
	MarketplaceNote string      `json:"marketplace_note,omitempty"`
	RawLoad         interface{} `json:"raw_load,omitempty"`
}

// CalcRecommendedDriverRate рассчитывает оптимальную ставку водителю, экспедиторскую маржу и тариф руб/км
func CalcRecommendedDriverRate(donorPrice float64, distKm float64) (driverRate int, margin int, driverRubKm float64) {
	if donorPrice <= 0 {
		return 0, 0, 0.0
	}

	var targetMargin float64
	switch {
	case donorPrice >= 350000:
		targetMargin = 45000
	case donorPrice >= 260000:
		targetMargin = 35000
	case donorPrice >= 200000:
		targetMargin = 30000
	case donorPrice >= 140000:
		targetMargin = 25000
	default:
		targetMargin = 15000
	}

	rawDriverRate := donorPrice - targetMargin
	if rawDriverRate < 0 {
		rawDriverRate = 0
	}
	// Округление до тысяч рублей вниз для красивого оффера водителю
	driverRate = int(math.Floor(rawDriverRate/1000.0) * 1000)
	margin = int(donorPrice) - driverRate

	if distKm > 0 {
		driverRubKm = math.Round((float64(driverRate)/distKm)*10) / 10
	}

	return driverRate, margin, driverRubKm
}

func containsAny(text string, dict map[string]bool) bool {
	lower := strings.ToLower(text)
	for key := range dict {
		if strings.Contains(lower, key) {
			return true
		}
	}
	return false
}

// ExtractCityName извлекает название города из текстовой строки или JSON объекта
func ExtractCityName(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "{") {
		var h struct {
			City string `json:"city"`
		}
		if json.Unmarshal([]byte(raw), &h) == nil && h.City != "" {
			return strings.TrimSpace(h.City)
		}
	}
	raw = strings.Trim(raw, `"'`)
	if idx := strings.Index(raw, ","); idx != -1 {
		return strings.TrimSpace(raw[:idx])
	}
	return raw
}

// FindTopProfitableLoadsFiltered опрашивает контрагентов и отбирает заявки по расширенным фильтрам
func FindTopProfitableLoadsFiltered(
	ctx context.Context,
	atiClient ati.ATIClient,
	token string,
	trackedOwners []models.CargoOwner,
	filter GoldenTenFilter,
) []GoldenTenCargo {
	if len(trackedOwners) == 0 {
		return []GoldenTenCargo{}
	}
	if filter.MinRubKm <= 0 {
		filter.MinRubKm = 35.0
	}
	if filter.TopN <= 0 {
		filter.TopN = 10
	}
	if filter.Mode == "" {
		filter.Mode = "all"
	}
	if filter.MarketplaceFilter == "" {
		filter.MarketplaceFilter = "all"
	}

	var (
		mu          sync.Mutex
		scoredLoads []GoldenTenCargo
		wg          sync.WaitGroup
	)

	// Ограничиваем пул параллельности (не более 5 горутин для защиты от лимитов биржи)
	sem := make(chan struct{}, 5)

	for _, owner := range trackedOwners {
		if owner.ATIID == "" {
			continue
		}

		wg.Add(1)
		go func(o models.CargoOwner) {
			defer wg.Done()

			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}

			cargos, err := atiClient.GetOwnerLoads(ctx, token, o.ATIID)
			// Если live-запрос вернул пустоту или ошибку, используем сохраненный в БД снимок
			if (err != nil || len(cargos) == 0) && o.LastLoadsSnapshot != "" {
				var snapCargos []ati.TrackedOwnerCargo
				if err := json.Unmarshal([]byte(o.LastLoadsSnapshot), &snapCargos); err == nil {
					cargos = snapCargos
				}
			}
			if len(cargos) == 0 {
				return
			}

			var localScored []GoldenTenCargo

			for _, c := range cargos {
				if ctx.Err() != nil {
					return
				}

				cFrom := ExtractCityName(c.RouteFrom)
				cTo := ExtractCityName(c.RouteTo)
				cFromLower := strings.ToLower(cFrom)
				cToLower := strings.ToLower(cTo)

				// 1. Фильтр по городу погрузки с учетом радиуса
				if filter.FromCity != "" {
					if !MatchCityWithRadius(cFrom, filter.FromCity, filter.FromRadiusKm) {
						continue
					}
				}

				// 2. Фильтр по городу выгрузки с учетом радиуса
				if filter.ToCity != "" {
					if !MatchCityWithRadius(cTo, filter.ToCity, filter.ToRadiusKm) {
						continue
					}
				}

				// Легаси фильтр по любому городу
				if filter.CityFilter != "" {
					cf := strings.ToLower(strings.TrimSpace(filter.CityFilter))
					if !strings.Contains(cFromLower, cf) && !strings.Contains(cToLower, cf) {
						continue
					}
				}

				// 3. Фильтр по весу (т)
				if filter.MinWeight > 0 && c.WeightTon > 0 && c.WeightTon < filter.MinWeight {
					continue
				}
				if filter.MaxWeight > 0 && c.WeightTon > 0 && c.WeightTon > filter.MaxWeight {
					continue
				}

				// 4. Фильтр по типу кузова
				if filter.TruckType != "" && filter.TruckType != "all" {
					combined := strings.ToLower(c.CargoType + " " + c.Notes)
					if !strings.Contains(combined, strings.ToLower(filter.TruckType)) {
						continue
					}
				}

				// 5. Детекция маркетплейсов и распределительных центров
				mpInfo := DetectMarketplace(c.CargoType, c.Notes, cFrom, cTo)
				if filter.MarketplaceFilter == "only_wb" && mpInfo.Tag != "WB" {
					continue
				} else if filter.MarketplaceFilter == "no_wb" && mpInfo.IsMarketplace && !mpInfo.IsExplicitNoWB {
					continue
				} else if filter.MarketplaceFilter == "marketplaces" && !mpInfo.IsMarketplace {
					continue
				}

				isEkbSiberia := containsAny(cFromLower, UralCities) && containsAny(cToLower, SiberiaCities)
				isMskSiberia := containsAny(cFromLower, MoscowCities) && containsAny(cToLower, SiberiaCities)

				if filter.Mode == "siberia" && !isEkbSiberia {
					continue
				}
				if filter.Mode == "moscow" && !isMskSiberia {
					continue
				}

				// 6. Форма оплаты
				if filter.PaymentType == "nds" && c.RateNDS <= 0 {
					continue
				}
				if filter.PaymentType == "nonds" && c.RateNoNDS <= 0 {
					continue
				}

				donorPrice := c.RateNDS
				if donorPrice <= 0 {
					donorPrice = c.RateNoNDS
				}
				if donorPrice <= 0 {
					continue
				}
				if filter.MinRate > 0 && donorPrice < filter.MinRate {
					continue
				}

				// Оценка расстояния в км
				distKm := 1600.0
				if isMskSiberia {
					distKm = 3300.0
				} else if isEkbSiberia {
					distKm = 1600.0
				} else {
					isMoscowHub := containsAny(cFromLower, MoscowCities) || containsAny(cToLower, MoscowCities)
					isUralHub := containsAny(cFromLower, UralCities) || containsAny(cToLower, UralCities)
					if isMoscowHub && isUralHub {
						distKm = 1800.0
					} else {
						coords1, ok1 := CityHubCoordinates[CleanCityName(cFrom)]
						coords2, ok2 := CityHubCoordinates[CleanCityName(cTo)]
						if ok1 && ok2 {
							geoDist := CalcHaversineKm(coords1[0], coords1[1], coords2[0], coords2[1])
							distKm = math.Round(geoDist * 1.25)
							if distKm < 100.0 {
								distKm = 100.0
							}
						} else {
							if donorPrice >= 250000 {
								distKm = 2800.0
							} else if donorPrice >= 160000 {
								distKm = 1600.0
							} else if donorPrice >= 100000 {
								distKm = 1000.0
							} else {
								distKm = 600.0
							}
						}
					}
				}

				donorRubKm := math.Round((donorPrice/distKm)*10) / 10
				if donorRubKm < filter.MinRubKm {
					continue
				}

				demandBonus := 0.0
				category := "Регионы"
				if isEkbSiberia {
					demandBonus = 60.0
					category = "Екб ➔ Сибирь"
				} else if isMskSiberia {
					demandBonus = 45.0
					category = "МО ➔ Сибирь"
				} else if donorRubKm >= 90.0 {
					demandBonus = 25.0
					category = "Высокий тариф"
				}

				driverRate, margin, driverRubKm := CalcRecommendedDriverRate(donorPrice, distKm)
				totalScore := demandBonus + (driverRubKm * 0.8) + (float64(margin)/1000.0)*1.2

				loadNum := c.CargoID
				if len(loadNum) > 12 {
					loadNum = loadNum[:12]
				}

				truckType := "Тент / 20т"
				cargoLower := strings.ToLower(c.CargoType + " " + c.Notes)
				if strings.Contains(cargoLower, "реф") {
					truckType = "Рефрижератор"
				} else if strings.Contains(cargoLower, "изотерм") {
					truckType = "Изотерм"
				} else if strings.Contains(cargoLower, "борт") {
					truckType = "Бортовой"
				}

				weight := c.WeightTon
				if weight <= 0 {
					weight = 20.0
				}
				volume := c.VolumeM3
				if volume <= 0 {
					volume = 86.0
				}

				item := GoldenTenCargo{
					Score:           math.Round(totalScore*10) / 10,
					Category:        category,
					FirmName:        o.Name,
					ATIID:           o.ATIID,
					LoadNum:         loadNum,
					LoadID:          c.CargoID,
					Route:           fmt.Sprintf("%s ➔ %s", cFrom, cTo),
					CityFrom:        cFrom,
					CityTo:          cTo,
					DistanceKm:      int(distKm),
					DonorPrice:      int(donorPrice),
					DonorNDS:        int(c.RateNDS),
					DonorNoNDS:      int(c.RateNoNDS),
					DonorRubKm:      donorRubKm,
					DriverRate:      driverRate,
					MarginRub:       margin,
					DriverRubKm:     driverRubKm,
					WeightTon:       weight,
					VolumeM3:        volume,
					CargoType:       c.CargoType,
					TruckType:       truckType,
					FirstDate:       c.UpdatedAt.Format("2006-01-02"),
					MarketplaceTag:  mpInfo.Tag,
					MarketplaceName: mpInfo.Name,
					MarketplaceNote: mpInfo.Warning,
				}

				localScored = append(localScored, item)
			}

			if len(localScored) > 0 {
				mu.Lock()
				scoredLoads = append(scoredLoads, localScored...)
				mu.Unlock()
			}
		}(owner)
	}

	wg.Wait()

	// Сортировка по выбранному критерию
	sort.Slice(scoredLoads, func(i, j int) bool {
		switch filter.SortBy {
		case "margin":
			return scoredLoads[i].MarginRub > scoredLoads[j].MarginRub
		case "rate":
			return scoredLoads[i].DonorPrice > scoredLoads[j].DonorPrice
		case "rub_km":
			return scoredLoads[i].DonorRubKm > scoredLoads[j].DonorRubKm
		default:
			return scoredLoads[i].Score > scoredLoads[j].Score
		}
	})

	// Дедупликация и ограничение topN
	var uniqueLoads []GoldenTenCargo
	seen := make(map[string]bool)

	for _, item := range scoredLoads {
		key := fmt.Sprintf("%s_%s_%d", item.ATIID, item.Route, item.DonorPrice)
		if seen[key] {
			continue
		}
		seen[key] = true
		uniqueLoads = append(uniqueLoads, item)
		if len(uniqueLoads) >= filter.TopN {
			break
		}
	}

	return uniqueLoads
}

// FindTopProfitableLoads легаси-обертка для совместимости со старыми вызовами
func FindTopProfitableLoads(
	ctx context.Context,
	atiClient ati.ATIClient,
	token string,
	trackedOwners []models.CargoOwner,
	mode string,
	cityFilter string,
	minRubKm float64,
	marketplaceFilter string,
	topN int,
) []GoldenTenCargo {
	return FindTopProfitableLoadsFiltered(ctx, atiClient, token, trackedOwners, GoldenTenFilter{
		Mode:              mode,
		CityFilter:        cityFilter,
		MinRubKm:          minRubKm,
		MarketplaceFilter: marketplaceFilter,
		TopN:              topN,
	})
}

// ConvertOrdersToGoldenTenFiltered преобразует сохраненные заявки компании в скоринговые карточки по фильтрам
func ConvertOrdersToGoldenTenFiltered(orders []models.ATIOrder, filter GoldenTenFilter) []GoldenTenCargo {
	if len(orders) == 0 {
		return []GoldenTenCargo{}
	}
	if filter.MinRubKm <= 0 {
		filter.MinRubKm = 35.0
	}
	if filter.TopN <= 0 {
		filter.TopN = 10
	}
	if filter.Mode == "" {
		filter.Mode = "all"
	}

	var results []GoldenTenCargo

	for _, o := range orders {
		cFrom := ExtractCityName(o.RouteFrom)
		cTo := ExtractCityName(o.RouteTo)
		cFromLower := strings.ToLower(cFrom)
		cToLower := strings.ToLower(cTo)

		// 1. Погрузка с радиусом
		if filter.FromCity != "" {
			if !MatchCityWithRadius(cFrom, filter.FromCity, filter.FromRadiusKm) {
				continue
			}
		}

		// 2. Выгрузка с радиусом
		if filter.ToCity != "" {
			if !MatchCityWithRadius(cTo, filter.ToCity, filter.ToRadiusKm) {
				continue
			}
		}

		// Легаси фильтр
		if filter.CityFilter != "" {
			cf := strings.ToLower(strings.TrimSpace(filter.CityFilter))
			if !strings.Contains(cFromLower, cf) && !strings.Contains(cToLower, cf) {
				continue
			}
		}

		// 3. Вес
		weight := 20.0
		if strings.Contains(o.CargoInfo, "т") {
			var w float64
			if _, err := fmt.Sscanf(o.CargoInfo, "%f т", &w); err == nil && w > 0 {
				weight = w
			}
		}
		if filter.MinWeight > 0 && weight < filter.MinWeight {
			continue
		}
		if filter.MaxWeight > 0 && weight > filter.MaxWeight {
			continue
		}

		// 4. Тип кузова
		if filter.TruckType != "" && filter.TruckType != "all" {
			combined := strings.ToLower(o.CargoInfo + " " + o.RouteFrom + " " + o.RouteTo)
			if !strings.Contains(combined, strings.ToLower(filter.TruckType)) {
				continue
			}
		}

		isEkbSiberia := containsAny(cFromLower, UralCities) && containsAny(cToLower, SiberiaCities)
		isMskSiberia := containsAny(cFromLower, MoscowCities) && containsAny(cToLower, SiberiaCities)

		if filter.Mode == "siberia" && !isEkbSiberia {
			continue
		}
		if filter.Mode == "moscow" && !isMskSiberia {
			continue
		}

		// Форма оплаты
		if filter.PaymentType == "nds" && o.RateNDS <= 0 {
			continue
		}
		if filter.PaymentType == "nonds" && o.RateNoNDS <= 0 {
			continue
		}

		donorPrice := o.RateNDS
		if donorPrice <= 0 {
			donorPrice = o.RateNoNDS
		}
		if donorPrice <= 0 && o.DonorRate > 0 {
			donorPrice = o.DonorRate
		}
		if donorPrice <= 0 {
			continue
		}
		if filter.MinRate > 0 && donorPrice < filter.MinRate {
			continue
		}

		distKm := float64(o.DistanceKm)
		if distKm <= 0 {
			if isMskSiberia {
				distKm = 3300.0
			} else if isEkbSiberia {
				distKm = 1600.0
			} else {
				coords1, ok1 := CityHubCoordinates[CleanCityName(cFrom)]
				coords2, ok2 := CityHubCoordinates[CleanCityName(cTo)]
				if ok1 && ok2 {
					geoDist := CalcHaversineKm(coords1[0], coords1[1], coords2[0], coords2[1])
					distKm = math.Round(geoDist * 1.25)
					if distKm < 100.0 {
						distKm = 100.0
					}
				} else {
					if donorPrice >= 250000 {
						distKm = 2800.0
					} else if donorPrice >= 160000 {
						distKm = 1600.0
					} else if donorPrice >= 100000 {
						distKm = 1000.0
					} else {
						distKm = 600.0
					}
				}
			}
		}

		donorRubKm := math.Round((donorPrice/distKm)*10) / 10
		if donorRubKm < filter.MinRubKm {
			continue
		}

		demandBonus := 0.0
		category := "Регионы"
		if isEkbSiberia {
			demandBonus = 60.0
			category = "Екб ➔ Сибирь"
		} else if isMskSiberia {
			demandBonus = 45.0
			category = "МО ➔ Сибирь"
		} else if donorRubKm >= 90.0 {
			demandBonus = 25.0
			category = "Высокий тариф"
		}

		driverRate, margin, driverRubKm := CalcRecommendedDriverRate(donorPrice, distKm)
		if o.MarginRub > 0 {
			margin = int(o.MarginRub)
		}
		totalScore := demandBonus + (driverRubKm * 0.8) + (float64(margin)/1000.0)*1.2

		loadNum := o.OrderNumber
		if loadNum == "" {
			loadNum = o.ATIOrderID
		}

		firmName := "Заказчик"
		atiID := ""
		if strings.HasPrefix(strings.TrimSpace(o.ShipperInfo), "{") {
			var sh struct {
				Name  string `json:"name"`
				ATIID string `json:"ati_id"`
			}
			if json.Unmarshal([]byte(o.ShipperInfo), &sh) == nil {
				if sh.Name != "" {
					firmName = sh.Name
				}
				atiID = sh.ATIID
			}
		} else if o.ShipperInfo != "" {
			firmName = o.ShipperInfo
		}

		truckType := "Тент / 20т"
		cargoLower := strings.ToLower(o.CargoInfo)
		if strings.Contains(cargoLower, "реф") {
			truckType = "Рефрижератор"
		} else if strings.Contains(cargoLower, "изотерм") {
			truckType = "Изотерм"
		} else if strings.Contains(cargoLower, "борт") {
			truckType = "Бортовой"
		}

		results = append(results, GoldenTenCargo{
			Score:       math.Round(totalScore*10) / 10,
			Category:    category,
			FirmName:    firmName,
			ATIID:       atiID,
			LoadNum:     loadNum,
			LoadID:      o.ATIOrderID,
			Route:       fmt.Sprintf("%s ➔ %s", cFrom, cTo),
			CityFrom:    cFrom,
			CityTo:      cTo,
			DistanceKm:  int(distKm),
			DonorPrice:  int(donorPrice),
			DonorNDS:    int(o.RateNDS),
			DonorNoNDS:  int(o.RateNoNDS),
			DonorRubKm:  donorRubKm,
			DriverRate:  driverRate,
			MarginRub:   margin,
			DriverRubKm: driverRubKm,
			WeightTon:   weight,
			VolumeM3:    86.0,
			CargoType:   o.CargoInfo,
			TruckType:   truckType,
			FirstDate:   o.CreatedAt.Format("2006-01-02"),
		})
	}

	sort.Slice(results, func(i, j int) bool {
		switch filter.SortBy {
		case "margin":
			return results[i].MarginRub > results[j].MarginRub
		case "rate":
			return results[i].DonorPrice > results[j].DonorPrice
		case "rub_km":
			return results[i].DonorRubKm > results[j].DonorRubKm
		default:
			return results[i].Score > results[j].Score
		}
	})

	if len(results) > filter.TopN {
		results = results[:filter.TopN]
	}

	return results
}

// ConvertOrdersToGoldenTen легаси-обертка
func ConvertOrdersToGoldenTen(orders []models.ATIOrder, mode, cityFilter string, minRubKm float64, topN int) []GoldenTenCargo {
	return ConvertOrdersToGoldenTenFiltered(orders, GoldenTenFilter{
		Mode:       mode,
		CityFilter: cityFilter,
		MinRubKm:   minRubKm,
		TopN:       topN,
	})
}
