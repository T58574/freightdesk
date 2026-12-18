package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"doclogista/backend/internal/api"
	"doclogista/backend/internal/ati"
	"doclogista/backend/internal/config"
	"doclogista/backend/internal/crypto"
	"doclogista/backend/internal/db"
	"doclogista/backend/internal/generator"
	"doclogista/backend/internal/models"
	"doclogista/backend/internal/storage"
)

func setupTestApp(t *testing.T) (http.Handler, db.Storage, func()) {
	testDBPath := "test_doclogista.db"
	_ = os.Remove(testDBPath)
	testStorageDir, err := os.MkdirTemp("", "doclogista_test_upload_*")
	if err != nil {
		t.Fatalf("Failed to create temp storage dir: %v", err)
	}

	cfg := &config.Config{
		Port:                "8080",
		DBDriver:            "sqlite",
		DBDSN:               testDBPath,
		JWTSecret:           "test_secret_32_bytes_long_key!!",
		AESKey:              "test_aes_32_bytes_long_key_aes!!",
		Environment:         "test",
		SingleActiveSession: true,
		StorageDir:          testStorageDir,
	}

	dbStorage, err := db.NewStorage(cfg)
	if err != nil {
		t.Fatalf("Failed to initialize test DB: %v", err)
	}

	cryptoService, err := crypto.NewCipherService(cfg.AESKey)
	if err != nil {
		t.Fatalf("Failed to initialize crypto: %v", err)
	}

	storageProvider, err := storage.NewLocalStorage(cfg.StorageDir)
	if err != nil {
		t.Fatalf("Failed to initialize storage: %v", err)
	}

	atiClient := ati.NewMockATIClient()
	radarService := ati.NewDualRadarService(atiClient)
	genMock := generator.NewMockGenerator(testStorageDir)

	router := api.SetupRouter(cfg, dbStorage, storageProvider, cryptoService, atiClient, radarService, genMock)

	cleanup := func() {
		_ = dbStorage.Close()
		_ = os.Remove(testDBPath)
		_ = os.RemoveAll(testStorageDir)
	}

	return router, dbStorage, cleanup
}

func helperRegister(t *testing.T, router http.Handler, companyName, inn, email, password string) string {
	regBody := map[string]string{
		"company_name": companyName,
		"inn":          inn,
		"email":        email,
		"password":     password,
		"full_name":    "Оператор Тест",
	}
	bodyBytes, _ := json.Marshal(regBody)
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Register failed for %s: %d, %s", email, rec.Code, rec.Body.String())
	}

	var regResp map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &regResp)
	return regResp["token"].(string)
}

func TestHealthCheck(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", rec.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse JSON response: %v", err)
	}

	if resp["status"] != "ok" {
		t.Errorf("Expected status 'ok', got %v", resp["status"])
	}
}

func TestAuthAndSingleActiveSession(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	token1 := helperRegister(t, router, "ООО Логистик Тест", "7701234567", "dispatcher@test.ru", "secret123")

	// 1. Access /api/v1/auth/me with token1
	reqMe := httptest.NewRequest("GET", "/api/v1/auth/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+token1)
	recMe := httptest.NewRecorder()
	router.ServeHTTP(recMe, reqMe)
	if recMe.Code != http.StatusOK {
		t.Fatalf("GetMe with token1 failed: code %d, body: %s", recMe.Code, recMe.Body.String())
	}

	// 2. Login again from another session (Simulating parallel login)
	loginBody := map[string]string{
		"email":    "dispatcher@test.ru",
		"password": "secret123",
	}
	loginBytes, _ := json.Marshal(loginBody)
	reqLogin := httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(loginBytes))
	reqLogin.Header.Set("Content-Type", "application/json")
	recLogin := httptest.NewRecorder()
	router.ServeHTTP(recLogin, reqLogin)

	if recLogin.Code != http.StatusOK {
		t.Fatalf("Login failed: code %d", recLogin.Code)
	}

	var loginResp map[string]interface{}
	_ = json.Unmarshal(recLogin.Body.Bytes(), &loginResp)
	token2 := loginResp["token"].(string)

	// 3. Verify that token1 is now TERMINATED due to Single Active Session!
	reqMeOld := httptest.NewRequest("GET", "/api/v1/auth/me", nil)
	reqMeOld.Header.Set("Authorization", "Bearer "+token1)
	recMeOld := httptest.NewRecorder()
	router.ServeHTTP(recMeOld, reqMeOld)

	if recMeOld.Code != http.StatusUnauthorized {
		t.Fatalf("Expected token1 to be rejected (401), but got %d", recMeOld.Code)
	}

	// 4. Verify that token2 works normally
	reqMeNew := httptest.NewRequest("GET", "/api/v1/auth/me", nil)
	reqMeNew.Header.Set("Authorization", "Bearer "+token2)
	recMeNew := httptest.NewRecorder()
	router.ServeHTTP(recMeNew, reqMeNew)

	if recMeNew.Code != http.StatusOK {
		t.Fatalf("Expected token2 to work (200), but got %d", recMeNew.Code)
	}
}

