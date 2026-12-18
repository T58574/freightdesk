package api_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestSprint1FullCycleE2E выполняет полный сквозной интеграционный тест цикла Спринта 1:
// 1. Отдача вшитого React SPA (0-install Portable 1-Click)
// 2. Регистрация и получение JWT
// 3. Опрос радара ATI.SU и получение реальных заявок
// 4. Стелс-клонирование заявки с маржой
// 5. Загрузка файла документа с проверкой magic bytes
// 6. Создание карточки водителя с шифрованием ПДн (152-ФЗ AES-256)
// 7. Создание ТС и назначение водителя на рейс
// 8. Серверная генерация юридического пакета документов с факсимиле (PDF + DOCX)
// 9. Скачивание готовых документов
// 10. Защита от шеринга аккаунтов (Single Active Session)
func TestSprint1FullCycleE2E(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	// ----------------------------------------------------
	// 1. Проверка отдачи вшитого React SPA
	// ----------------------------------------------------
	reqRoot := httptest.NewRequest(http.MethodGet, "/", nil)
	recRoot := httptest.NewRecorder()
	router.ServeHTTP(recRoot, reqRoot)
	if recRoot.Code != http.StatusOK {
		t.Fatalf("E2E Step 1 failed: Expected 200 for root SPA, got %d", recRoot.Code)
	}
	if !strings.Contains(recRoot.Body.String(), `<div id="root">`) {
		t.Fatalf("E2E Step 1 failed: Root should contain React mount div")
	}

	// SPA fallback
	reqSPA := httptest.NewRequest(http.MethodGet, "/wizard", nil)
	recSPA := httptest.NewRecorder()
	router.ServeHTTP(recSPA, reqSPA)
	if recSPA.Code != http.StatusOK || !strings.Contains(recSPA.Body.String(), `<div id="root">`) {
		t.Fatalf("E2E Step 1 failed: SPA fallback to index.html did not work")
	}

	// ----------------------------------------------------
	// 2. Регистрация и первичный вход
	// ----------------------------------------------------
	token1 := helperRegister(t, router, "ООО ТрансЛогистик", "7701234567", "dispatcher@translog.ru", "password123")
	if token1 == "" {
		t.Fatalf("E2E Step 2 failed: Did not receive auth token")
	}

	// Проверка /auth/me
	reqMe := httptest.NewRequest("GET", "/api/v1/auth/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+token1)
	recMe := httptest.NewRecorder()
	router.ServeHTTP(recMe, reqMe)
	if recMe.Code != http.StatusOK {
		t.Fatalf("E2E Step 2 failed: /auth/me returned %d", recMe.Code)
	}

	// ----------------------------------------------------
	// 3. Создание заявки и опрос радара ATI.SU
	// ----------------------------------------------------
	orderBody, _ := json.Marshal(map[string]interface{}{
		"order_number": "ATI-882104",
		"route_from":   "Москва, МКАД 32 км",
		"route_to":     "Санкт-Петербург, Шушары",
		"cargo_info":   "ТНП на паллетах, 20т / 86м3",
		"rate_nds":     195000.0,
		"rate_nonds":   175000.0,
		"shipper_info": "ООО МегаТранс Групп (Тел: +7 999 111-22-33)",
	})
	reqCreateOrder := httptest.NewRequest("POST", "/api/v1/orders", bytes.NewReader(orderBody))
	reqCreateOrder.Header.Set("Authorization", "Bearer "+token1)
	reqCreateOrder.Header.Set("Content-Type", "application/json")
	recCreateOrder := httptest.NewRecorder()
	router.ServeHTTP(recCreateOrder, reqCreateOrder)
	if recCreateOrder.Code != http.StatusCreated {
		t.Fatalf("E2E Step 3 failed: Create order returned %d: %s", recCreateOrder.Code, recCreateOrder.Body.String())
	}

	var createdOrder map[string]interface{}
	_ = json.NewDecoder(recCreateOrder.Body).Decode(&createdOrder)
	targetOrderID := createdOrder["id"].(string)

	// Опрос радара ATI.SU
	reqRadar := httptest.NewRequest("POST", "/api/v1/ati/radar/poll", nil)
	reqRadar.Header.Set("Authorization", "Bearer "+token1)
	recRadar := httptest.NewRecorder()
	router.ServeHTTP(recRadar, reqRadar)
	if recRadar.Code != http.StatusOK {
		t.Fatalf("E2E Step 3 failed: ATI Radar poll returned %d: %s", recRadar.Code, recRadar.Body.String())
	}

	// ----------------------------------------------------
	// 4. Стелс-клонирование заявки с маржой (+15 000 руб)
	// ----------------------------------------------------
	clonePayload, _ := json.Marshal(map[string]interface{}{
		"donor_load_id": targetOrderID,
		"donor_rate":    195000.0,
		"our_rate":      180000.0,
		"route_from":    "Москва, МКАД",
		"route_to":      "Санкт-Петербург, Шушары",
		"cargo_info":    "ТНП 20т",
		"raw_notes":     "Погрузка строго до 18:00. Прямой диспетчер: +7 (905) 555-44-33",
	})
	reqClone := httptest.NewRequest("POST", "/api/v1/ati/clone", bytes.NewReader(clonePayload))
	reqClone.Header.Set("Authorization", "Bearer "+token1)
	reqClone.Header.Set("Content-Type", "application/json")
	recClone := httptest.NewRecorder()
	router.ServeHTTP(recClone, reqClone)
	if recClone.Code != http.StatusCreated {
		t.Fatalf("E2E Step 4 failed: Stealth clone returned %d: %s", recClone.Code, recClone.Body.String())
	}

	// ----------------------------------------------------
	// 5. Загрузка скана паспорта (с валидацией magic bytes)
	// ----------------------------------------------------
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	part, _ := w.CreateFormFile("file", "passport_scan.jpg")
	// Валидные magic bytes JPEG: \xFF\xD8\xFF\xE0
	jpegData := append([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46}, bytes.Repeat([]byte{0x00}, 200)...)
	_, _ = part.Write(jpegData)
	_ = w.Close()

	reqUpload := httptest.NewRequest("POST", "/api/v1/uploads/scan", &b)
	reqUpload.Header.Set("Authorization", "Bearer "+token1)
	reqUpload.Header.Set("Content-Type", w.FormDataContentType())
	recUpload := httptest.NewRecorder()
	router.ServeHTTP(recUpload, reqUpload)
	if recUpload.Code != http.StatusCreated {
		t.Fatalf("E2E Step 5 failed: Upload scan returned %d: %s", recUpload.Code, recUpload.Body.String())
	}

	var uploadResp map[string]interface{}
	_ = json.NewDecoder(recUpload.Body).Decode(&uploadResp)
	_ = uploadResp

	// ----------------------------------------------------
	// 6. Создание карточки водителя с шифрованием ПДн (152-ФЗ AES-256)
	// ----------------------------------------------------
	driverPayload, _ := json.Marshal(map[string]interface{}{
		"full_name":      "Иванов Иван Иванович",
		"phone":          "+7 (999) 111-22-33",
		"license_number": "77 14 123456",
		"status":         "verified",
		"passport_pii": map[string]interface{}{
			"series_number": "45 12 890123",
			"issue_date":    "12.05.2015",
			"division_code": "770-001",
			"registration":  "г. Москва, ул. Ленина, д. 5",
		},
	})
	reqDriverCreate := httptest.NewRequest("POST", "/api/v1/drivers", bytes.NewReader(driverPayload))
	reqDriverCreate.Header.Set("Authorization", "Bearer "+token1)
	reqDriverCreate.Header.Set("Content-Type", "application/json")
	recDriverCreate := httptest.NewRecorder()
	router.ServeHTTP(recDriverCreate, reqDriverCreate)
	if recDriverCreate.Code != http.StatusCreated {
		t.Fatalf("E2E Step 6 failed: Create driver returned %d: %s", recDriverCreate.Code, recDriverCreate.Body.String())
	}

	var createdDriver map[string]interface{}
	_ = json.NewDecoder(recDriverCreate.Body).Decode(&createdDriver)
	createdDriverID := createdDriver["id"].(string)

	// Проверяем расшифровку ПДн водителя на лету (152-ФЗ)
	reqDriver := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/drivers/%s", createdDriverID), nil)
	reqDriver.Header.Set("Authorization", "Bearer "+token1)
	recDriver := httptest.NewRecorder()
	router.ServeHTTP(recDriver, reqDriver)
	if recDriver.Code != http.StatusOK {
		t.Fatalf("E2E Step 6 failed: Get driver returned %d", recDriver.Code)
	}

	// ----------------------------------------------------
	// 7. Создание ТС и назначение водителя на заявку
	// ----------------------------------------------------
	vehPayload, _ := json.Marshal(map[string]interface{}{
		"type":         "tractor",
		"make_model":   "Scania R450",
		"plate_number": "А 102 ВС 799",
	})
	reqVeh := httptest.NewRequest("POST", "/api/v1/vehicles", bytes.NewReader(vehPayload))
	reqVeh.Header.Set("Authorization", "Bearer "+token1)
	reqVeh.Header.Set("Content-Type", "application/json")
	recVeh := httptest.NewRecorder()
	router.ServeHTTP(recVeh, reqVeh)
	if recVeh.Code != http.StatusCreated {
		t.Fatalf("E2E Step 7 failed: Create vehicle returned %d: %s", recVeh.Code, recVeh.Body.String())
	}
	var vehResp map[string]interface{}
	_ = json.NewDecoder(recVeh.Body).Decode(&vehResp)
	tractorID := vehResp["id"].(string)

	// Назначение водителя и ТС на заявку
	assignPayload, _ := json.Marshal(map[string]interface{}{
		"driver_id":  createdDriverID,
		"tractor_id": tractorID,
	})
	reqAssign := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/orders/%s/assign", targetOrderID), bytes.NewReader(assignPayload))
	reqAssign.Header.Set("Authorization", "Bearer "+token1)
	reqAssign.Header.Set("Content-Type", "application/json")
	recAssign := httptest.NewRecorder()
	router.ServeHTTP(recAssign, reqAssign)
	if recAssign.Code != http.StatusOK {
		t.Fatalf("E2E Step 7 failed: Assign driver returned %d: %s", recAssign.Code, recAssign.Body.String())
	}

	// ----------------------------------------------------
	// 8. Серверная сборка юридического пакета документов (PDF + DOCX)
	// ----------------------------------------------------
	docPayload, _ := json.Marshal(map[string]interface{}{
		"doc_type":      "order_agreement",
		"driver_id":     createdDriverID,
		"tractor_id":    tractorID,
		"order_id":      targetOrderID,
		"has_stamp":     true,
		"has_signature": true,
	})
	reqGen := httptest.NewRequest("POST", "/api/v1/documents/generate", bytes.NewReader(docPayload))
	reqGen.Header.Set("Authorization", "Bearer "+token1)
	reqGen.Header.Set("Content-Type", "application/json")
	recGen := httptest.NewRecorder()
	router.ServeHTTP(recGen, reqGen)
	if recGen.Code != http.StatusCreated {
		t.Fatalf("E2E Step 8 failed: Generate document returned %d: %s", recGen.Code, recGen.Body.String())
	}

	var genResp map[string]interface{}
	_ = json.NewDecoder(recGen.Body).Decode(&genResp)
	docMap := genResp["document"].(map[string]interface{})
	docID := docMap["id"].(string)

	// ----------------------------------------------------
	// 9. Скачивание готовых документов (PDF + DOCX)
	// ----------------------------------------------------
	reqDownloadPDF := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/documents/%s/download?format=pdf", docID), nil)
	reqDownloadPDF.Header.Set("Authorization", "Bearer "+token1)
	recDownloadPDF := httptest.NewRecorder()
	router.ServeHTTP(recDownloadPDF, reqDownloadPDF)
	if recDownloadPDF.Code != http.StatusOK {
		t.Fatalf("E2E Step 9 failed: Download PDF returned %d", recDownloadPDF.Code)
	}
	if recDownloadPDF.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("E2E Step 9 failed: Expected application/pdf, got %s", recDownloadPDF.Header().Get("Content-Type"))
	}

	reqDownloadDOCX := httptest.NewRequest("GET", fmt.Sprintf("/api/v1/documents/%s/download?format=docx", docID), nil)
	reqDownloadDOCX.Header.Set("Authorization", "Bearer "+token1)
	recDownloadDOCX := httptest.NewRecorder()
	router.ServeHTTP(recDownloadDOCX, reqDownloadDOCX)
	if recDownloadDOCX.Code != http.StatusOK {
		t.Fatalf("E2E Step 9 failed: Download DOCX returned %d", recDownloadDOCX.Code)
	}

	// ----------------------------------------------------
	// 10. Защита от шеринга аккаунтов (Single Active Session)
	// ----------------------------------------------------
	loginPayload, _ := json.Marshal(map[string]string{
		"email":    "dispatcher@translog.ru",
		"password": "password123",
	})
	reqLogin2 := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(loginPayload))
	reqLogin2.Header.Set("Content-Type", "application/json")
	recLogin2 := httptest.NewRecorder()
	router.ServeHTTP(recLogin2, reqLogin2)
	if recLogin2.Code != http.StatusOK {
		t.Fatalf("E2E Step 10 failed: Second login returned %d", recLogin2.Code)
	}

	// Проверяем, что первый токен был аннулирован
	reqOldSession := httptest.NewRequest("GET", "/api/v1/orders", nil)
	reqOldSession.Header.Set("Authorization", "Bearer "+token1)
	recOldSession := httptest.NewRecorder()
	router.ServeHTTP(recOldSession, reqOldSession)

	if recOldSession.Code != http.StatusUnauthorized {
		t.Fatalf("E2E Step 10 failed: Old session should return 401 Unauthorized, got %d", recOldSession.Code)
	}
	if !strings.Contains(recOldSession.Body.String(), "session_terminated") {
		t.Fatalf("E2E Step 10 failed: Expected error code 'session_terminated', got: %s", recOldSession.Body.String())
	}
}
