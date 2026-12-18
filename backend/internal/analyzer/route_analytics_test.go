package analyzer_test

import (
	"strings"
	"testing"

	"doclogista/backend/internal/analyzer"
)

func TestCalculateRouteAnalytics(t *testing.T) {
	params := analyzer.RouteParams{
		DistanceKm:       1000.0,
		WeightTon:        20.0,
		GrossRateRub:     120000.0,
		DriverPayRub:     85000.0,
		DieselPriceRub:   75.0,
		DieselNormL100Km: 33.0,
		FromLat:          55.7558,
		FromLon:          37.6173,
		ToLat:            56.8389,
		ToLon:            60.6057,
	}

	res := analyzer.CalculateRouteAnalytics(params)

	if res.DistanceKm != 1000.0 {
		t.Errorf("Expected distance 1000, got %.1f", res.DistanceKm)
	}

	// 1000 км * (33 / 100) = 330 литров
	if res.FuelLiters != 330.0 {
		t.Errorf("Expected fuel liters 330, got %.1f", res.FuelLiters)
	}

	// 330 л * 75 ₽ = 24750 ₽
	if res.FuelCostRub != 24750.0 {
		t.Errorf("Expected fuel cost 24750, got %.1f", res.FuelCostRub)
	}

	// 20т ТС: Платон на 850 км (85% от 1000 км) = 850 * 3.05 = 2593 ₽
	if res.PlatonTollRub <= 0 {
		t.Errorf("Expected positive Platon toll, got %.1f", res.PlatonTollRub)
	}

	// Валовая маржа экспедитора: 120000 - 85000 = 35000 ₽
	if res.GrossMarginRub != 35000.0 {
		t.Errorf("Expected gross margin 35000, got %.1f", res.GrossMarginRub)
	}

	// Ставка за км: 120000 / 1000 = 120 ₽/км
	if res.RatePerKm != 120.0 {
		t.Errorf("Expected rate per km 120.0, got %.1f", res.RatePerKm)
	}

	// Ссылка на Яндекс.Карты
	if !strings.Contains(res.YandexMapURL, "static-maps.yandex.ru") {
		t.Errorf("Expected valid Yandex Static Map URL, got %s", res.YandexMapURL)
	}
}

func TestCalculateRouteAnalytics_SmallVehicle(t *testing.T) {
	// Газель 3.5т — не облагается Платоном!
	params := analyzer.RouteParams{
		DistanceKm:   500.0,
		WeightTon:    3.5,
		GrossRateRub: 35000.0,
		DriverPayRub: 25000.0,
	}

	res := analyzer.CalculateRouteAnalytics(params)

	if res.PlatonTollRub != 0 {
		t.Errorf("Gazelle <= 3.5t must have 0 Platon toll, got %.1f", res.PlatonTollRub)
	}

	if res.FuelLiters != 70.0 { // 500 * (14 / 100) = 70л
		t.Errorf("Expected 70 liters for Gazelle, got %.1f", res.FuelLiters)
	}
}

func TestParseTravelTime(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"1.10:30:00", "1 дн 10 ч"},
		{"13:14:00", "13 ч 14 мин"},
		{"00:45:00", "45 мин"},
		{"05:00:00", "5 ч"},
		{"00:00:00", ""},
		{"", ""},
	}

	for _, tc := range cases {
		got := analyzer.ParseTravelTime(tc.input)
		if got != tc.expected {
			t.Errorf("ParseTravelTime(%q) = %q, expected %q", tc.input, got, tc.expected)
		}
	}
}

func TestCalculateRouteAnalytics_ExplicitZeroPlaton(t *testing.T) {
	// ТС 20т, но маршрут региональный без федеральных трасс (PlatonKm = -1)
	params := analyzer.RouteParams{
		DistanceKm: 300.0,
		WeightTon:  20.0,
		PlatonKm:   -1.0, // Явный запрет Платона
	}

	res := analyzer.CalculateRouteAnalytics(params)
	if res.PlatonTollRub != 0 {
		t.Errorf("Expected 0 Platon toll for exempt route, got %.1f", res.PlatonTollRub)
	}
}