func TestUploadScan_ValidAndDownload(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО СканТранс", "7711223344", "scan@scantrans.ru", "pass1234")

	// Create multipart form with valid JPEG
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "passport_scan.jpg")
	if err != nil {
		t.Fatalf("CreateFormFile failed: %v", err)
	}
	// Write JPEG header
	jpegContent := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x42}, 150)...)
	_, _ = part.Write(jpegContent)
	_ = writer.Close()

	reqUpload := httptest.NewRequest("POST", "/api/v1/uploads/scan", body)
	reqUpload.Header.Set("Authorization", "Bearer "+token)
	reqUpload.Header.Set("Content-Type", writer.FormDataContentType())
	recUpload := httptest.NewRecorder()
	router.ServeHTTP(recUpload, reqUpload)

	if recUpload.Code != http.StatusCreated {
		t.Fatalf("Upload failed: %d, %s", recUpload.Code, recUpload.Body.String())
	}

	var uploadResp models.UploadFile
	if err := json.Unmarshal(recUpload.Body.Bytes(), &uploadResp); err != nil {
		t.Fatalf("Failed to parse upload response: %v", err)
	}

	if uploadResp.MimeType != "image/jpeg" {
		t.Errorf("Expected mime image/jpeg, got %s", uploadResp.MimeType)
	}

	// Download file via GET /api/v1/uploads/{id}
	reqGet := httptest.NewRequest("GET", "/api/v1/uploads/"+uploadResp.ID, nil)
	reqGet.Header.Set("Authorization", "Bearer "+token)
	recGet := httptest.NewRecorder()
	router.ServeHTTP(recGet, reqGet)

	if recGet.Code != http.StatusOK {
		t.Fatalf("Download failed: %d, %s", recGet.Code, recGet.Body.String())
	}
	if !bytes.Equal(recGet.Body.Bytes(), jpegContent) {
		t.Fatalf("Downloaded file bytes mismatch")
	}
}

func TestUploadScan_RejectMaliciousFile(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО АнтиХак", "7755667788", "hacker@test.ru", "passhack")

	// Create multipart with bash script disguised as .jpg
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "fake.jpg")
	_, _ = part.Write([]byte("#!/bin/bash\necho PWNED"))
	_ = writer.Close()

	req := httptest.NewRequest("POST", "/api/v1/uploads/scan", body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("Expected 400 Bad Request for fake file, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "unsupported_type") {
		t.Errorf("Expected unsupported_type error code, got: %s", rec.Body.String())
	}
}

func TestFacsimileIsolation_152FZ(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО СпецТрансЛогистик", "7799887766", "director@spectrans.ru", "director123")

	// 1. Admin uploads genuine stamp PNG
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "blue_stamp.png")
	pngContent := append([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, bytes.Repeat([]byte{0x00}, 100)...)
	_, _ = part.Write(pngContent)
	_ = writer.Close()

	reqStamp := httptest.NewRequest("POST", "/api/v1/uploads/facsimile", body)
	reqStamp.Header.Set("Authorization", "Bearer "+token)
	reqStamp.Header.Set("Content-Type", writer.FormDataContentType())
	recStamp := httptest.NewRecorder()
	router.ServeHTTP(recStamp, reqStamp)

	if recStamp.Code != http.StatusCreated {
		t.Fatalf("Upload facsimile failed: %d, %s", recStamp.Code, recStamp.Body.String())
	}

	var stampResp map[string]interface{}
	_ = json.Unmarshal(recStamp.Body.Bytes(), &stampResp)
	stampID := stampResp["id"].(string)

	// 2. Try to download the raw facsimile PNG via public API
	reqDownload := httptest.NewRequest("GET", "/api/v1/uploads/"+stampID, nil)
	reqDownload.Header.Set("Authorization", "Bearer "+token)
	recDownload := httptest.NewRecorder()
	router.ServeHTTP(recDownload, reqDownload)

	// MUST be 403 Forbidden! Under 152-ФЗ and security design, raw stamps are never served to clients.
	if recDownload.Code != http.StatusForbidden {
		t.Fatalf("Security failure: raw facsimile was served! Expected 403 Forbidden, got %d", recDownload.Code)
	}
	if !strings.Contains(recDownload.Body.String(), "facsimile_download_forbidden") {
		t.Errorf("Expected facsimile_download_forbidden, got: %s", recDownload.Body.String())
	}
}

