package analyzer

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	// DefaultDieselPriceRub стандартная цена дизельного топлива в РФ (₽/литр)
	DefaultDieselPriceRub = 75.0
	// DefaultConsumptionNorm стандартная норма расхода топлива на 100 км для 20-тонной еврофуры (л/100 км)
	DefaultConsumptionNorm = 33.0
	// PlatonRatePerKm официальный тариф системы взимания платы «Платон» для ТС свыше 12 тонн (₽/км)
	PlatonRatePerKm = 3.05
	// AverageTruckSpeedKmH средняя коммерческая скорость грузового автопоезда с учетом погрузок и светофоров (км/ч)
	AverageTruckSpeedKmH = 65.0
)

// RouteAnalytics содержит полный расчет логистики, расходов и чистой доходности рейса
type RouteAnalytics struct {
	DistanceKm       float64 `json:"distance_km"`
	WeightTon        float64 `json:"weight_ton"`
	TravelTimeHours  float64 `json:"travel_time_hours"`
	TravelTimeHuman  string  `json:"travel_time_human"`
	FuelLiters       float64 `json:"fuel_liters"`
	FuelCostRub      float64 `json:"fuel_cost_rub"`
	DieselPriceRub   float64 `json:"diesel_price_rub"`
	DieselNormL100Km float64 `json:"diesel_norm_l_100km"`
	PlatonTollRub    float64 `json:"platon_toll_rub"`
	TollRoadsKm      float64 `json:"toll_roads_km"`
	GrossRateRub     float64 `json:"gross_rate_rub"`
	DriverPayRub     float64 `json:"driver_pay_rub"`
	GrossMarginRub   float64 `json:"gross_margin_rub"`   // GrossRate - DriverPay
	NetProfitRub     float64 `json:"net_profit_rub"`     // GrossRate - DriverPay - Fuel - Platon
	MarginPercent    float64 `json:"margin_percent"`     // NetProfit / GrossRate * 100
	RatePerKm        float64 `json:"rate_per_km"`        // GrossRate / Distance
	YandexMapURL     string  `json:"yandex_map_url,omitempty"`
}

// RouteParams входные параметры для расчета аналитики маршрута
type RouteParams struct {
	DistanceKm       float64 `json:"distance_km"`
	WeightTon        float64 `json:"weight_ton"`
	GrossRateRub     float64 `json:"gross_rate_rub"`
	DriverPayRub     float64 `json:"driver_pay_rub"`
	DieselPriceRub   float64 `json:"diesel_price_rub"`
	DieselNormL100Km float64 `json:"diesel_norm_l_100km"`
	PlatonKm         float64 `json:"platon_km"`
	TollRoadsKm      float64 `json:"toll_roads_km"`
	TravelTimeStr    string  `json:"travel_time_str,omitempty"`
	FromLat          float64 `json:"from_lat"`
	FromLon          float64 `json:"from_lon"`
	ToLat            float64 `json:"to_lat"`
	ToLon            float64 `json:"to_lon"`
}

