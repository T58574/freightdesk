package ati

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// MockATIClient — минимальный тестовый стаб исключительно для unit-тестов (*_test.go).
// В продакшене не используется (приложение работает исключительно через Live ATI.SU шлюз).
type MockATIClient struct {
	Responses        map[string][]ATIResponse
	CounterOffers    map[string][]CounterOffer
	OwnerCargos      map[string][]TrackedOwnerCargo
	InternalComments map[string]string
	commentsMu       sync.RWMutex
	quotaTracker     *DailyQuotaTracker
}

func NewMockATIClient() *MockATIClient {
	return &MockATIClient{
		InternalComments: make(map[string]string),
		Responses: map[string][]ATIResponse{
			"load-101": {
				{
					ResponseID:   "resp-1",
					LoadID:       "load-101",
					CarrierID:    "ati-99124",
					CarrierName:  "ИП Сидоров А.В.",
					CarrierINN:   "772200112233",
					CarrierPhone: "+7 (925) 123-45-67",
					PriceNDS:     140000.0,
					PriceNoNDS:   125000.0,
					Comment:      "Машина на погрузке завтра в 09:00",
					CreatedAt:    time.Now().Add(-10 * time.Minute),
				},
			},
		},
		CounterOffers: map[string][]CounterOffer{
			"load-101": {
				{
					OfferID:     "offer-1",
					CargoID:     "load-101",
					CarrierName: "ООО ТрансАвто",
					Price:       135000.0,
					Currency:    "RUB",
					State:       "active",
					CreatedAt:   time.Now().Add(-5 * time.Minute),
				},
			},
		},
		OwnerCargos: map[string][]TrackedOwnerCargo{
			"owner-77": {
				{
					CargoID:    "cargo-77-1",
					OwnerAtiID: "owner-77",
					OwnerName:  "ПАО МеталлСнаб",
					RouteFrom:  `{"city": "Липецк"}`,
					RouteTo:    `{"city": "Москва"}`,
					RateNDS:    185000.0,
					WeightTon:  21.5,
					VolumeM3:   86.0,
					CargoType:  "Металлопрокат",
					StateHash:  "hash-v1",
					UpdatedAt:  time.Now(),
				},
			},
		},
		quotaTracker: NewDailyQuotaTracker(),
	}
}

func (m *MockATIClient) GetMyLoads(ctx context.Context, token string) ([]string, error) {
	return []string{"load-101", "load-102"}, nil
}

func (m *MockATIClient) GetMyLoadsDetailed(ctx context.Context, token string) ([]RawATILoad, error) {
	load1 := RawATILoad{
		ID:            "load-101",
		LoadNumber:    "MOCK101",
		Distance:      1840,
		ResponseCount: len(m.Responses["load-101"]),
		OfferCount:    len(m.CounterOffers["load-101"]),
	}
	load1.Loading.CityId = 60
	load1.Unloading.CityId = 80
	load1.Cargo.CargoType = "ТНП"
	load1.Cargo.Weight = 20.0
	load1.Cargo.Volume = 86.0
	load1.Payment.SumWithoutNDS = 145000.0

	load2 := RawATILoad{
		ID:            "load-102",
		LoadNumber:    "MOCK102",
		Distance:      2896,
		ResponseCount: len(m.Responses["load-102"]),
		OfferCount:    len(m.CounterOffers["load-102"]),
	}
	load2.Loading.CityId = 135
	load2.Unloading.CityId = 170
	load2.Cargo.CargoType = "Металлоконструкции"
	load2.Cargo.Weight = 18.5
	load2.Cargo.Volume = 82.0
	load2.Payment.SumWithoutNDS = 365000.0

	return []RawATILoad{load1, load2}, nil
}

func (m *MockATIClient) GetResponses(ctx context.Context, token, loadID string) ([]ATIResponse, error) {
	m.commentsMu.RLock()
	defer m.commentsMu.RUnlock()
	if resps, ok := m.Responses[loadID]; ok {
		return resps, nil
	}
	if strings.HasPrefix(loadID, "mock") || strings.HasPrefix(loadID, "CLONE") || strings.HasPrefix(loadID, "load-") {
		return []ATIResponse{
			{
				ResponseID:   "resp-mock-" + loadID,
				LoadID:       loadID,
				CarrierID:    "ati-998877",
				CarrierName:  "ИП Смирнов А.В.",
				CarrierPhone: "+7 (912) 345-67-89",
				CarrierEmail: "smirnov.trans@mail.ru",
				PriceNDS:     140000.0,
				Comment:      "Готовы загрузиться сегодня, тент 20т 86м3, водитель РФ",
				CreatedAt:    time.Now().Add(-10 * time.Minute),
			},
		}, nil
	}
	return []ATIResponse{}, nil
}

func (m *MockATIClient) GetCounterOffers(ctx context.Context, token, loadID string) ([]CounterOffer, error) {
	m.commentsMu.RLock()
	defer m.commentsMu.RUnlock()
	if offers, ok := m.CounterOffers[loadID]; ok {
		return offers, nil
	}
	if strings.HasPrefix(loadID, "mock") || strings.HasPrefix(loadID, "CLONE") || strings.HasPrefix(loadID, "load-") {
		return []CounterOffer{
			{
				OfferID:     "offer-mock-" + loadID,
				CargoID:     loadID,
				CarrierName: "ООО ТрансМагистраль",
				Price:       138000.0,
				Currency:    "RUB",
				State:       "active",
				CreatedAt:   time.Now().Add(-5 * time.Minute),
			},
		}, nil
	}
	return []CounterOffer{}, nil
}