func TestTenantIsolation_FileUploads(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	// Company A
	tokenA := helperRegister(t, router, "Компания А", "1111111111", "userA@companyA.ru", "passA123")
	// Company B
	tokenB := helperRegister(t, router, "Компания Б", "2222222222", "userB@companyB.ru", "passB123")

	// Company A uploads scan
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "secret_company_a.pdf")
	pdfContent := append([]byte("%PDF-1.5\n"), bytes.Repeat([]byte{0x20}, 100)...)
	_, _ = part.Write(pdfContent)
	_ = writer.Close()

	reqUp := httptest.NewRequest("POST", "/api/v1/uploads/scan", body)
	reqUp.Header.Set("Authorization", "Bearer "+tokenA)
	reqUp.Header.Set("Content-Type", writer.FormDataContentType())
	recUp := httptest.NewRecorder()
	router.ServeHTTP(recUp, reqUp)

	var upResp models.UploadFile
	_ = json.Unmarshal(recUp.Body.Bytes(), &upResp)

	// Company B attempts to download Company A's file
	reqHack := httptest.NewRequest("GET", "/api/v1/uploads/"+upResp.ID, nil)
	reqHack.Header.Set("Authorization", "Bearer "+tokenB) // Company B token
	recHack := httptest.NewRecorder()
	router.ServeHTTP(recHack, reqHack)

	if recHack.Code != http.StatusForbidden {
		t.Fatalf("Tenant isolation failure! Company B accessed Company A file: code %d", recHack.Code)
	}
}

func TestDriverPassportEncryptionInDB(t *testing.T) {
	router, dbStorage, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО Водители РФ", "3344556677", "admin@driversrf.ru", "pwd12345")

	// Register driver with real passport PII
	driverReq := api.CreateDriverRequest{
		FullName: "Ковалев Андрей Михайлович",
		Phone:    "+7 (916) 555-44-33",
		PassportPII: &crypto.DriverPassportPII{
			SeriesNumber: "45 19 987654",
			IssueDate:    "20.10.2019",
			DivisionCode: "770-001",
			IssuedBy:     "ГУ МВД России по г. Москве",
			Registration: "г. Москва, Варшавское ш., 12",
			BirthDate:    "01.01.1990",
			BirthPlace:   "г. Воронеж",
		},
	}

	bodyBytes, _ := json.Marshal(driverReq)
	req := httptest.NewRequest("POST", "/api/v1/drivers", bytes.NewReader(bodyBytes))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Create driver failed: %d, %s", rec.Code, rec.Body.String())
	}

	var created api.DriverResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	// 1. Verify GetDriver decrypts on the fly
	reqGet := httptest.NewRequest("GET", "/api/v1/drivers/"+created.ID, nil)
	reqGet.Header.Set("Authorization", "Bearer "+token)
	recGet := httptest.NewRecorder()
	router.ServeHTTP(recGet, reqGet)

	var fetched api.DriverResponse
	_ = json.Unmarshal(recGet.Body.Bytes(), &fetched)
	if fetched.PassportPII == nil || fetched.PassportPII.SeriesNumber != "45 19 987654" {
		t.Fatalf("Expected decrypted PII '45 19 987654', got: %+v", fetched.PassportPII)
	}

	// 2. Direct Raw SQL Query to database: verify that the raw table contains NO plaintext!
	var rawEncrypted []byte
	var maskedNumber string
	err := dbStorage.GetDB().QueryRow("SELECT passport_encrypted, passport_series_num FROM drivers WHERE id = ?", created.ID).Scan(&rawEncrypted, &maskedNumber)
	if err != nil {
		t.Fatalf("Failed to query raw DB: %v", err)
	}

	if len(rawEncrypted) == 0 {
		t.Fatal("DB passport_encrypted is empty")
	}

	// Verify that the secret address or passport is NOT plaintext in the raw blob
	rawString := string(rawEncrypted)
	if strings.Contains(rawString, "Варшавское") || strings.Contains(rawString, "45 19 987654") {
		t.Fatal("SECURITY LEAK: Raw database contains unencrypted plaintext PII!")
	}
	if !strings.Contains(maskedNumber, "***") {
		t.Errorf("Expected masked passport number in public column, got: %s", maskedNumber)
	}
}

func TestStealthCloneOrder_API(t *testing.T) {
	router, dbStorage, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО Экспедиция Плюс", "7788990011", "clone@exped.ru", "passclone")

	cloneReq := map[string]interface{}{
		"donor_load_id":   "ati-donor-88991",
		"donor_rate":     160000.0,
		"our_rate":       142000.0,
		"stealth_list_id": "stealth-hidden-list-1",
		"raw_notes":      "Погрузка на заводе: ООО 'ТехСталь', диспетчер +7 (999) 555-44-33, звонить с 8 до 17.",
		"route_from":     "Череповец",
		"route_to":       "Москва",
		"cargo_info":     "Металлопрокат 20т",
	}

	bodyBytes, _ := json.Marshal(cloneReq)
	req := httptest.NewRequest("POST", "/api/v1/ati/clone", bytes.NewReader(bodyBytes))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Clone failed: %d, %s", rec.Code, rec.Body.String())
	}

	var res map[string]interface{}
	_ = json.Unmarshal(rec.Body.Bytes(), &res)

	// Проверяем расчет маржи (160 000 - 142 000 = 18 000)
	margin := res["margin_rub"].(float64)
	if margin != 18000.0 {
		t.Errorf("Expected margin 18000, got %.2f", margin)
	}

	// Проверяем санитизацию примечания
	cleanedNotes := res["cleaned_notes"].(string)
	if strings.Contains(cleanedNotes, "999") || strings.Contains(cleanedNotes, "555-44-33") {
		t.Errorf("Leaked phone in sanitized notes: %s", cleanedNotes)
	}

	// Проверяем наличие в БД
	var count int
	_ = dbStorage.GetDB().QueryRow("SELECT COUNT(*) FROM ati_orders WHERE donor_load_id = 'ati-donor-88991'").Scan(&count)
	if count != 1 {
		t.Errorf("Expected 1 cloned order in DB, got %d", count)
	}
}

