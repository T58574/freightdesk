package api_test

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSettingsWorkflow(t *testing.T) {
	app, _, cleanup := setupTestApp(t)
	defer cleanup()

	// 1. Регистрация
	regPayload := map[string]string{
		"company_name": "ООО «Тест Логистик»",
		"inn":          "7712345678",
		"email":        "admin@test.ru",
		"password":     "SecretPass123!",
		"full_name":    "Главный Диспетчер",
	}
	body, _ := json.Marshal(regPayload)
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Expected 201 on register, got %d: %s", rec.Code, rec.Body.String())
	}

	var regResp map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &regResp)
	token := regResp["token"].(string)

	// 2. Получение настроек (GET /api/v1/settings)
	getReq := httptest.NewRequest("GET", "/api/v1/settings", nil)
	getReq.Header.Set("Authorization", "Bearer "+token)
	getRec := httptest.NewRecorder()
	app.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("Expected 200 on GET /settings, got %d: %s", getRec.Code, getRec.Body.String())
	}

	var settingsResp map[string]interface{}
	_ = json.Unmarshal(getRec.Body.Bytes(), &settingsResp)
	company := settingsResp["company"].(map[string]interface{})
	if company["name"] != "ООО «Тест Логистик»" {
		t.Errorf("Expected company name 'ООО «Тест Логистик»', got %v", company["name"])
	}

	// 3. Обновление реквизитов компании (PUT /api/v1/settings/company)
	compUpdate := map[string]string{
		"name":           "ООО «Боевой Экспресс»",
		"inn":            "7799887766",
		"kpp":            "779901001",
		"ogrn":           "1237700998877",
		"address":        "123000, г. Москва, Пресненская наб., д. 12",
		"director_title": "Генеральный директор",
		"director_name":  "Петров Петр Петрович",
		"phone":          "+7 (495) 999-88-77",
		"email":          "dispatch@combat.ru",
		"bank_name":      "АО «Альфа-Банк»",
		"bik":            "044525593",
		"corr_account":   "30101810200000000593",
		"curr_account":   "40702810100000012345",
		"basis":          "Устава",
	}
	body, _ = json.Marshal(compUpdate)
	putCompReq := httptest.NewRequest("PUT", "/api/v1/settings/company", bytes.NewReader(body))
	putCompReq.Header.Set("Authorization", "Bearer "+token)
	putCompReq.Header.Set("Content-Type", "application/json")
	putCompRec := httptest.NewRecorder()
	app.ServeHTTP(putCompRec, putCompReq)

	if putCompRec.Code != http.StatusOK {
		t.Fatalf("Expected 200 on PUT /settings/company, got %d: %s", putCompRec.Code, putCompRec.Body.String())
	}

	// 4. Обновление настроек ATI.SU с боевым токеном (PUT /api/v1/settings/ati)
	atiUpdate := map[string]interface{}{
		"ati_id":          "1234567",
		"token":           "v1.secret_ati_su_api_token_combat_test_key",
		"stealth_list_id": "998877",
		"polling_enabled": true,
	}
	body, _ = json.Marshal(atiUpdate)
	putAtiReq := httptest.NewRequest("PUT", "/api/v1/settings/ati", bytes.NewReader(body))
	putAtiReq.Header.Set("Authorization", "Bearer "+token)
	putAtiReq.Header.Set("Content-Type", "application/json")
	putAtiRec := httptest.NewRecorder()
	app.ServeHTTP(putAtiRec, putAtiReq)

	if putAtiRec.Code != http.StatusOK {
		t.Fatalf("Expected 200 on PUT /settings/ati, got %d: %s", putAtiRec.Code, putAtiRec.Body.String())
	}

	// 5. Загрузка факсимиле печати (POST /api/v1/settings/stamp)
	bodyBuf := &bytes.Buffer{}
	writer := multipart.NewWriter(bodyBuf)
	part, _ := writer.CreateFormFile("file", "blue_stamp.png")
	// Minimal valid PNG bytes
	pngBytes := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
		0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41,
		0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00,
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE,
		0x42, 0x60, 0x82,
	}
	_, _ = part.Write(pngBytes)
	_ = writer.Close()

	stampReq := httptest.NewRequest("POST", "/api/v1/settings/stamp", bodyBuf)
	stampReq.Header.Set("Authorization", "Bearer "+token)
	stampReq.Header.Set("Content-Type", writer.FormDataContentType())
	stampRec := httptest.NewRecorder()
	app.ServeHTTP(stampRec, stampReq)

	if stampRec.Code != http.StatusCreated {
		t.Fatalf("Expected 201 on POST /settings/stamp, got %d: %s", stampRec.Code, stampRec.Body.String())
	}

	// 6. Повторный GET /api/v1/settings для проверки персистентности и маскирования
	getReq2 := httptest.NewRequest("GET", "/api/v1/settings", nil)
	getReq2.Header.Set("Authorization", "Bearer "+token)
	getRec2 := httptest.NewRecorder()
	app.ServeHTTP(getRec2, getReq2)

	if getRec2.Code != http.StatusOK {
		t.Fatalf("Expected 200 on second GET /settings, got %d", getRec2.Code)
	}

	var finalSettings map[string]interface{}
	_ = json.Unmarshal(getRec2.Body.Bytes(), &finalSettings)

	finalComp := finalSettings["company"].(map[string]interface{})
	if finalComp["name"] != "ООО «Боевой Экспресс»" || finalComp["bank_name"] != "АО «Альфа-Банк»" {
		t.Errorf("Company update failed: %v", finalComp)
	}

	finalAti := finalSettings["ati"].(map[string]interface{})
	if finalAti["has_token"] != true || finalAti["ati_id"] != "1234567" {
		t.Errorf("ATI settings update failed: %v", finalAti)
	}

	facs := finalSettings["facsimiles"].(map[string]interface{})
	if facs["has_stamp"] != true {
		t.Errorf("Stamp status expected true, got %v", facs["has_stamp"])
	}
}