func (m *MockATIClient) GetOwnerLoads(ctx context.Context, token, ownerAtiID string) ([]TrackedOwnerCargo, error) {
	m.commentsMu.RLock()
	defer m.commentsMu.RUnlock()
	if cargos, ok := m.OwnerCargos[ownerAtiID]; ok {
		return cargos, nil
	}
	return []TrackedOwnerCargo{}, nil
}

func (m *MockATIClient) GetUsageStatistics(ctx context.Context, token string) (*ATIUsageStatistics, error) {
	now := time.Now().UTC()
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
	return &ATIUsageStatistics{
		MonthlyLimit:       10000,
		CurrentPeriodUsage: 342,
		RemainingRequests:  9658,
		CounterResetDate:   tomorrow,
	}, nil
}

func (m *MockATIClient) GetDailyQuotaStatus(companyID string) DailyQuotaStatus {
	return m.quotaTracker.GetStatus(companyID)
}

func (m *MockATIClient) PublishStealthLoad(ctx context.Context, token string, req *StealthCloneRequest) (*StealthCloneResult, error) {
	if err := m.quotaTracker.CheckAndIncrement(token); err != nil {
		return nil, err
	}

	cleaned := SanitizeNotes(req.RawNotes)
	marginRub, marginPct := CalculateMargin(req.DonorRate, req.OurRate)
	return &StealthCloneResult{
		ClonedLoadID:  "mock-cloned-" + req.DonorLoadID,
		DonorLoadID:   req.DonorLoadID,
		DonorRate:     req.DonorRate,
		OurRate:       req.OurRate,
		MarginRub:     marginRub,
		MarginPercent: marginPct,
		CleanedNotes:  cleaned,
		Status:        "published",
	}, nil
}

func (m *MockATIClient) GetFirmInfo(ctx context.Context, token, query string) (*FirmInfoResponse, error) {
	cleanQ := strings.TrimSpace(query)
	if cleanQ == "" {
		return nil, ErrNotFound
	}

	return &FirmInfoResponse{
		AtiID:                cleanQ,
		INN:                  "",
		Name:                 fmt.Sprintf("Контрагент #%s", cleanQ),
		Brand:                fmt.Sprintf("Компания %s", cleanQ),
		City:                 "Не указан",
		Rating:               5.0,
		ScoreDesc:            "Mock-режим тестирования ATI",
		ClaimsCount:          0,
		RecommendationsCount: 0,
		TrafficLight:         "Green",
		Contacts:             []FirmContact{},
	}, nil
}

func (m *MockATIClient) FindLoad(ctx context.Context, token, query string) (map[string]interface{}, error) {
	cleanQ := strings.TrimSpace(query)
	if cleanQ == "" {
		return nil, ErrNotFound
	}

	return map[string]interface{}{
		"id":         "mock-load-" + cleanQ,
		"loadNumber": strings.ToUpper(cleanQ),
		"loading": map[string]interface{}{
			"location":  map[string]interface{}{"city": "Город отправления"},
			"firstDate": time.Now().Format("2006-01-02"),
		},
		"unloading": map[string]interface{}{
			"location": map[string]interface{}{"city": "Город доставки"},
		},
		"route": map[string]interface{}{
			"distance": 1000.0,
		},
		"load": map[string]interface{}{
			"cargoType": "Груз",
			"weight":    20.0,
			"volume":    82.0,
		},
		"rate": map[string]interface{}{
			"priceNds":   100000.0,
			"priceNoNds": 90000.0,
		},
		"firm": map[string]interface{}{
			"id":   "mock-firm",
			"name": "Тестовая фирма",
		},
	}, nil
}

func (m *MockATIClient) GetUnpublishedLoads(ctx context.Context, token string) ([]map[string]interface{}, error) {
	return []map[string]interface{}{
		{
			"id":         "arch-101",
			"loadNumber": "ARCH-101",
			"loading":    map[string]interface{}{"location": map[string]interface{}{"city": "Москва"}},
			"unloading":  map[string]interface{}{"location": map[string]interface{}{"city": "Казань"}},
		},
	}, nil
}

func (m *MockATIClient) RestoreUnpublishedLoads(ctx context.Context, token string, loadIDs []string) error {
	return nil
}

func (m *MockATIClient) DeleteUnpublishedLoad(ctx context.Context, token string, loadID string) error {
	return nil
}

func (m *MockATIClient) SetLoadInternalComment(ctx context.Context, token, loadID, message string) error {
	m.commentsMu.Lock()
	defer m.commentsMu.Unlock()
	if m.InternalComments == nil {
		m.InternalComments = make(map[string]string)
	}
	text := strings.TrimSpace(message)
	runes := []rune(text)
	if len(runes) > 128 {
		text = string(runes[:128])
	}
	m.InternalComments[loadID] = text
	return nil
}

func (m *MockATIClient) DeleteLoadInternalComment(ctx context.Context, token, loadID string) error {
	m.commentsMu.Lock()
	defer m.commentsMu.Unlock()
	if m.InternalComments != nil {
		delete(m.InternalComments, loadID)
	}
	return nil
}

func (m *MockATIClient) ShiftLoadDates(ctx context.Context, token, loadID string, days int) error {
	return m.quotaTracker.CheckAndIncrementUpdate(token)
}

func (m *MockATIClient) GetRequestCount() uint64 {
	return 0
}