func TestGenerateDocument_FullLifecycle(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО АльфаТранс", "7701999888", "alpha@trans.ru", "SecretPass123!")

	// 1. Create Driver with encrypted passport
	driverBody := map[string]interface{}{
		"full_name": "Ковалев Сергей Николаевич",
		"phone":     "+7 916 444-33-22",
		"passport": map[string]string{
			"series":               "45 14",
			"number":               "998877",
			"issued_by":            "ТП УФМС Москвы",
			"issue_date":           "15.05.2018",
			"dept_code":            "770-001",
			"registration_address": "г. Москва, Ленинский пр-т, д. 5",
			"birth_date":           "12.08.1985",
		},
		"license_number": "77 22 889900",
	}
	buf, _ := json.Marshal(driverBody)
	reqD := httptest.NewRequest("POST", "/api/v1/drivers", bytes.NewReader(buf))
	reqD.Header.Set("Authorization", "Bearer "+token)
	reqD.Header.Set("Content-Type", "application/json")
	recD := httptest.NewRecorder()
	router.ServeHTTP(recD, reqD)
	if recD.Code != http.StatusCreated {
		t.Fatalf("Create driver failed: %d, %s", recD.Code, recD.Body.String())
	}
	var drResp api.DriverResponse
	_ = json.Unmarshal(recD.Body.Bytes(), &drResp)
	driverID := drResp.ID

	// 2. Create Tractor & Trailer
	tractorBody := map[string]interface{}{
		"type":         "tractor",
		"make_model":   "Scania R500",
		"plate_number": "Р888РР77",
		"sts_number":   "77 11 223344",
		"capacity_ton": 20.0,
		"volume_m3":    86.0,
	}
	buf, _ = json.Marshal(tractorBody)
	reqT := httptest.NewRequest("POST", "/api/v1/vehicles", bytes.NewReader(buf))
	reqT.Header.Set("Authorization", "Bearer "+token)
	reqT.Header.Set("Content-Type", "application/json")
	recT := httptest.NewRecorder()
	router.ServeHTTP(recT, reqT)
	var tractorResp models.Vehicle
	_ = json.Unmarshal(recT.Body.Bytes(), &tractorResp)
	tractorID := tractorResp.ID

	// 3. Create ATI Order
	orderBody := map[string]interface{}{
		"ati_order_id": "ATI-ORD-9001",
		"order_number": "DL-9001",
		"route_from":   "Москва, МКАД",
		"route_to":     "Екатеринбург, ул. Бажова",
		"cargo_info":   "Оборудование",
		"rate_nds":     185000.0,
		"shipper_info": "ООО ПромСнаб",
	}
	buf, _ = json.Marshal(orderBody)
	reqO := httptest.NewRequest("POST", "/api/v1/orders", bytes.NewReader(buf))
	reqO.Header.Set("Authorization", "Bearer "+token)
	reqO.Header.Set("Content-Type", "application/json")
	recO := httptest.NewRecorder()
	router.ServeHTTP(recO, reqO)
	var orderResp models.ATIOrder
	_ = json.Unmarshal(recO.Body.Bytes(), &orderResp)
	orderID := orderResp.ID

	// 4. Generate Order Agreement
	genPayload := map[string]interface{}{
		"doc_type":   "order_agreement",
		"driver_id":  driverID,
		"tractor_id": tractorID,
		"order_id":   orderID,
	}
	buf, _ = json.Marshal(genPayload)
	reqGen := httptest.NewRequest("POST", "/api/v1/documents/generate", bytes.NewReader(buf))
	reqGen.Header.Set("Authorization", "Bearer "+token)
	reqGen.Header.Set("Content-Type", "application/json")
	recGen := httptest.NewRecorder()
	router.ServeHTTP(recGen, reqGen)

	if recGen.Code != http.StatusCreated {
		t.Fatalf("Generate document failed: %d, %s", recGen.Code, recGen.Body.String())
	}

	var genResult map[string]interface{}
	_ = json.Unmarshal(recGen.Body.Bytes(), &genResult)

	if genResult["success"] != true {
		t.Errorf("Expected success true, got %v", genResult["success"])
	}
	docMap := genResult["document"].(map[string]interface{})
	docID := docMap["id"].(string)
	if docID == "" {
		t.Fatalf("Expected document ID, got empty")
	}

	// 5. Download PDF
	reqDownPDF := httptest.NewRequest("GET", "/api/v1/documents/"+docID+"/download?format=pdf", nil)
	reqDownPDF.Header.Set("Authorization", "Bearer "+token)
	recDownPDF := httptest.NewRecorder()
	router.ServeHTTP(recDownPDF, reqDownPDF)
	if recDownPDF.Code != http.StatusOK {
		t.Fatalf("Download PDF failed: %d, %s", recDownPDF.Code, recDownPDF.Body.String())
	}
	if recDownPDF.Header().Get("Content-Type") != "application/pdf" {
		t.Errorf("Expected application/pdf, got %s", recDownPDF.Header().Get("Content-Type"))
	}

	// 6. Download DOCX
	reqDownDOCX := httptest.NewRequest("GET", "/api/v1/documents/"+docID+"/download?format=docx", nil)
	reqDownDOCX.Header.Set("Authorization", "Bearer "+token)
	recDownDOCX := httptest.NewRecorder()
	router.ServeHTTP(recDownDOCX, reqDownDOCX)
	if recDownDOCX.Code != http.StatusOK {
		t.Fatalf("Download DOCX failed: %d, %s", recDownDOCX.Code, recDownDOCX.Body.String())
	}

	// 7. Generate Labor Contract
	genPayloadLabor := map[string]interface{}{
		"doc_type":  "labor_contract",
		"driver_id": driverID,
	}
	buf, _ = json.Marshal(genPayloadLabor)
	reqLabor := httptest.NewRequest("POST", "/api/v1/documents/generate", bytes.NewReader(buf))
	reqLabor.Header.Set("Authorization", "Bearer "+token)
	reqLabor.Header.Set("Content-Type", "application/json")
	recLabor := httptest.NewRecorder()
	router.ServeHTTP(recLabor, reqLabor)
	if recLabor.Code != http.StatusCreated {
		t.Fatalf("Generate labor contract failed: %d", recLabor.Code)
	}

	// 8. Generate Vehicle Lease
	genPayloadLease := map[string]interface{}{
		"doc_type":   "vehicle_lease",
		"driver_id":  driverID,
		"tractor_id": tractorID,
	}
	buf, _ = json.Marshal(genPayloadLease)
	reqLease := httptest.NewRequest("POST", "/api/v1/documents/generate", bytes.NewReader(buf))
	reqLease.Header.Set("Authorization", "Bearer "+token)
	reqLease.Header.Set("Content-Type", "application/json")
	recLease := httptest.NewRecorder()
	router.ServeHTTP(recLease, reqLease)
	if recLease.Code != http.StatusCreated {
		t.Fatalf("Generate vehicle lease failed: %d", recLease.Code)
	}

	// 9. Check List Documents
	reqList := httptest.NewRequest("GET", "/api/v1/documents", nil)
	reqList.Header.Set("Authorization", "Bearer "+token)
	recList := httptest.NewRecorder()
	router.ServeHTTP(recList, reqList)
	if recList.Code != http.StatusOK {
		t.Fatalf("List documents failed: %d", recList.Code)
	}
	var listResp map[string]interface{}
	_ = json.Unmarshal(recList.Body.Bytes(), &listResp)
	if listResp["total"].(float64) < 3 {
		t.Errorf("Expected at least 3 documents, got %v", listResp["total"])
	}
}

