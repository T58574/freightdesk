package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"doclogista/backend/internal/auth"
	"doclogista/backend/internal/middleware"
	"doclogista/backend/internal/models"
	"doclogista/backend/internal/storage"

	"github.com/go-chi/chi/v5"
)

// SettingsResponse агрегированные настройки для фронтенда
type SettingsResponse struct {
	User       *models.User                `json:"user"`
	Company    *models.Company             `json:"company"`
	ATI        *models.CompanyATICredentials `json:"ati"`
	Facsimiles FacsimileStatus             `json:"facsimiles"`
}

type FacsimileStatus struct {
	HasStamp          bool   `json:"has_stamp"`
	HasSignature      bool   `json:"has_signature"`
	StampFilename     string `json:"stamp_filename,omitempty"`
	SignatureFilename string `json:"signature_filename,omitempty"`
	StampURL          string `json:"stamp_url,omitempty"`
	SignatureURL      string `json:"signature_url,omitempty"`
}

// GetSettings возвращает все рабочие настройки компании, профиля и интеграций
func (h *Handler) GetSettings(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	user, err := h.storage.GetUserByID(r.Context(), claims.UserID)
	if err != nil || user == nil {
		respondError(w, http.StatusNotFound, "user_not_found", "Пользователь не найден")
		return
	}

	company, err := h.storage.GetCompanyByID(r.Context(), claims.CompanyID)
	if err != nil || company == nil {
		respondError(w, http.StatusNotFound, "company_not_found", "Организация не найдена")
		return
	}

	atiCreds, _ := h.storage.GetATICredentials(r.Context(), claims.CompanyID)
	if atiCreds == nil {
		atiCreds = &models.CompanyATICredentials{
			CompanyID:      claims.CompanyID,
			ATIID:          "",
			TokenStatus:    "inactive",
			PollingEnabled: false,
			HasToken:       false,
		}
	} else {
		atiCreds.HasToken = len(atiCreds.EncryptedToken) > 0
		if atiCreds.HasToken {
			atiCreds.TokenMasked = "ati_••••••••"
			if len(atiCreds.EncryptedToken) > 16 {
				atiCreds.TokenMasked = fmt.Sprintf("ati_••••••••%s", atiCreds.ATIID)
			}
		}
	}

	// Проверяем наличие факсимиле
	stamps, _ := h.storage.GetUploadsByCompany(r.Context(), claims.CompanyID, "stamp")
	sigs, _ := h.storage.GetUploadsByCompany(r.Context(), claims.CompanyID, "signature")

	facStatus := FacsimileStatus{
		HasStamp:     len(stamps) > 0,
		HasSignature: len(sigs) > 0,
	}
	if len(stamps) > 0 {
		facStatus.StampFilename = stamps[0].OriginalName
		facStatus.StampURL = "/api/v1/settings/facsimile/stamp"
	}
	if len(sigs) > 0 {
		facStatus.SignatureFilename = sigs[0].OriginalName
		facStatus.SignatureURL = "/api/v1/settings/facsimile/signature"
	}

	respondJSON(w, http.StatusOK, SettingsResponse{
		User:       user,
		Company:    company,
		ATI:        atiCreds,
		Facsimiles: facStatus,
	})
}

