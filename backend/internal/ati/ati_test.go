package ati_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"doclogista/backend/internal/ati"
)

func TestSanitizeNotes(t *testing.T) {
	raw := `Погрузка на заводе: ООО "СеверСтальТрейд", г. Череповец. 
	Контакт диспетчера: +7 (921) 123-45-67, или звонить 89051112233. 
	Почта для заявок: logist@severstal-trade.ru. Ссылка: https://severstal.ru/loads.
	Требуется тент 20т, верхняя погрузка.`

	cleaned := ati.SanitizeNotes(raw)

	// Проверяем, что телефоны, email и прямые ссылки вычищены
	if strings.Contains(cleaned, "921") || strings.Contains(cleaned, "89051112233") {
		t.Errorf("Sanitizer failed to remove phone numbers: %s", cleaned)
	}
	if strings.Contains(cleaned, "severstal-trade.ru") {
		t.Errorf("Sanitizer failed to remove email: %s", cleaned)
	}
	if strings.Contains(cleaned, "https://") {
		t.Errorf("Sanitizer failed to remove URL: %s", cleaned)
	}
	if strings.Contains(cleaned, `ООО "СеверСтальТрейд"`) {
		t.Errorf("Sanitizer failed to mask company name: %s", cleaned)
	}

	// Проверяем, что полезная информация (тент 20т) осталась
	if !strings.Contains(cleaned, "тент 20т") {
		t.Errorf("Sanitizer accidentally removed cargo requirements: %s", cleaned)
	}
}

func TestSanitizeNoteDetailed(t *testing.T) {
	raw := `Выгрузка на РЦ. Транзит 36 часов, строго в 2 водителя! ADR 3 класс. Кругорейс не предлагать. Контакт: +7 900 000-00-00, dispatch@example.com.`
	pub, internal := ati.SanitizeNoteDetailed(raw)

	// В публичной ноте не должно быть транзита, 2 водителей, ADR, кругорейса, контактов
	for _, forbidden := range []string{"транзит", "2 водителя", "adr", "кругорейс", "900 000-00-00", "dispatch@example.com"} {
		if strings.Contains(strings.ToLower(pub), forbidden) {
			t.Errorf("Public note still contains forbidden text %q: %s", forbidden, pub)
		}
	}

	// Во внутреннем комментарии должны быть зафиксированы условия и контакты
	if !strings.Contains(internal, "36 часов") && !strings.Contains(internal, "36") {
		t.Errorf("Internal note missing transit time: %s", internal)
	}
	if !strings.Contains(internal, "водител") && !strings.Contains(internal, "Условия") {
		t.Errorf("Internal note missing crew info: %s", internal)
	}
	if !strings.Contains(internal, "900 000-00-00") {
		t.Errorf("Internal note missing phone: %s", internal)
	}
	if !strings.Contains(internal, "dispatch@example.com") {
		t.Errorf("Internal note missing email: %s", internal)
	}
}

func TestCalculateMargin(t *testing.T) {
	donorRate := 160000.0 // Ставка прямого заказчика
	ourRate := 142000.0   // Ставка перевозчику

	marginRub, marginPct := ati.CalculateMargin(donorRate, ourRate)

	if marginRub != 18000.0 {
		t.Errorf("Expected margin 18000, got %.2f", marginRub)
	}
	expectedPct := (18000.0 / 160000.0) * 100.0
	if marginPct != expectedPct {
		t.Errorf("Expected margin percent %.2f, got %.2f", expectedPct, marginPct)
	}
}

func TestStealthCloning(t *testing.T) {
	mockClient := ati.NewMockATIClient()
	req := &ati.StealthCloneRequest{
		DonorLoadID:   "donor-45678",
		DonorRate:     150000.0,
		OurRate:       135000.0,
		StealthListID: "list-hide-from-shipper-99",
		RawNotes:      "Завод ЗАО \"ТехСнаб\", телефон 8-999-123-45-67, звонить строго до 18:00.",
		RouteFrom:     "Москва",
		RouteTo:       "Казань",
		CargoInfo:     "ТНП",
	}

	res, err := mockClient.PublishStealthLoad(context.Background(), "test-token", req)
	if err != nil {
		t.Fatalf("PublishStealthLoad failed: %v", err)
	}

	if res.MarginRub != 15000.0 {
		t.Errorf("Expected margin 15000, got %.2f", res.MarginRub)
	}
	if strings.Contains(res.CleanedNotes, "8-999-123-45-67") {
		t.Errorf("Leaked phone in published notes: %s", res.CleanedNotes)
	}
	if res.Status != "published" {
		t.Errorf("Expected status published, got %s", res.Status)
	}
}

