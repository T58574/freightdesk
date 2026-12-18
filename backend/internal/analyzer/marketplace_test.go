package analyzer

import (
	"testing"
)

func TestDetectMarketplace(t *testing.T) {
	tests := []struct {
		name           string
		cargoType      string
		note           string
		routeFrom      string
		routeTo        string
		expectedTag    string
		expectedNoWB   bool
		expectedMarket bool
	}{
		{
			name:           "Standard WB load",
			cargoType:      "Одежда и обувь",
			note:           "Выгрузка на склад Коледино, обязателен пропуск",
			routeFrom:      "Иваново",
			routeTo:        "Подольск",
			expectedTag:    "WB",
			expectedNoWB:   false,
			expectedMarket: true,
		},
		{
			name:           "Explicit NO WB tag",
			cargoType:      "ТНП 20 тонн",
			note:           "Прямая выгрузка на завод, НЕ ВБ, без очередей",
			routeFrom:      "Москва",
			routeTo:        "Екатеринбург",
			expectedTag:    "NO_WB",
			expectedNoWB:   true,
			expectedMarket: false,
		},
		{
			name:           "Ozon fulfillment",
			cargoType:      "Бытовая техника",
			note:           "РЦ Хоругвино, тайм-слот 14:00",
			routeFrom:      "Санкт-Петербург",
			routeTo:        "Солнечногорск",
			expectedTag:    "OZON",
			expectedNoWB:   false,
			expectedMarket: true,
		},
		{
			name:           "General RC load",
			cargoType:      "Продукты питания",
			note:           "Выгрузка в РЦ Пятерочка, паллеты 1200х800",
			routeFrom:      "Казань",
			routeTo:        "Самара",
			expectedTag:    "RC",
			expectedNoWB:   false,
			expectedMarket: true,
		},
		{
			name:           "Ordinary freight without marketplace",
			cargoType:      "Металлопрокат, трубы 12м",
			note:           "Верхняя погрузка, ремни обязательно",
			routeFrom:      "Челябинск",
			routeTo:        "Пермь",
			expectedTag:    "",
			expectedNoWB:   false,
			expectedMarket: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := DetectMarketplace(tt.cargoType, tt.note, tt.routeFrom, tt.routeTo)
			if info.Tag != tt.expectedTag {
				t.Errorf("Tag mismatch: got %q, want %q", info.Tag, tt.expectedTag)
			}
			if info.IsExplicitNoWB != tt.expectedNoWB {
				t.Errorf("IsExplicitNoWB mismatch: got %v, want %v", info.IsExplicitNoWB, tt.expectedNoWB)
			}
			if info.IsMarketplace != tt.expectedMarket {
				t.Errorf("IsMarketplace mismatch: got %v, want %v", info.IsMarketplace, tt.expectedMarket)
			}
		})
	}
}
