package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"doclogista/backend/internal/crypto"
	"doclogista/backend/internal/generator"
	"doclogista/backend/internal/middleware"
	"doclogista/backend/internal/models"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type GenerateDocPayload struct {
	DocType      string  `json:"doc_type"` // "order_agreement", "labor_contract", "vehicle_lease"
	DriverID     string  `json:"driver_id"`
	TractorID    *string `json:"tractor_id,omitempty"`
	TrailerID    *string `json:"trailer_id,omitempty"`
	OrderID      *string `json:"order_id,omitempty"`
	HasStamp     *bool   `json:"has_stamp,omitempty"`
	HasSignature *bool   `json:"has_signature,omitempty"`
}

// GenerateDocument формирует юридический документ (PDF + DOCX) с наложением факсимиле
func (h *Handler) GenerateDocument(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.CompanyID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	companyID := claims.CompanyID

	var payload GenerateDocPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_payload", err.Error())
		return
	}

	if payload.DriverID == "" {
		respondError(w, http.StatusBadRequest, "missing_driver", "driver_id is required")
		return
	}

	if payload.DocType == "" {
		payload.DocType = "order_agreement"
	}

	// 1. Получаем профиль компании
	comp, _ := h.storage.GetCompanyByID(r.Context(), companyID)
	companyProfile := generator.CompanyProfile{
		Name:          "ООО «Логистик Групп»",
		INN:           "7701234567",
		KPP:           "770101001",
		OGRN:          "1157746123456",
		Address:       "125009, г. Москва, ул. Тверская, д. 10",
		DirectorTitle: "Генеральный директор",
		DirectorName:  "Иванов И.И.",
		Phone:         "+7 (495) 123-45-67",
		Email:         "info@logist-group.ru",
		BankName:      "ПАО Сбербанк г. Москва",
		BIK:           "044525225",
		CorrAccount:   "30101810400000000225",
		CurrAccount:   "40702810938000012345",
	}
	if comp != nil {
		if comp.Name != "" {
			companyProfile.Name = comp.Name
		}
		if comp.INN != "" {
			companyProfile.INN = comp.INN
		}
		if comp.KPP != "" {
			companyProfile.KPP = comp.KPP
		}
		if comp.OGRN != "" {
			companyProfile.OGRN = comp.OGRN
		}
		if comp.Address != "" {
			companyProfile.Address = comp.Address
		}
		if comp.DirectorTitle != "" {
			companyProfile.DirectorTitle = comp.DirectorTitle
		}
		if comp.DirectorName != "" {
			companyProfile.DirectorName = comp.DirectorName
		}
		if comp.Phone != "" {
			companyProfile.Phone = comp.Phone
		}
		if comp.Email != "" {
			companyProfile.Email = comp.Email
		}
		if comp.BankName != "" {
			companyProfile.BankName = comp.BankName
		}
		if comp.BIK != "" {
			companyProfile.BIK = comp.BIK
		}
		if comp.CorrAccount != "" {
			companyProfile.CorrAccount = comp.CorrAccount
		}
		if comp.CurrAccount != "" {
			companyProfile.CurrAccount = comp.CurrAccount
		}
	}

	// 2. Получаем водителя и дешифруем ПДн (152-ФЗ)
	driver, err := h.storage.GetDriverByID(r.Context(), payload.DriverID)
	if err != nil {
		respondError(w, http.StatusNotFound, "driver_not_found", "Driver not found")
		return
	}

	var passportData crypto.DriverPassportPII
	if len(driver.PassportEncrypted) > 0 {
		decrypted, err := h.cryptoService.DecryptPassportPII(driver.PassportEncrypted)
		if err == nil && decrypted != nil {
			passportData = *decrypted
		}
	}

	series := ""
	number := ""
	parts := strings.Fields(passportData.SeriesNumber)
	if len(parts) >= 3 {
		series = parts[0] + " " + parts[1]
		number = parts[2]
	} else if len(parts) == 2 {
		series = parts[0]
		number = parts[1]
	} else if len(parts) == 1 {
		number = parts[0]
	}
	if driver.PassportSeriesNum != "" && (series == "" || number == "") {
		pParts := strings.Fields(driver.PassportSeriesNum)
		if len(pParts) >= 3 {
			series = pParts[0] + " " + pParts[1]
			number = pParts[2]
		}
	}

	driverData := generator.DriverData{
		FullName:            driver.FullName,
		Phone:               driver.Phone,
		PassportSeries:      series,
		PassportNumber:      number,
		PassportIssuedBy:    passportData.IssuedBy,
		PassportIssueDate:   passportData.IssueDate,
		PassportDeptCode:    passportData.DivisionCode,
		RegistrationAddress: passportData.Registration,
		BirthDate:           passportData.BirthDate,
		LicenseNumber:       driver.LicenseNumber,
	}

	// 3. Получаем ТС (тягач и полуприцеп)
	var tractorData *generator.VehicleData
	if payload.TractorID != nil && *payload.TractorID != "" {
		v, err := h.storage.GetVehicleByID(r.Context(), *payload.TractorID)
		if err == nil && v != nil {
			tractorData = &generator.VehicleData{
				Type:        v.Type,
				MakeModel:   v.MakeModel,
				PlateNumber: v.PlateNumber,
				STSNumber:   v.STSNumber,
				CapacityTon: v.CapacityTon,
				VolumeM3:    v.VolumeM3,
			}
		}
	}

	var trailerData *generator.VehicleData
	if payload.TrailerID != nil && *payload.TrailerID != "" {
		v, err := h.storage.GetVehicleByID(r.Context(), *payload.TrailerID)
		if err == nil && v != nil {
			trailerData = &generator.VehicleData{
				Type:        v.Type,
				MakeModel:   v.MakeModel,
				PlateNumber: v.PlateNumber,
				STSNumber:   v.STSNumber,
				CapacityTon: v.CapacityTon,
				VolumeM3:    v.VolumeM3,
			}
		}
	}

	// 4. Получаем данные заявки ATI.SU
	var orderData *generator.OrderData
	if payload.OrderID != nil && *payload.OrderID != "" {
		ord, err := h.storage.GetOrderByID(r.Context(), *payload.OrderID)
		if err == nil && ord != nil {
			rateRub := ord.RateNDS
			rateType := "с НДС"
			if rateRub <= 0 && ord.RateNoNDS > 0 {
				rateRub = ord.RateNoNDS
				rateType = "без НДС"
			}
			orderData = &generator.OrderData{
				OrderNumber:   ord.OrderNumber,
				OrderDate:     time.Now().Format("02.01.2006"),
				RouteFrom:     ord.RouteFrom,
				RouteTo:       ord.RouteTo,
				CargoName:     ord.CargoInfo,
				RateRub:       rateRub,
				RateType:      rateType,
				PaymentTerms:  "в течение 5 банковских дней по оригиналам ТТН",
			}
		}
	}

	// 5. Разрешение факсимиле (печать и подпись)
	hasStamp := true
	if payload.HasStamp != nil {
		hasStamp = *payload.HasStamp
	}
	hasSig := true
	if payload.HasSignature != nil {
		hasSig = *payload.HasSignature
	}

	var stampPath, sigPath string
	stamps, _ := h.storage.GetUploadsByCompany(r.Context(), companyID, "stamp")
	if len(stamps) > 0 {
		absPath, err := h.storageProvider.GetAbsolutePath(stamps[0].RelativePath)
		if err == nil {
			stampPath = absPath
		}
	}
	sigs, _ := h.storage.GetUploadsByCompany(r.Context(), companyID, "signature")
	if len(sigs) > 0 {
		absPath, err := h.storageProvider.GetAbsolutePath(sigs[0].RelativePath)
		if err == nil {
			sigPath = absPath
		}
	}

	genReq := generator.GenerateContractRequest{
		DocType:       payload.DocType,
		Company:       companyProfile,
		Driver:        driverData,
		Tractor:       tractorData,
		Trailer:       trailerData,
		Order:         orderData,
		HasStamp:      hasStamp,
		HasSignature:  hasSig,
		StampPath:     stampPath,
		SignaturePath: sigPath,
	}

	genResp, err := h.generator.GenerateContract(r.Context(), genReq)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "generation_failed", err.Error())
		return
	}

	// 6. Сохраняем запись о сгенерированном документе в БД
	doc := &models.Document{
		ID:        uuid.New().String(),
		CompanyID: companyID,
		Type:      payload.DocType,
		DocNumber: genResp.DocNumber,
		OrderID:   payload.OrderID,
		DriverID:  &payload.DriverID,
		FilePath:  genResp.PDFPath,
		DocxPath:  genResp.DocxPath,
		Status:    "generated",
	}

	if err := h.storage.CreateDocument(r.Context(), doc); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Failed to record generated document")
		return
	}

	// Если документ привязан к заявке АТИ, обновляем статус
	if payload.OrderID != nil && *payload.OrderID != "" {
		_ = h.storage.UpdateOrderStatus(r.Context(), *payload.OrderID, "assigned")
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"success":           true,
		"document":          doc,
		"pdf_download_url":  fmt.Sprintf("/api/v1/documents/%s/download?format=pdf", doc.ID),
		"docx_download_url": fmt.Sprintf("/api/v1/documents/%s/download?format=docx", doc.ID),
		"pdf_size":          genResp.PDFSize,
		"docx_size":         genResp.DocxSize,
	})
}