func TestDualRadar_ResponseDeltaDetection(t *testing.T) {
	mockClient := ati.NewMockATIClient()
	radar := ati.NewDualRadarService(mockClient)
	ctx := context.Background()

	// 1-й опрос: инициализирует слепок
	events1, err := radar.PollOnceResponse(ctx, "comp-1", "test-token")
	if err != nil {
		t.Fatalf("Poll 1 failed: %v", err)
	}
	if len(events1) != 0 {
		t.Errorf("Expected 0 delta events on first poll, got %d", len(events1))
	}

	// 2-й опрос: моделируем поступление НОВОГО отклика перевозчика
	mockClient.Responses["load-101"] = append(mockClient.Responses["load-101"], ati.ATIResponse{
		ResponseID:   "resp-2",
		LoadID:       "load-101",
		CarrierID:    "ati-55555",
		CarrierName:  "ООО Магистраль",
		PriceNDS:     138000.0,
		CreatedAt:    time.Now(),
	})

	events2, err := radar.PollOnceResponse(ctx, "comp-1", "test-token")
	if err != nil {
		t.Fatalf("Poll 2 failed: %v", err)
	}
	if len(events2) != 1 {
		t.Fatalf("Expected 1 new response event, got %d", len(events2))
	}

	if events2[0].Type != ati.EventNewResponse {
		t.Errorf("Expected event type new_response, got %s", events2[0].Type)
	}
	if !strings.Contains(events2[0].Message, "ООО Магистраль") {
		t.Errorf("Message does not contain carrier name: %s", events2[0].Message)
	}
}

func TestCheckResponsesForLoads_ZeroNPlusOneCalls(t *testing.T) {
	mockClient := ati.NewMockATIClient()
	radar := ati.NewDualRadarService(mockClient)
	ctx := context.Background()

	// 14 грузов без откликов (как в реальном боевом аккаунте АТИ)
	loads := make([]ati.RawATILoad, 14)
	for i := 0; i < 14; i++ {
		loads[i] = ati.RawATILoad{
			ID:            "empty-load-" + string(rune('a'+i)),
			ResponseCount: 0,
			OfferCount:    0,
		}
	}

	events, err := radar.CheckResponsesForLoads(ctx, "comp-test", "token", loads)
	if err != nil {
		t.Fatalf("CheckResponsesForLoads failed: %v", err)
	}

	if len(events) != 0 {
		t.Fatalf("Expected 0 events for empty loads, got %d", len(events))
	}
}

func TestDailyQuotaTracker_Enforces500Limit(t *testing.T) {
	tracker := ati.NewDailyQuotaTracker()
	companyKey := "company-abc"

	status := tracker.GetStatus(companyKey)
	if status.DailyLimit != 500 {
		t.Errorf("Expected daily limit 500, got %d", status.DailyLimit)
	}
	if status.Remaining != 500 {
		t.Errorf("Expected remaining 500, got %d", status.Remaining)
	}
	if status.PublishedToday != 0 {
		t.Errorf("Expected published 0, got %d", status.PublishedToday)
	}

	// Имитируем 500 успешных публикаций
	for i := 0; i < 500; i++ {
		if err := tracker.CheckAndIncrement(companyKey); err != nil {
			t.Fatalf("Unexpected error at publish %d: %v", i+1, err)
		}
	}

	statusAfter500 := tracker.GetStatus(companyKey)
	if statusAfter500.Remaining != 0 {
		t.Errorf("Expected remaining 0, got %d", statusAfter500.Remaining)
	}
	if statusAfter500.PublishedToday != 500 {
		t.Errorf("Expected published 500, got %d", statusAfter500.PublishedToday)
	}

	// 501-я публикация ОБЯЗАНА отклониться с ErrDailyQuotaExceeded
	err501 := tracker.CheckAndIncrement(companyKey)
	if err501 == nil {
		t.Fatalf("Expected ErrDailyQuotaExceeded on 501st publish, got nil")
	}
	if !strings.Contains(err501.Error(), "quota exceeded") {
		t.Errorf("Expected quota exceeded error message, got: %v", err501)
	}
}