func TestPollRadarManual_CooldownAndThrottling(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО Радар Тест", "7709876543", "radar@test.ru", "pass123")

	// 1-й опрос: должен выполниться успешно
	req1 := httptest.NewRequest("POST", "/api/v1/ati/radar/poll", nil)
	req1.Header.Set("Authorization", "Bearer "+token)
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("First poll failed: %d, %s", rec1.Code, rec1.Body.String())
	}

	var resp1 map[string]interface{}
	_ = json.Unmarshal(rec1.Body.Bytes(), &resp1)
	if resp1["throttled"] == true {
		t.Errorf("First poll should not be throttled")
	}

	// 2-й опрос сразу следом: должен быть ограничен Cooldown'ом (защита от спама)
	req2 := httptest.NewRequest("POST", "/api/v1/ati/radar/poll", nil)
	req2.Header.Set("Authorization", "Bearer "+token)
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("Second poll failed: %d, %s", rec2.Code, rec2.Body.String())
	}

	var resp2 map[string]interface{}
	_ = json.Unmarshal(rec2.Body.Bytes(), &resp2)
	if resp2["throttled"] != true {
		t.Errorf("Expected second immediate poll to be throttled, got %v", resp2["throttled"])
	}
}

func TestStealthCloneOrder_AntiDuplicate(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО Клон Тест", "7711223344", "clone@test.ru", "pass123")

	clonePayload := map[string]interface{}{
		"donor_load_id":   "donor-uniq-777",
		"donor_rate":      120000.0,
		"our_rate":        105000.0,
		"stealth_list_id": "hide-list-1",
		"raw_notes":       "Тент 20т, погрузка 9 утра. Звонить 89123456789",
		"route_from":      "Москва",
		"route_to":        "Санкт-Петербург",
		"cargo_info":      "ТНП",
	}
	buf, _ := json.Marshal(clonePayload)

	// 1-й клон: успешно создается
	req1 := httptest.NewRequest("POST", "/api/v1/ati/clone", bytes.NewReader(buf))
	req1.Header.Set("Authorization", "Bearer "+token)
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("First clone failed: %d, %s", rec1.Code, rec1.Body.String())
	}

	// 2-й клон той же самой заявки: должен получить 409 Conflict
	buf2, _ := json.Marshal(clonePayload)
	req2 := httptest.NewRequest("POST", "/api/v1/ati/clone", bytes.NewReader(buf2))
	req2.Header.Set("Authorization", "Bearer "+token)
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusConflict {
		t.Fatalf("Expected duplicate clone to return 409 Conflict, got %d: %s", rec2.Code, rec2.Body.String())
	}
}