// CalculateRouteAnalytics производит расчет затрат на рейс (топливо, Платон, время пути, чистая прибыль)
func CalculateRouteAnalytics(p RouteParams) RouteAnalytics {
	dist := p.DistanceKm
	if dist < 0 {
		dist = 0
	}

	weight := p.WeightTon
	if weight <= 0 {
		weight = 20.0 // По умолчанию стандартный евро-полуприцеп 20т
	}

	dieselPrice := p.DieselPriceRub
	if dieselPrice <= 0 {
		dieselPrice = DefaultDieselPriceRub
	}

	norm := p.DieselNormL100Km
	if norm <= 0 {
		// Калибровка нормы в зависимости от тоннажа
		if weight <= 3.5 {
			norm = 14.0 // Газель
		} else if weight <= 5.0 {
			norm = 19.0 // Пятитонник
		} else if weight <= 10.0 {
			norm = 25.0 // Десятитонник
		} else {
			norm = DefaultConsumptionNorm // 20т еврофура
		}
	}

	// 1. Расход и стоимость топлива
	fuelLiters := 0.0
	fuelCost := 0.0
	if dist > 0 {
		fuelLiters = math.Round(dist * (norm / 100.0))
		fuelCost = math.Round(fuelLiters * dieselPrice)
	}

	// 2. Расчет системы «Платон» (только для грузовиков свыше 12 тонн)
	platonToll := 0.0
	if weight >= 12.0 && dist > 0 {
		platonDist := 0.0
		if p.PlatonKm > 0 {
			platonDist = p.PlatonKm
		} else if p.PlatonKm == 0 {
			// Если точная протяженность федеральных трасс не передана (0), оцениваем ~85%
			platonDist = dist * 0.85
		} else {
			// Отрицательное значение (напр. -1) означает явное отсутствие Платона на маршруте
			platonDist = 0.0
		}
		platonToll = math.Round(platonDist * PlatonRatePerKm)
	}

	// 3. Расчет времени движения по тахографу РФ (9 часов за рулем + 11 часов отдыха)
	travelHours := 0.0
	travelHuman := ""
	if dist > 0 {
		drivingHours := dist / AverageTruckSpeedKmH
		// Количество обязательных межсменных перерывов по 11 часов (ЕСТР / 424-ФЗ)
		restCycles := math.Floor(drivingHours / 9.0)
		totalHours := drivingHours + (restCycles * 11.0)
		travelHours = math.Round(totalHours*10) / 10

		days := int(travelHours / 24)
		remHours := int(travelHours) % 24
		mins := int((travelHours - math.Floor(travelHours)) * 60)

		var parts []string
		if days > 0 {
			parts = append(parts, fmt.Sprintf("%d дн", days))
		}
		if remHours > 0 || days == 0 {
			parts = append(parts, fmt.Sprintf("%d ч", remHours))
		}
		if mins > 0 && days == 0 {
			parts = append(parts, fmt.Sprintf("%d мин", mins))
		}
		travelHuman = strings.Join(parts, " ")
	}

	// Если передана точная строка времени в пути от ATI.SU, используем ее парсинг
	if p.TravelTimeStr != "" {
		if parsed := ParseTravelTime(p.TravelTimeStr); parsed != "" {
			travelHuman = parsed
		}
	}

	// 4. Финансовые показатели
	grossMargin := p.GrossRateRub - p.DriverPayRub
	netProfit := p.GrossRateRub - p.DriverPayRub - fuelCost - platonToll

	marginPct := 0.0
	if p.GrossRateRub > 0 {
		marginPct = math.Round((netProfit/p.GrossRateRub)*1000.0) / 10.0
	}

	ratePerKm := 0.0
	if dist > 0 && p.GrossRateRub > 0 {
		ratePerKm = math.Round((p.GrossRateRub/dist)*10.0) / 10.0
	}

	// 5. Построение ссылки на статическую карту Яндекс.Карт
	mapURL := ""
	if p.FromLat != 0 && p.FromLon != 0 && p.ToLat != 0 && p.ToLon != 0 {
		mapURL = BuildYandexStaticMapURL(p.FromLat, p.FromLon, p.ToLat, p.ToLon, 650, 360)
	}

	return RouteAnalytics{
		DistanceKm:       dist,
		WeightTon:        weight,
		TravelTimeHours:  travelHours,
		TravelTimeHuman:  travelHuman,
		FuelLiters:       fuelLiters,
		FuelCostRub:      fuelCost,
		DieselPriceRub:   dieselPrice,
		DieselNormL100Km: norm,
		PlatonTollRub:    platonToll,
		TollRoadsKm:      p.TollRoadsKm,
		GrossRateRub:     p.GrossRateRub,
		DriverPayRub:     p.DriverPayRub,
		GrossMarginRub:   grossMargin,
		NetProfitRub:     netProfit,
		MarginPercent:    marginPct,
		RatePerKm:        ratePerKm,
		YandexMapURL:     mapURL,
	}
}

// BuildYandexStaticMapURL генерирует ссылку на высокочеткую статическую карту маршрута
func BuildYandexStaticMapURL(fromLat, fromLon, toLat, toLon float64, width, height int) string {
	minLon := math.Min(fromLon, toLon)
	maxLon := math.Max(fromLon, toLon)
	minLat := math.Min(fromLat, toLat)
	maxLat := math.Max(fromLat, toLat)

	dLon := math.Max(0.15, (maxLon-minLon)*0.1)
	dLat := math.Max(0.12, (maxLat-minLat)*0.1)

	bboxStr := fmt.Sprintf("%.4f,%.4f~%.4f,%.4f", minLon-dLon, minLat-dLat, maxLon+dLon, maxLat+dLat)
	ptStr := fmt.Sprintf("%.4f,%.4f,pm2gnm~%.4f,%.4f,pm2rdm", fromLon, fromLat, toLon, toLat)
	plStr := fmt.Sprintf("c:0284c7ff,w:5,%.4f,%.4f,%.4f,%.4f", fromLon, fromLat, toLon, toLat)

	return fmt.Sprintf("https://static-maps.yandex.ru/1.x/?l=map&size=%d,%d&scale=1.8&bbox=%s&pt=%s&pl=%s",
		width, height, bboxStr, ptStr, plStr)
}

// ParseTravelTime парсит строку времени в пути из ATI в человекочитаемый формат: '1 дн 10 ч' или '13 ч 14 мин'
func ParseTravelTime(ttStr string) string {
	s := strings.TrimSpace(ttStr)
	if s == "" || s == "00:00:00" || s == "0" {
		return ""
	}

	days := 0
	timePart := s
	if strings.Contains(s, ".") {
		parts := strings.SplitN(s, ".", 2)
		if d, err := strconv.Atoi(parts[0]); err == nil {
			days = d
		}
		timePart = parts[1]
	}

	tItems := strings.Split(timePart, ":")
	hours := 0
	mins := 0
	if len(tItems) > 0 {
		if h, err := strconv.Atoi(tItems[0]); err == nil {
			hours = h
		}
	}
	if len(tItems) > 1 {
		if m, err := strconv.Atoi(tItems[1]); err == nil {
			mins = m
		}
	}

	var res []string
	if days > 0 {
		res = append(res, fmt.Sprintf("%d дн", days))
	}
	if hours > 0 {
		res = append(res, fmt.Sprintf("%d ч", hours))
	}
	if mins > 0 && days == 0 {
		res = append(res, fmt.Sprintf("%d мин", mins))
	}

	if len(res) > 0 {
		return strings.Join(res, " ")
	}
	if hours > 0 {
		return fmt.Sprintf("%d ч", hours)
	}
	return ""
}