func TestDailyQuotaTracker_UpdatesLimit5000(t *testing.T) {
	tracker := ati.NewDailyQuotaTracker()
	companyKey := "company-test-updates"

	status := tracker.GetStatus(companyKey)
	if status.UpdatesLimit != 5000 {
		t.Errorf("Expected updates limit 5000, got %d", status.UpdatesLimit)
	}
	if status.UpdatesRemaining != 5000 {
		t.Errorf("Expected updates remaining 5000, got %d", status.UpdatesRemaining)
	}
	if status.UpdatesToday != 0 {
		t.Errorf("Expected updates today 0, got %d", status.UpdatesToday)
	}

	// Выполняем 5000 операций редактирования
	for i := 0; i < 5000; i++ {
		if err := tracker.CheckAndIncrementUpdate(companyKey); err != nil {
			t.Fatalf("Unexpected error at update %d: %v", i+1, err)
		}
	}

	statusAfter5000 := tracker.GetStatus(companyKey)
	if statusAfter5000.UpdatesRemaining != 0 {
		t.Errorf("Expected updates remaining 0, got %d", statusAfter5000.UpdatesRemaining)
	}
	if statusAfter5000.UpdatesToday != 5000 {
		t.Errorf("Expected updates today 5000, got %d", statusAfter5000.UpdatesToday)
	}

	// 5001-я операция редактирования ОБЯЗАНА отклониться с ErrDailyUpdatesExceeded
	err5001 := tracker.CheckAndIncrementUpdate(companyKey)
	if err5001 == nil {
		t.Fatalf("Expected ErrDailyUpdatesExceeded on 5001st update, got nil")
	}
	if !strings.Contains(err5001.Error(), "updates quota exceeded") {
		t.Errorf("Expected updates quota exceeded error message, got: %v", err5001)
	}
}

func TestDailyQuotaTracker_MultiContactsMultiplier(t *testing.T) {
	tracker := ati.NewDailyQuotaTracker()
	companyKey := "firm-with-3-contacts"

	// У фирмы 3 контакта: 3 * 500 = 1500 операций создания грузов
	tracker.SetContactsCount(companyKey, 3)

	status := tracker.GetStatus(companyKey)
	if status.DailyLimit != 1500 {
		t.Errorf("Expected daily limit 1500 for 3 contacts, got %d", status.DailyLimit)
	}
	if status.ContactsCount != 3 {
		t.Errorf("Expected contacts count 3, got %d", status.ContactsCount)
	}

	// Моделируем 1500 постов
	for i := 0; i < 1500; i++ {
		if err := tracker.CheckAndIncrement(companyKey); err != nil {
			t.Fatalf("Unexpected error at publish %d: %v", i+1, err)
		}
	}

	// 1501-й пост должен превысить лимит
	if err := tracker.CheckAndIncrement(companyKey); err == nil {
		t.Fatalf("Expected quota exceeded on 1501st publish with 3 contacts")
	}
}

func TestATIClient_UsageStatistics(t *testing.T) {
	mockClient := ati.NewMockATIClient()
	stats, err := mockClient.GetUsageStatistics(context.Background(), "mock-token")
	if err != nil {
		t.Fatalf("GetUsageStatistics failed: %v", err)
	}

	if stats.MonthlyLimit <= 0 {
		t.Errorf("Expected MonthlyLimit > 0, got %d", stats.MonthlyLimit)
	}
	if stats.RemainingRequests <= 0 {
		t.Errorf("Expected RemainingRequests > 0, got %d", stats.RemainingRequests)
	}
	if stats.CounterResetDate.IsZero() {
		t.Errorf("Expected CounterResetDate to be set")
	}
}