// ListDocuments возвращает журнал сгенерированных договоров компании
func (h *Handler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.CompanyID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	companyID := claims.CompanyID

	docs, err := h.storage.GetDocuments(r.Context(), companyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"documents": docs,
		"total":     len(docs),
	})
}

// GetDocumentByID возвращает данные конкретного документа
func (h *Handler) GetDocumentByID(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.CompanyID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	companyID := claims.CompanyID
	docID := chi.URLParam(r, "id")

	doc, err := h.storage.GetDocumentByID(r.Context(), docID)
	if err != nil || doc.CompanyID != companyID {
		respondError(w, http.StatusNotFound, "document_not_found", "Document not found")
		return
	}

	respondJSON(w, http.StatusOK, doc)
}

// GetDocument алиас для GetDocumentByID
func (h *Handler) GetDocument(w http.ResponseWriter, r *http.Request) {
	h.GetDocumentByID(w, r)
}

// DownloadDocumentFile отдает PDF или DOCX файл договора
func (h *Handler) DownloadDocumentFile(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.CompanyID == "" {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}
	companyID := claims.CompanyID
	docID := chi.URLParam(r, "id")

	doc, err := h.storage.GetDocumentByID(r.Context(), docID)
	if err != nil || doc.CompanyID != companyID {
		respondError(w, http.StatusNotFound, "document_not_found", "Document not found")
		return
	}

	format := strings.ToLower(r.URL.Query().Get("format"))
	if format == "" {
		format = "pdf"
	}

	targetPath := doc.FilePath
	contentType := "application/pdf"
	ext := "pdf"

	if format == "docx" {
		targetPath = doc.DocxPath
		contentType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
		ext = "docx"
	}

	if targetPath == "" || !fileExists(targetPath) {
		respondError(w, http.StatusNotFound, "file_not_found", "Requested document file does not exist on disk")
		return
	}

	filename := fmt.Sprintf("%s_%s.%s", doc.Type, doc.DocNumber, ext)
	filename = strings.ReplaceAll(filename, "/", "-")
	filename = strings.ReplaceAll(filename, " ", "_")

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	http.ServeFile(w, r, targetPath)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return true
}
