package analyzer

import (
	"context"
	"testing"
	"time"

	"doclogista/backend/internal/ati"
	"doclogista/backend/internal/models"
)

func TestCalcRecommendedDriverRate(t *testing.T) {
	tests := []struct {
		donorPrice     float64
		distKm         float64
		expectedRate   int
		expectedMargin int
	}{
		{donorPrice: 380000, distKm: 1650, expectedRate: 335000, expectedMargin: 45000},
		{donorPrice: 280000, distKm: 1600, expectedRate: 245000, expectedMargin: 35000},
		{donorPrice: 220000, distKm: 1500, expectedRate: 190000, expectedMargin: 30000},
		{donorPrice: 150000, distKm: 1200, expectedRate: 125000, expectedMargin: 25000},
		{donorPrice: 90000, distKm: 800, expectedRate: 75000, expectedMargin: 15000},
		{donorPrice: 0, distKm: 0, expectedRate: 0, expectedMargin: 0},
	}

	for _, tt := range tests {
		rate, margin, rubKm := CalcRecommendedDriverRate(tt.donorPrice, tt.distKm)
		if rate != tt.expectedRate {
			t.Errorf("donorPrice %.0f: expected rate %d, got %d", tt.donorPrice, tt.expectedRate, rate)
		}
		if margin != tt.expectedMargin {
			t.Errorf("donorPrice %.0f: expected margin %d, got %d", tt.donorPrice, tt.expectedMargin, margin)
		}
		if tt.distKm > 0 && rubKm <= 0 {
			t.Errorf("donorPrice %.0f: expected positive rubKm, got %f", tt.donorPrice, rubKm)
		}
	}
}

func TestFindTopProfitableLoads(t *testing.T) {
	mockClient := ati.NewMockATIClient()
	mockClient.OwnerCargos["test-donor-1"] = []ati.TrackedOwnerCargo{
		{
			CargoID:    "cargo-101",
			OwnerAtiID: "test-donor-1",
			RouteFrom:  "Екатеринбург",
			RouteTo:    "Новосибирск",
			RateNDS:    240000,
			WeightTon:  20.0,
			VolumeM3:   86.0,
			CargoType:  "ТНП",
			UpdatedAt:  time.Now(),
		},
		{
			CargoID:    "cargo-102",
			OwnerAtiID: "test-donor-1",
			RouteFrom:  "Москва",
			RouteTo:    "Томск",
			RateNDS:    360000,
			WeightTon:  20.0,
			VolumeM3:   92.0,
			CargoType:  "Оборудование",
			UpdatedAt:  time.Now(),
		},
	}

	owners := []models.CargoOwner{
		{
			ATIID:     "test-donor-1",
			Name:      "ООО Тестовый Донор",
			IsTracked: true,
		},
	}

	ctx := context.Background()
	results := FindTopProfitableLoads(ctx, mockClient, "token", owners, "siberia", "", 50.0, "all", 10)

	if len(results) == 0 {
		t.Fatalf("Expected profitable loads, got empty list")
	}

	top := results[0]
	if top.CityFrom != "Екатеринбург" || top.CityTo != "Новосибирск" {
		t.Errorf("Expected Ekb -> Nsk route, got %s -> %s", top.CityFrom, top.CityTo)
	}
	if top.MarginRub != 30000 {
		t.Errorf("Expected margin 30000, got %d", top.MarginRub)
	}
	if top.Score <= 0 {
		t.Errorf("Expected positive score, got %f", top.Score)
	}
}

func TestFindTopProfitableLoadsFiltered_RouteRadiusWeight(t *testing.T) {
	mockClient := ati.NewMockATIClient()
	mockClient.OwnerCargos["test-donor-2"] = []ati.TrackedOwnerCargo{
		{
			CargoID:    "cargo-201",
			OwnerAtiID: "test-donor-2",
			RouteFrom:  "Подольск", // ~35 км от Москвы
			RouteTo:    "Казань",
			RateNDS:    150000,
			WeightTon:  5.0,
			CargoType:  "Тент 5т",
			UpdatedAt:  time.Now(),
		},
		{
			CargoID:    "cargo-202",
			OwnerAtiID: "test-donor-2",
			RouteFrom:  "Москва",
			RouteTo:    "Казань",
			RateNDS:    220000,
			WeightTon:  20.0,
			CargoType:  "Тент 20т",
			UpdatedAt:  time.Now(),
		},
		{
			CargoID:    "cargo-203",
			OwnerAtiID: "test-donor-2",
			RouteFrom:  "Санкт-Петербург",
			RouteTo:    "Краснодар",
			RateNDS:    280000,
			WeightTon:  20.0,
			CargoType:  "Рефрижератор",
			UpdatedAt:  time.Now(),
		},
	}

	owners := []models.CargoOwner{
		{
			ATIID:     "test-donor-2",
			Name:      "ООО Мультидонор",
			IsTracked: true,
		},
	}

	ctx := context.Background()

	// 1. Поиск: Откуда "Москва", Радиус 50 км -> Должен найти и Москву, и Подольск (в радиусе 35 км)!
	resRadius := FindTopProfitableLoadsFiltered(ctx, mockClient, "token", owners, GoldenTenFilter{
		FromCity:     "Москва",
		FromRadiusKm: 50,
		ToCity:       "Казань",
		TopN:         10,
	})
	if len(resRadius) != 2 {
		t.Fatalf("Expected 2 loads within 50km radius of Moscow, got %d", len(resRadius))
	}

	// 2. Фильтр по весу: только до 10т
	resWeight := FindTopProfitableLoadsFiltered(ctx, mockClient, "token", owners, GoldenTenFilter{
		FromCity:     "Москва",
		FromRadiusKm: 50,
		MaxWeight:    10.0,
		TopN:         10,
	})
	if len(resWeight) != 1 || resWeight[0].CityFrom != "Подольск" {
		t.Fatalf("Expected only Podolsk (5t), got %d loads", len(resWeight))
	}

	// 3. Сортировка по ставке заказчика (SortBy: "rate")
	resSortRate := FindTopProfitableLoadsFiltered(ctx, mockClient, "token", owners, GoldenTenFilter{
		SortBy: "rate",
		TopN:   10,
	})
	if len(resSortRate) == 0 || resSortRate[0].DonorPrice < 280000 {
		t.Fatalf("Expected top donor rate to be 280000, got %v", resSortRate[0].DonorPrice)
	}
}