func TestSanitizeNoteDetailed_CyrillicADRAndSlang(t *testing.T) {
	raw := "Срочно! АДР 3 класс. 2 водилы в кабине, 30 часов транзит. Звонить 8-900-111-22-33."
	pub, internal := ati.SanitizeNoteDetailed(raw)

	if strings.Contains(strings.ToLower(pub), "адр") {
		t.Errorf("Failed to strip Cyrillic АДР from public note: %s", pub)
	}
	if strings.Contains(strings.ToLower(pub), "водил") {
		t.Errorf("Failed to strip 'водилы' from public note: %s", pub)
	}
	if strings.Contains(strings.ToLower(pub), "транзит") {
		t.Errorf("Failed to strip 'транзит' from public note: %s", pub)
	}
	if strings.Contains(pub, "8-900-111-22-33") {
		t.Errorf("Failed to strip phone from public note: %s", pub)
	}

	if !strings.Contains(internal, "АДР") && !strings.Contains(internal, "адр") && !strings.Contains(internal, "3") {
		t.Errorf("Internal note should retain ADR condition: %s", internal)
	}
}

func TestBuildDonorInternalComment_LimitsTo128Runes(t *testing.T) {
	firm := "ООО ОченьДлиннаяЛогистическаяКомпанияФедеральногоМасштаба"
	name := "Александр Сергеевич Пушкин"
	phone := "+7 (999) 123-45-67"
	email := "alexander.pushkin@verylongdomainlogisticcompany.ru"
	atiID := "123456"
	rate := 150000.0
	existing := "Специфические требования к погрузке: чистый сухой прицеп, ремни 4 штуки, заезд с улицы Ленина через КПП 2."

	comment := ati.BuildDonorInternalComment(firm, name, phone, email, atiID, rate, existing)

	runes := []rune(comment)
	if len(runes) > 128 {
		t.Errorf("Comment exceeded 128 runes limit: %d runes: %s", len(runes), comment)
	}
	if !strings.Contains(comment, "150") {
		t.Errorf("Comment missing rate information: %s", comment)
	}
	if !strings.Contains(comment, "123-45-67") && !strings.Contains(comment, "Пушкин") {
		t.Errorf("Comment missing essential contact: %s", comment)
	}
}

func TestATIClient_InternalCommentsLifecycle(t *testing.T) {
	mockClient := ati.NewMockATIClient()
	ctx := context.Background()

	loadID := "load-test-99"
	comment := "ООО Вектор\nИван: +79220001122\n120т с НДС"

	err := mockClient.SetLoadInternalComment(ctx, "mock-token", loadID, comment)
	if err != nil {
		t.Fatalf("SetLoadInternalComment failed: %v", err)
	}

	if mockClient.InternalComments[loadID] != comment {
		t.Errorf("Expected comment %q, got %q", comment, mockClient.InternalComments[loadID])
	}

	err = mockClient.DeleteLoadInternalComment(ctx, "mock-token", loadID)
	if err != nil {
		t.Fatalf("DeleteLoadInternalComment failed: %v", err)
	}

	if _, exists := mockClient.InternalComments[loadID]; exists {
		t.Errorf("Expected comment to be deleted")
	}
}

func TestCitiesCacheResolverAndLookup(t *testing.T) {
	count, err := ati.InitCitiesCache("../../assets/cities_cache.json")
	if err != nil {
		t.Fatalf("Failed to init cities cache: %v", err)
	}
	if count < 1000 {
		t.Errorf("Expected >= 1000 cities loaded, got %d", count)
	}

	// City 1: Санкт-Петербург
	name1 := ati.ResolveCityName(1)
	if !strings.Contains(name1, "Санкт-Петербург") {
		t.Errorf("City 1 should resolve to СПб, got %s", name1)
	}

	// City 3: Апшеронск
	name3 := ati.ResolveCityName(3)
	if !strings.Contains(name3, "Апшеронск") {
		t.Errorf("City 3 should resolve to Апшеронск, got %s", name3)
	}

	// Reverse lookup by name
	idSpb := ati.FindCityID("Санкт-Петербург")
	if idSpb != 1 {
		t.Errorf("Expected CityID 1 for Санкт-Петербург, got %d", idSpb)
	}

	// Autocomplete lookup
	results := ati.LookupCities("Новосиб", 5)
	if len(results) == 0 {
		t.Errorf("Expected search results for 'Новосиб', got 0")
	}
	if !strings.Contains(results[0].CityName, "Новосибирск") {
		t.Errorf("Expected top result for 'Новосиб' to be Новосибирск, got %s", results[0].CityName)
	}
}