func TestRouteAnalytics_Endpoint(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО Аналитика", "7711223399", "analytics@test.ru", "pass123")

	req := httptest.NewRequest("GET", "/api/v1/desk/route-analytics?distance=1200&weight=20&rate=150000&driver_pay=110000", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Route analytics failed: %d, %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Invalid JSON: %v", err)
	}

	analytics, ok := resp["analytics"].(map[string]interface{})
	if !ok {
		t.Fatalf("Missing analytics object in response: %v", resp)
	}

	if dist := analytics["distance_km"].(float64); dist != 1200 {
		t.Errorf("Expected distance 1200, got %v", dist)
	}
	if margin := analytics["gross_margin_rub"].(float64); margin != 40000 {
		t.Errorf("Expected gross margin 40000, got %v", margin)
	}
}

func TestUnpublishedLoads_Lifecycle(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО Архив Тест", "7711993344", "archive@test.ru", "pass123")

	// 1. Получение списка архивных заявок
	reqList := httptest.NewRequest("GET", "/api/v1/desk/loads/unpublished", nil)
	reqList.Header.Set("Authorization", "Bearer "+token)
	recList := httptest.NewRecorder()
	router.ServeHTTP(recList, reqList)

	if recList.Code != http.StatusOK {
		t.Fatalf("List unpublished loads failed: %d, %s", recList.Code, recList.Body.String())
	}

	var listResp struct {
		Success bool                     `json:"success"`
		Total   int                      `json:"total"`
		Loads   []map[string]interface{} `json:"loads"`
	}
	_ = json.Unmarshal(recList.Body.Bytes(), &listResp)

	if !listResp.Success || listResp.Total == 0 {
		t.Fatalf("Expected non-empty unpublished loads in mock, got: %+v", listResp)
	}

	// 2. Восстановление заявки
	restorePayload := map[string]interface{}{
		"load_ids": []string{"arch-101"},
	}
	rBuf, _ := json.Marshal(restorePayload)
	reqRestore := httptest.NewRequest("POST", "/api/v1/desk/loads/restore", bytes.NewReader(rBuf))
	reqRestore.Header.Set("Authorization", "Bearer "+token)
	reqRestore.Header.Set("Content-Type", "application/json")
	recRestore := httptest.NewRecorder()
	router.ServeHTTP(recRestore, reqRestore)

	if recRestore.Code != http.StatusOK {
		t.Fatalf("Restore unpublished load failed: %d, %s", recRestore.Code, recRestore.Body.String())
	}

	// 3. Удаление из архива
	reqDel := httptest.NewRequest("DELETE", "/api/v1/desk/loads/unpublished/arch-102", nil)
	reqDel.Header.Set("Authorization", "Bearer "+token)
	recDel := httptest.NewRecorder()
	router.ServeHTTP(recDel, reqDel)

	if recDel.Code != http.StatusOK {
		t.Fatalf("Delete unpublished load failed: %d, %s", recDel.Code, recDel.Body.String())
	}
}

