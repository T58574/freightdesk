package api

import (
	"fmt"
	"io"
	"net/http"

	"doclogista/backend/internal/middleware"
	"doclogista/backend/internal/models"
	"doclogista/backend/internal/storage"

	"github.com/go-chi/chi/v5"
)

// UploadScan загружает скан паспорта/СТС с проверкой 25 МБ, magic bytes и изоляцией компании
func (h *Handler) UploadScan(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	// 1. Ограничение входящего потока 25 МБ
	r.Body = http.MaxBytesReader(w, r.Body, storage.MaxFileSize25MB)
	if err := r.ParseMultipartForm(storage.MaxFileSize25MB); err != nil {
		respondError(w, http.StatusBadRequest, "file_too_large", "Превышен максимальный размер файла (25 МБ) или некорректный запрос")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		respondError(w, http.StatusBadRequest, "missing_file", "Файл в поле 'file' не найден")
		return
	}
	defer file.Close()

	// 2. Сохраняем файл через провайдер хранилища с валидацией Magic Bytes
	fileInfo, err := h.storageProvider.Save(r.Context(), storage.CategoryScans, header.Filename, file)
	if err != nil {
		if err == storage.ErrUnsupportedFileType {
			respondError(w, http.StatusBadRequest, "unsupported_type", "Разрешены только форматы JPEG, PNG и PDF")
			return
		}
		if err == storage.ErrFileTooLarge {
			respondError(w, http.StatusRequestEntityTooLarge, "file_too_large", "Размер файла превышает 25 МБ")
			return
		}
		respondError(w, http.StatusInternalServerError, "storage_error", "Ошибка сохранения файла: "+err.Error())
		return
	}

	// 3. Записываем метаданные в БД с привязкой к тенанту (CompanyID)
	uploadRecord := &models.UploadFile{
		ID:           fileInfo.ID,
		CompanyID:    claims.CompanyID,
		Category:     fileInfo.Category,
		OriginalName: fileInfo.OriginalName,
		RelativePath: fileInfo.RelativePath,
		MimeType:     fileInfo.MimeType,
		SizeBytes:    fileInfo.SizeBytes,
		IsPrivate:    false,
	}

	if err := h.storage.SaveUpload(r.Context(), uploadRecord); err != nil {
		_ = h.storageProvider.Delete(r.Context(), fileInfo.RelativePath)
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка записи метаданных файла: "+err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, uploadRecord)
}

// UploadFacsimile загружает печать или подпись в защищенную категорию (только для роли admin)
func (h *Handler) UploadFacsimile(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil || claims.Role != models.RoleAdmin {
		respondError(w, http.StatusForbidden, "forbidden", "Загрузка факсимиле доступна только администраторам организации")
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

	// Сохраняем в изолированную приватную категорию
	fileInfo, err := h.storageProvider.Save(r.Context(), storage.CategoryFacsimiles, header.Filename, file)
	if err != nil {
		if err == storage.ErrUnsupportedFileType {
			respondError(w, http.StatusBadRequest, "unsupported_type", "Факсимиле должно быть в формате PNG или JPEG")
			return
		}
		respondError(w, http.StatusInternalServerError, "storage_error", "Ошибка сохранения факсимиле: "+err.Error())
		return
	}

	uploadRecord := &models.UploadFile{
		ID:           fileInfo.ID,
		CompanyID:    claims.CompanyID,
		Category:     fileInfo.Category,
		OriginalName: fileInfo.OriginalName,
		RelativePath: fileInfo.RelativePath,
		MimeType:     fileInfo.MimeType,
		SizeBytes:    fileInfo.SizeBytes,
		IsPrivate:    true, // Жестко изолированный файл
	}

	if err := h.storage.SaveUpload(r.Context(), uploadRecord); err != nil {
		_ = h.storageProvider.Delete(r.Context(), fileInfo.RelativePath)
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка сохранения записи факсимиле: "+err.Error())
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"success":       true,
		"id":            uploadRecord.ID,
		"original_name": uploadRecord.OriginalName,
		"category":      uploadRecord.Category,
		"message":       "Факсимиле успешно загружено и изолировано в защищенном хранилище",
	})
}

// GetUploadFile отдает файл с жестким контролем прав тенанта и запретом на скачивание факсимиле
func (h *Handler) GetUploadFile(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Требуется авторизация")
		return
	}

	fileID := chi.URLParam(r, "id")
	upload, err := h.storage.GetUploadByID(r.Context(), fileID)
	if err != nil || upload == nil {
		respondError(w, http.StatusNotFound, "file_not_found", "Файл не найден")
		return
	}

	// 1. Проверка изоляции тенанта (Tenant Isolation)
	if upload.CompanyID != claims.CompanyID {
		respondError(w, http.StatusForbidden, "access_denied", "У вас нет доступа к файлам другой организации")
		return
	}

	// 2. Изоляция факсимиле (152-ФЗ / Защита печатей)
	if upload.IsPrivate {
		respondError(w, http.StatusForbidden, "facsimile_download_forbidden", "Скачивание исходных файлов факсимиле и печатей через публичный API категорически запрещено (152-ФЗ)")
		return
	}

	rc, err := h.storageProvider.Open(r.Context(), upload.RelativePath)
	if err != nil {
		respondError(w, http.StatusNotFound, "file_not_found", "Физический файл не найден на диске")
		return
	}
	defer rc.Close()

	w.Header().Set("Content-Type", upload.MimeType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", upload.SizeBytes))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, upload.OriginalName))

	_, _ = io.Copy(w, rc)
}

// ListUploads возвращает список файлов компании
func (h *Handler) ListUploads(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	category := r.URL.Query().Get("category")

	files, err := h.storage.GetUploadsByCompany(r.Context(), claims.CompanyID, category)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка получения списка файлов: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, files)
}