func TestCitiesCache_CyrillicYoAndPrefixes(t *testing.T) {
	_, err := ati.InitCitiesCache("../../assets/cities_cache.json")
	if err != nil {
		t.Fatalf("Failed to init cities cache: %v", err)
	}

	// 1. Поиск с 'е' должен находить города с 'ё' (Орел -> Орёл)
	resOrel := ati.LookupCities("Орел", 5)
	if len(resOrel) == 0 {
		t.Errorf("Expected search for 'Орел' to match 'Орёл', got 0 results")
	} else if !strings.Contains(resOrel[0].CityName, "Ор") {
		t.Errorf("Top result for 'Орел' should contain Орёл/Орел, got: %s", resOrel[0].CityName)
	}

	// 2. Проверка отрезания префиксов населенных пунктов
	idMsk := ati.FindCityID("г. Москва")
	if idMsk != 3611 {
		t.Errorf("FindCityID('г. Москва') expected 3611, got %d", idMsk)
	}

	idSpb := ati.FindCityID("город Санкт-Петербург")
	if idSpb != 1 {
		t.Errorf("FindCityID('город Санкт-Петербург') expected 1, got %d", idSpb)
	}

	idEkb := ati.FindCityID("г. Екатеринбург")
	if idEkb != 60 {
		t.Errorf("FindCityID('г. Екатеринбург') expected 60, got %d", idEkb)
	}

	idArzamas := ati.FindCityID("г. Арзамас")
	if idArzamas != 11 {
		t.Errorf("FindCityID('г. Арзамас') expected 11, got %d", idArzamas)
	}
}

func TestPublishStealthLoad_FullOpenAPIContract(t *testing.T) {
	mockClient := ati.NewMockATIClient()
	req := &ati.StealthCloneRequest{
		DonorLoadID:   "donor-openapi-99",
		DonorRate:     200000.0,
		OurRate:       174000.0, // Снятие маржи ~13%
		StealthListID: "stealth-list-777",
		RawNotes:      "Завод 'Северный Бетон', диспетчер +79110002233, звонить с 8 до 17. Тент 20т.",
		RouteFrom:     "Москва",
		RouteTo:       "Казань",
		CargoInfo:     "Оборудование и запчасти",
		DonorFirmName: "ООО 'ПромТорг'",
		DonorPhone:    "+7 (911) 000-22-33",
		Loading: &ati.CloneLocation{
			CityID: 3611,
			City:   "Москва",
			Street: "ул. Складочная, 3",
		},
		Unloading: &ati.CloneLocation{
			CityID: 11,
			City:   "Казань",
			Street: "Сибирский тракт, 34",
		},
		Cargo: &ati.CloneCargo{
			CargoType:   "Оборудование",
			CargoTypeID: 46,
			Weight:      20.0,
			Volume:      86.0,
			DogruzType:  1,
		},
		Transport: &ati.CloneTransport{
			CarType:                     5, // 1 (Тент) | 4 (Рефрижератор)
			CarTypeString:               "5",
			LoadingType:                 7, // верх + бок + зад
			LoadingLogicalOperatorStr:   "OR",
			UnloadingType:               4, // зад
			UnloadingLogicalOperatorStr: "AND",
			TrucksQuantity:              1,
			Koniki:                      true,
			Stsepka:                     false,
			TIR:                         true,
		},
		Payment: &ati.ClonePayment{
			CurrencyID:    1,
			MoneyType:     1,
			SumWithNDS:    174000.0,
			SumWithoutNDS: 145000.0,
			PayDays:       5,
			FixedRate:     true,
			Torg:          false,
		},
	}

	resp, err := mockClient.PublishStealthLoad(context.Background(), "mock-token", req)
	if err != nil {
		t.Fatalf("PublishStealthLoad failed: %v", err)
	}

	if resp.MarginRub != 26000.0 {
		t.Errorf("Expected margin 26000, got %.2f", resp.MarginRub)
	}
	expectedPct := (26000.0 / 200000.0) * 100.0
	if resp.MarginPercent != expectedPct {
		t.Errorf("Expected margin percent %.2f, got %.2f", expectedPct, resp.MarginPercent)
	}

	// Проверяем, что клон содержит корректные параметры
	if resp.ClonedLoadID == "" {
		t.Errorf("ClonedLoadID should not be empty")
	}
}