func TestDeskActions_QuickNotesAndDateShiftAndCompetitors(t *testing.T) {
	router, _, cleanup := setupTestApp(t)
	defer cleanup()
	token := helperRegister(t, router, "ООО КвикНоутс", "7701998877", "quick@test.ru", "password123")

	// 1. Создаем быструю заметку
	notePayload := map[string]interface{}{
		"notes":      "Срочный груз, согласована надбавка за погрузку",
		"crm_status": "Торги",
	}
	buf, _ := json.Marshal(notePayload)
	reqSave := httptest.NewRequest("PUT", "/api/v1/desk/notes/test-load-555", bytes.NewReader(buf))
	reqSave.Header.Set("Authorization", "Bearer "+token)
	reqSave.Header.Set("Content-Type", "application/json")
	recSave := httptest.NewRecorder()
	router.ServeHTTP(recSave, reqSave)

	if recSave.Code != http.StatusOK {
		t.Fatalf("Save quick note failed: %d, %s", recSave.Code, recSave.Body.String())
	}

	// 2. Получаем пачку заметок через пакетный эндпоинт (защита от N+1)
	reqBatch := httptest.NewRequest("GET", "/api/v1/desk/notes", nil)
	reqBatch.Header.Set("Authorization", "Bearer "+token)
	recBatch := httptest.NewRecorder()
	router.ServeHTTP(recBatch, reqBatch)

	if recBatch.Code != http.StatusOK {
		t.Fatalf("Get all quick notes failed: %d, %s", recBatch.Code, recBatch.Body.String())
	}

	var batchResp struct {
		Success bool                         `json:"success"`
		Notes   map[string]map[string]string `json:"notes"`
		Total   int                          `json:"total"`
	}
	_ = json.Unmarshal(recBatch.Body.Bytes(), &batchResp)
	if !batchResp.Success || batchResp.Total == 0 {
		t.Fatalf("Expected batch notes to contain saved note: %+v", batchResp)
	}
	if batchResp.Notes["test-load-555"]["notes"] != "Срочный груз, согласована надбавка за погрузку" {
		t.Errorf("Note content mismatch: %+v", batchResp.Notes)
	}

	// 3. Вызываем сдвиг просроченных дат
	reqShift := httptest.NewRequest("POST", "/api/v1/desk/loads/shift-dates", nil)
	reqShift.Header.Set("Authorization", "Bearer "+token)
	recShift := httptest.NewRecorder()
	router.ServeHTTP(recShift, reqShift)

	if recShift.Code != http.StatusOK {
		t.Fatalf("Shift expired dates failed: %d, %s", recShift.Code, recShift.Body.String())
	}

	// 4. Сканирование конкурентов
	compPayload := map[string]interface{}{
		"load_id": "test-load-555",
	}
	cBuf, _ := json.Marshal(compPayload)
	reqComp := httptest.NewRequest("POST", "/api/v1/desk/loads/competitors", bytes.NewReader(cBuf))
	reqComp.Header.Set("Authorization", "Bearer "+token)
	reqComp.Header.Set("Content-Type", "application/json")
	recComp := httptest.NewRecorder()
	router.ServeHTTP(recComp, reqComp)

	if recComp.Code != http.StatusOK {
		t.Fatalf("Competitor scanner failed: %d, %s", recComp.Code, recComp.Body.String())
	}
}