// UpdateCompanyRequest структура обновления реквизитов организации
type UpdateCompanyRequest struct {
	Name          string `json:"name"`
	INN           string `json:"inn"`
	KPP           string `json:"kpp"`
	OGRN          string `json:"ogrn"`
	Address       string `json:"address"`
	DirectorTitle string `json:"director_title"`
	DirectorName  string `json:"director_name"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	BankName      string `json:"bank_name"`
	BIK           string `json:"bik"`
	CorrAccount   string `json:"corr_account"`
	CurrAccount   string `json:"curr_account"`
	Basis         string `json:"basis"`
}

func (h *Handler) UpdateCompanySettings(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	var req UpdateCompanyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON запрос")
		return
	}

	if req.Name == "" || req.INN == "" {
		respondError(w, http.StatusBadRequest, "missing_fields", "Наименование организации и ИНН обязательны")
		return
	}

	company := &models.Company{
		ID:            claims.CompanyID,
		Name:          req.Name,
		INN:           req.INN,
		KPP:           req.KPP,
		OGRN:          req.OGRN,
		Address:       req.Address,
		DirectorTitle: req.DirectorTitle,
		DirectorName:  req.DirectorName,
		Phone:         req.Phone,
		Email:         req.Email,
		BankName:      req.BankName,
		BIK:           req.BIK,
		CorrAccount:   req.CorrAccount,
		CurrAccount:   req.CurrAccount,
		Basis:         req.Basis,
	}

	if err := h.storage.UpdateCompany(r.Context(), company); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка обновления реквизитов: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"company": company,
	})
}

// UpdateATIRequest параметры обновления интеграции ATI.SU
type UpdateATIRequest struct {
	ATIID          string `json:"ati_id"`
	Token          string `json:"token,omitempty"` // Передается при смене токена
	StealthListID  string `json:"stealth_list_id"`
	PollingEnabled bool   `json:"polling_enabled"`
}

func (h *Handler) UpdateATISettings(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	var req UpdateATIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON запрос")
		return
	}

	existing, _ := h.storage.GetATICredentials(r.Context(), claims.CompanyID)

	var encryptedToken []byte
	if req.Token != "" {
		// Шифруем токен мастер-ключом AES-256-GCM
		enc, err := h.cryptoService.Encrypt([]byte(req.Token))
		if err != nil {
			respondError(w, http.StatusInternalServerError, "crypto_error", "Ошибка шифрования токена: "+err.Error())
			return
		}
		encryptedToken = enc
	} else if existing != nil {
		encryptedToken = existing.EncryptedToken
	}

	tokenStatus := "inactive"
	if len(encryptedToken) > 0 {
		tokenStatus = "active"
	}

	creds := &models.CompanyATICredentials{
		CompanyID:      claims.CompanyID,
		ATIID:          req.ATIID,
		EncryptedToken: encryptedToken,
		StealthListID:  req.StealthListID,
		TokenStatus:    tokenStatus,
		PollingEnabled: req.PollingEnabled,
	}

	if err := h.storage.SaveATICredentials(r.Context(), creds); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка сохранения данных ATI: "+err.Error())
		return
	}

	// Динамически управляем фоновым радаром компании
	if req.PollingEnabled && len(encryptedToken) > 0 {
		tokenStr := req.Token
		if tokenStr == "" {
			dec, err := h.cryptoService.Decrypt(encryptedToken)
			if err == nil {
				tokenStr = string(dec)
			}
		}
		if tokenStr != "" {
			h.radarService.StartRadar(claims.CompanyID, tokenStr, 60*time.Second, 3*time.Minute)
		}
	} else {
		h.radarService.StopRadar(claims.CompanyID)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":        true,
		"ati_id":         creds.ATIID,
		"stealth_list_id": creds.StealthListID,
		"polling_enabled": creds.PollingEnabled,
		"token_status":   creds.TokenStatus,
		"has_token":      len(encryptedToken) > 0,
	})
}

// UpdateProfileRequest структура профиля логиста
type UpdateProfileRequest struct {
	FullName    string `json:"full_name"`
	Email       string `json:"email"`
	NewPassword string `json:"new_password,omitempty"`
}

func (h *Handler) UpdateUserProfile(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON запрос")
		return
	}

	if req.FullName == "" || req.Email == "" {
		respondError(w, http.StatusBadRequest, "missing_fields", "ФИО и email обязательны")
		return
	}

	var pwdHash string
	if req.NewPassword != "" {
		hsh, err := auth.HashPassword(req.NewPassword)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "hash_error", "Ошибка хеширования пароля")
			return
		}
		pwdHash = hsh
	}

	if err := h.storage.UpdateUserProfile(r.Context(), claims.UserID, req.FullName, req.Email, pwdHash); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка обновления профиля: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"full_name": req.FullName,
		"email":     req.Email,
	})
}

// UploadStamp сохраняет печать компании
func (h *Handler) UploadStamp(w http.ResponseWriter, r *http.Request) {
	h.uploadFacsimileFile(w, r, "stamp")
}

// UploadSignature сохраняет подпись руководителя
func (h *Handler) UploadSignature(w http.ResponseWriter, r *http.Request) {
	h.uploadFacsimileFile(w, r, "signature")
}

func (h *Handler) uploadFacsimileFile(w http.ResponseWriter, r *http.Request, category string) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, storage.MaxFileSize25MB)
	if err := r.ParseMultipartForm(storage.MaxFileSize25MB); err != nil {
		respondError(w, http.StatusBadRequest, "file_too_large", "Превышен максимальный размер файла (25 МБ)")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "missing_file", "Файл факсимиле в поле 'file' не найден")
		return
	}
	defer file.Close()

	fileInfo, err := h.storageProvider.Save(r.Context(), storage.CategoryFacsimiles, header.Filename, file)
	if err != nil {
		if err == storage.ErrUnsupportedFileType {
			respondError(w, http.StatusBadRequest, "unsupported_type", "Факсимиле должно быть в формате PNG или JPEG")
			return
		}
		respondError(w, http.StatusInternalServerError, "storage_error", "Ошибка сохранения: "+err.Error())
		return
	}

	uploadRecord := &models.UploadFile{
		ID:           fileInfo.ID,
		CompanyID:    claims.CompanyID,
		Category:     category, // "stamp" или "signature"
		OriginalName: fileInfo.OriginalName,
		RelativePath: fileInfo.RelativePath,
		MimeType:     fileInfo.MimeType,
		SizeBytes:    fileInfo.SizeBytes,
		IsPrivate:    true, // Защита от отдачи наружу
	}

	// Удаляем старые факсимиле этой же категории
	oldFiles, _ := h.storage.GetUploadsByCompany(r.Context(), claims.CompanyID, category)
	for _, old := range oldFiles {
		_ = h.storageProvider.Delete(r.Context(), old.RelativePath)
		_ = h.storage.DeleteUpload(r.Context(), old.ID)
	}

	if err := h.storage.SaveUpload(r.Context(), uploadRecord); err != nil {
		_ = h.storageProvider.Delete(r.Context(), fileInfo.RelativePath)
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка сохранения записи: "+err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"success":       true,
		"category":      category,
		"original_name": uploadRecord.OriginalName,
		"file_id":       uploadRecord.ID,
		"preview_url":   fmt.Sprintf("/api/v1/settings/facsimile/%s", category),
	})
}

// GetFacsimilePreview безопасно отдает изображение печати или подписи для предпросмотра внутри организации
func (h *Handler) GetFacsimilePreview(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	category := chi.URLParam(r, "type")
	if category != "stamp" && category != "signature" {
		respondError(w, http.StatusBadRequest, "invalid_type", "Недопустимый тип факсимиле")
		return
	}

	files, err := h.storage.GetUploadsByCompany(r.Context(), claims.CompanyID, category)
	if err != nil || len(files) == 0 {
		respondError(w, http.StatusNotFound, "file_not_found", "Файл факсимиле не найден")
		return
	}

	upload := files[0]
	rc, err := h.storageProvider.Open(r.Context(), upload.RelativePath)
	if err != nil {
		respondError(w, http.StatusNotFound, "file_not_found", "Физический файл не найден на диске")
		return
	}
	defer rc.Close()

	w.Header().Set("Content-Type", upload.MimeType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", upload.SizeBytes))
	w.Header().Set("Cache-Control", "private, no-cache, no-store, must-revalidate")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, upload.OriginalName))

	_, _ = io.Copy(w, rc)
}

// DeleteFacsimile удаляет печать или подпись организации
func (h *Handler) DeleteFacsimile(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	category := chi.URLParam(r, "type")
	if category != "stamp" && category != "signature" {
		respondError(w, http.StatusBadRequest, "invalid_type", "Недопустимый тип факсимиле")
		return
	}

	files, _ := h.storage.GetUploadsByCompany(r.Context(), claims.CompanyID, category)
	for _, f := range files {
		_ = h.storageProvider.Delete(r.Context(), f.RelativePath)
		_ = h.storage.DeleteUpload(r.Context(), f.ID)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Факсимиле успешно удалено",
	})
}