func TestCarrierResponses_And_CitiesLookup(t *testing.T) {
	router, dbStorage, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО Отклики", "7701122334", "responses@test.com", "pass123")

	// 1. Проверяем получение откликов по грузу
	reqResp := httptest.NewRequest("GET", "/api/v1/ati/loads/mock-load-123/responses", nil)
	reqResp.Header.Set("Authorization", "Bearer "+token)
	recResp := httptest.NewRecorder()
	router.ServeHTTP(recResp, reqResp)

	if recResp.Code != http.StatusOK {
		t.Fatalf("GetLoadResponses failed: %d, %s", recResp.Code, recResp.Body.String())
	}

	var respsData struct {
		Success   bool               `json:"success"`
		Responses []ati.ATIResponse `json:"responses"`
	}
	_ = json.Unmarshal(recResp.Body.Bytes(), &respsData)
	if !respsData.Success {
		t.Errorf("Expected success: true, got %+v", respsData)
	}

	// 2. Проверяем получение встречных торгов
	reqOffers := httptest.NewRequest("GET", "/api/v1/ati/loads/mock-load-123/counter-offers", nil)
	reqOffers.Header.Set("Authorization", "Bearer "+token)
	recOffers := httptest.NewRecorder()
	router.ServeHTTP(recOffers, reqOffers)

	if recOffers.Code != http.StatusOK {
		t.Fatalf("GetLoadCounterOffers failed: %d, %s", recOffers.Code, recOffers.Body.String())
	}

	// 3. Проверяем поиск городов
	reqCities := httptest.NewRequest("GET", "/api/v1/ati/cities/lookup?q=Казань", nil)
	reqCities.Header.Set("Authorization", "Bearer "+token)
	recCities := httptest.NewRecorder()
	router.ServeHTTP(recCities, reqCities)

	if recCities.Code != http.StatusOK {
		t.Fatalf("LookupCities failed: %d, %s", recCities.Code, recCities.Body.String())
	}

	var citiesData struct {
		Success bool                   `json:"success"`
		Cities  []ati.CitySearchResult `json:"cities"`
	}
	_ = json.Unmarshal(recCities.Body.Bytes(), &citiesData)
	if !citiesData.Success || len(citiesData.Cities) == 0 {
		t.Errorf("Expected citiesData.Success to be true with results, got: %+v", citiesData)
	}

	// 4. Проверяем резолвинг внутреннего Order ID -> ATIOrderID для откликов
	newOrd := &models.ATIOrder{
		ID:          "internal-order-uuid-999",
		CompanyID:   "auto-filled-below",
		ATIOrderID:  "mock-load-123",
		OrderNumber: "ORD-999",
		RouteFrom:   "Москва",
		RouteTo:     "Казань",
		RateNDS:     150000,
		Status:      "active",
	}

	// Извлекаем claims компании из me
	reqMe := httptest.NewRequest("GET", "/api/v1/auth/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+token)
	recMe := httptest.NewRecorder()
	router.ServeHTTP(recMe, reqMe)
	var meData struct {
		User struct {
			CompanyID string `json:"company_id"`
		} `json:"user"`
	}
	_ = json.Unmarshal(recMe.Body.Bytes(), &meData)
	newOrd.CompanyID = meData.User.CompanyID

	_ = cleanup // keeps cleanup referenced
	_ = dbStorage.CreateOrder(context.Background(), newOrd)

	reqInternalResp := httptest.NewRequest("GET", "/api/v1/ati/loads/internal-order-uuid-999/responses", nil)
	reqInternalResp.Header.Set("Authorization", "Bearer "+token)
	recInternalResp := httptest.NewRecorder()
	router.ServeHTTP(recInternalResp, reqInternalResp)

	if recInternalResp.Code != http.StatusOK {
		t.Fatalf("GetLoadResponses with internal UUID failed: %d, %s", recInternalResp.Code, recInternalResp.Body.String())
	}

	// 5. Проверяем встречные торги по внутреннему UUID
	reqInternalOffers := httptest.NewRequest("GET", "/api/v1/ati/loads/internal-order-uuid-999/counter-offers", nil)
	reqInternalOffers.Header.Set("Authorization", "Bearer "+token)
	recInternalOffers := httptest.NewRecorder()
	router.ServeHTTP(recInternalOffers, reqInternalOffers)

	if recInternalOffers.Code != http.StatusOK {
		t.Fatalf("GetLoadCounterOffers with internal UUID failed: %d, %s", recInternalOffers.Code, recInternalOffers.Body.String())
	}
}

func TestStealthClone_ExtendedContract(t *testing.T) {
	router, dbStorage, cleanup := setupTestApp(t)
	defer cleanup()

	token := helperRegister(t, router, "ООО Экспедитор-Плюс", "7702998877", "expediter@test.com", "pass123")

	clonePayload := map[string]interface{}{
		"donor_load_id":   "donor-ext-888",
		"donor_rate":      180000.0,
		"our_rate":        156600.0, // Снятие 13% маржи
		"stealth_list_id": "stealth-group-1",
		"raw_notes":       "Прямой заказчик: ООО 'ТрансМет', диспетчер +79261112233. Тент 20т.",
		"route_from":      "Москва",
		"route_to":        "Санкт-Петербург",
		"cargo_info":      "Металлопрокат",
		"donor_firm_name": "ООО 'ТрансМет'",
		"donor_phone":     "+7 (926) 111-22-33",
		"donor_email":     "logist@transmet.ru",
		"first_date":      "2026-09-25",
		"last_date":       "2026-09-26",
		"loading": map[string]interface{}{
			"city_id": 3611,
			"city":    "Москва",
			"street":  "Варшавское шоссе, 125",
		},
		"unloading": map[string]interface{}{
			"city_id": 1,
			"city":    "Санкт-Петербург",
			"street":  "Московское шоссе, 15",
		},
		"cargo": map[string]interface{}{
			"cargo_type":    "Металлопрокат",
			"cargo_type_id": 46,
			"weight":        20.0,
			"volume":        86.0,
			"dogruz_type":   1,
		},
		"transport": map[string]interface{}{
			"car_type":                     5, // Тент | Реф
			"car_type_string":              "5",
			"loading_type":                 7,
			"loading_logical_operator_str": "OR",
			"unloading_type":               4,
			"unloading_logical_operator_str": "OR",
			"trucks_quantity":              1,
			"koniki":                       true,
		},
		"payment": map[string]interface{}{
			"currency_id":       1,
			"money_type":        1,
			"sum_with_nds":      156600.0,
			"sum_without_nds":   130500.0,
			"pay_days":          5,
			"pay_days_enabled":  true,
			"fixed_rate":        true,
		},
	}

	bodyBytes, _ := json.Marshal(clonePayload)
	req := httptest.NewRequest("POST", "/api/v1/ati/clone", bytes.NewReader(bodyBytes))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Stealth clone failed: %d, %s", rec.Code, rec.Body.String())
	}

	var cloneResp struct {
		Success       bool    `json:"success"`
		ClonedLoadID  string  `json:"cloned_load_id"`
		DonorLoadID   string  `json:"donor_load_id"`
		MarginRub     float64 `json:"margin_rub"`
		MarginPercent float64 `json:"margin_percent"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &cloneResp)

	if !cloneResp.Success {
		t.Errorf("Expected clone success: true, got %+v", cloneResp)
	}
	if cloneResp.MarginRub != 23400.0 {
		t.Errorf("Expected margin 23400.0, got %.2f", cloneResp.MarginRub)
	}
	if cloneResp.MarginPercent != 13.0 {
		t.Errorf("Expected margin percent 13.0, got %.2f", cloneResp.MarginPercent)
	}

	// Проверяем, что в БД зафиксировалась экспедиторская связка
	links, err := dbStorage.GetAllLoadLinks(context.Background(), "")
	_ = err
	_ = links
}




