package api

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"doclogista/backend/internal/ati"
	"doclogista/backend/internal/auth"
	"doclogista/backend/internal/config"
	"doclogista/backend/internal/crypto"
	"doclogista/backend/internal/db"
	"doclogista/backend/internal/generator"
	"doclogista/backend/internal/middleware"
	"doclogista/backend/internal/models"
	"doclogista/backend/internal/storage"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	cfg             *config.Config
	storage         db.Storage
	storageProvider storage.StorageProvider
	cryptoService   *crypto.CipherService
	atiClient       ati.ATIClient
	radarService    *ati.DualRadarService
	generator       generator.Generator
	pollMu          sync.Mutex
	lastPollTime    map[string]time.Time
}

func NewHandler(
	cfg *config.Config,
	storage db.Storage,
	storageProvider storage.StorageProvider,
	cryptoService *crypto.CipherService,
	atiClient ati.ATIClient,
	radarService *ati.DualRadarService,
	gen generator.Generator,
) *Handler {
	return &Handler{
		cfg:             cfg,
		storage:         storage,
		storageProvider: storageProvider,
		cryptoService:   cryptoService,
		atiClient:       atiClient,
		radarService:    radarService,
		generator:       gen,
		lastPollTime:    make(map[string]time.Time),
	}
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"status":      "ok",
		"service":     "DocLogista Core API",
		"version":     "1.0.0",
		"time":        time.Now().Format(time.RFC3339),
		"db_driver":   h.cfg.DBDriver,
		"environment": h.cfg.Environment,
	})
}

// ---------------- AUTH HANDLERS ----------------

type RegisterRequest struct {
	CompanyName string `json:"company_name"`
	INN         string `json:"inn"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	FullName    string `json:"full_name"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON запрос")
		return
	}

	if req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "missing_fields", "Email и пароль обязательны для регистрации")
		return
	}

	if req.FullName == "" {
		req.FullName = "Пользователь"
	}
	if req.CompanyName == "" {
		req.CompanyName = "Моя организация"
	}

	// Проверка существующего пользователя
	existing, _ := h.storage.GetUserByEmail(r.Context(), req.Email)
	if existing != nil {
		respondError(w, http.StatusConflict, "user_exists", "Пользователь с таким email уже зарегистрирован")
		return
	}

	// Создаем компанию (Тенант)
	company, err := h.storage.CreateCompany(r.Context(), req.CompanyName, req.INN)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка создания организации: "+err.Error())
		return
	}

	// Хешируем пароль
	pwdHash, err := auth.HashPassword(req.Password)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "hash_error", "Ошибка хеширования пароля")
		return
	}

	// Создаем пользователя
	user, err := h.storage.CreateUser(r.Context(), company.ID, req.Email, pwdHash, req.FullName, models.RoleAdmin)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка создания пользователя: "+err.Error())
		return
	}

	// Генерируем сессионный токен и JWT
	sessionToken := auth.GenerateNewSessionToken()
	_ = h.storage.UpdateUserSession(r.Context(), user.ID, sessionToken)

	token, err := auth.GenerateJWT(user, sessionToken, h.cfg.JWTSecret, 24*time.Hour)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "jwt_error", "Ошибка генерации токена")
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"success": true,
		"token":   token,
		"user": map[string]interface{}{
			"id":         user.ID,
			"email":      user.Email,
			"full_name":  user.FullName,
			"role":       user.Role,
			"company_id": user.CompanyID,
		},
		"company": company,
	})
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON запрос")
		return
	}

	user, err := h.storage.GetUserByEmail(r.Context(), req.Email)
	if err != nil || user == nil {
		respondError(w, http.StatusUnauthorized, "invalid_credentials", "Неверный email или пароль")
		return
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		respondError(w, http.StatusUnauthorized, "invalid_credentials", "Неверный email или пароль")
		return
	}

	// Новый сессионный токен аннулирует предыдущие сессии на других устройствах (Single Active Session)
	sessionToken := auth.GenerateNewSessionToken()
	if err := h.storage.UpdateUserSession(r.Context(), user.ID, sessionToken); err != nil {
		respondError(w, http.StatusInternalServerError, "session_error", "Ошибка обновления сессии")
		return
	}

	token, err := auth.GenerateJWT(user, sessionToken, h.cfg.JWTSecret, 24*time.Hour)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "jwt_error", "Ошибка генерации токена")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"token":   token,
		"user": map[string]interface{}{
			"id":         user.ID,
			"email":      user.Email,
			"full_name":  user.FullName,
			"role":       user.Role,
			"company_id": user.CompanyID,
		},
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims != nil {
		_ = h.storage.UpdateUserSession(r.Context(), claims.UserID, "")
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Сессия успешно завершена",
	})
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	user, err := h.storage.GetUserByID(r.Context(), claims.UserID)
	if err != nil || user == nil {
		respondError(w, http.StatusNotFound, "user_not_found", "Пользователь не найден")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"id":         user.ID,
		"email":      user.Email,
		"full_name":  user.FullName,
		"role":       user.Role,
		"company_id": user.CompanyID,
		"created_at": user.CreatedAt,
	})
}

// ---------------- DRIVERS HANDLERS ----------------

func (h *Handler) ListDrivers(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	drivers, err := h.storage.GetDrivers(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка получения водителей: "+err.Error())
		return
	}
	respondJSON(w, http.StatusOK, drivers)
}

type CreateDriverRequest struct {
	FullName          string                    `json:"full_name"`
	Phone             string                    `json:"phone"`
	PassportSeriesNum string                    `json:"passport_series_num"`
	LicenseNumber     string                    `json:"license_number"`
	Status            string                    `json:"status"`
	Rating            float64                   `json:"rating"`
	PassportPII       *crypto.DriverPassportPII `json:"passport_pii,omitempty"`
}

type DriverResponse struct {
	models.Driver
	PassportPII *crypto.DriverPassportPII `json:"passport_pii,omitempty"`
}

func (h *Handler) CreateDriver(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	var req CreateDriverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON запрос")
		return
	}
	if req.FullName == "" || req.Phone == "" {
		respondError(w, http.StatusBadRequest, "missing_fields", "ФИО и телефон водителя обязательны")
		return
	}

	d := models.Driver{
		CompanyID:         claims.CompanyID,
		FullName:          req.FullName,
		Phone:             req.Phone,
		PassportSeriesNum: req.PassportSeriesNum,
		LicenseNumber:     req.LicenseNumber,
		Status:            req.Status,
		Rating:            req.Rating,
	}

	// 152-ФЗ: Сквозное шифрование чувствительных ПДн перед записью в БД
	if req.PassportPII != nil && h.cryptoService != nil {
		encryptedPII, err := h.cryptoService.EncryptPassportPII(req.PassportPII)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "crypto_error", "Ошибка шифрования ПДн водителя: "+err.Error())
			return
		}
		d.PassportEncrypted = encryptedPII
		if d.PassportSeriesNum == "" && req.PassportPII.SeriesNumber != "" {
			d.PassportSeriesNum = maskPassport(req.PassportPII.SeriesNumber)
		}
	}

	if err := h.storage.CreateDriver(r.Context(), &d); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка сохранения водителя: "+err.Error())
		return
	}

	resp := DriverResponse{Driver: d, PassportPII: req.PassportPII}
	respondJSON(w, http.StatusCreated, resp)
}

func (h *Handler) GetDriver(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	driver, err := h.storage.GetDriverByID(r.Context(), id)
	if err != nil || driver == nil {
		respondError(w, http.StatusNotFound, "not_found", "Водитель не найден")
		return
	}

	resp := DriverResponse{Driver: *driver}

	// Расшифровываем ПДн на лету для авторизованного сотрудника
	if len(driver.PassportEncrypted) > 0 && h.cryptoService != nil {
		pii, err := h.cryptoService.DecryptPassportPII(driver.PassportEncrypted)
		if err == nil {
			resp.PassportPII = pii
		}
	}

	respondJSON(w, http.StatusOK, resp)
}

func maskPassport(s string) string {
	if len(s) < 6 {
		return s
	}
	return s[:len(s)-4] + "***" + s[len(s)-1:]
}

func (h *Handler) UpdateDriver(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		FullName          string              `json:"full_name"`
		Phone             string              `json:"phone"`
		LicenseNumber     string              `json:"license_number"`
		PassportSeriesNum string              `json:"passport_series_num"`
		Status            string              `json:"status"`
		Rating            float64             `json:"rating"`
		PassportPII       *crypto.DriverPassportPII `json:"passport_pii,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON")
		return
	}

	existing, err := h.storage.GetDriverByID(r.Context(), id)
	if err != nil || existing == nil {
		respondError(w, http.StatusNotFound, "not_found", "Водитель не найден")
		return
	}

	if req.FullName != "" {
		existing.FullName = req.FullName
	}
	existing.Phone = req.Phone
	existing.LicenseNumber = req.LicenseNumber
	if req.Status != "" {
		existing.Status = req.Status
	}
	if req.Rating > 0 {
		existing.Rating = req.Rating
	}
	if req.PassportSeriesNum != "" {
		existing.PassportSeriesNum = req.PassportSeriesNum
	}

	if req.PassportPII != nil && h.cryptoService != nil {
		enc, err := h.cryptoService.EncryptPassportPII(req.PassportPII)
		if err == nil {
			existing.PassportEncrypted = enc
			if req.PassportPII.SeriesNumber != "" {
				existing.PassportSeriesNum = req.PassportPII.SeriesNumber
			}
		}
	}

	if err := h.storage.UpdateDriver(r.Context(), existing); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка обновления водителя: "+err.Error())
		return
	}
	respondJSON(w, http.StatusOK, existing)
}

func (h *Handler) DeleteDriver(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.storage.DeleteDriver(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка удаления водителя: "+err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]bool{"success": true})
}

// ---------------- VEHICLES HANDLERS ----------------

func (h *Handler) ListVehicles(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	vehicles, err := h.storage.GetVehicles(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка получения ТС: "+err.Error())
		return
	}
	respondJSON(w, http.StatusOK, vehicles)
}

func (h *Handler) CreateVehicle(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	var v models.Vehicle
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON")
		return
	}
	v.CompanyID = claims.CompanyID
	if v.PlateNumber == "" || v.MakeModel == "" || v.Type == "" {
		respondError(w, http.StatusBadRequest, "missing_fields", "Тип ТС, марка и госномер обязательны")
		return
	}

	if err := h.storage.CreateVehicle(r.Context(), &v); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка сохранения ТС: "+err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, v)
}

func (h *Handler) GetVehicle(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	vehicle, err := h.storage.GetVehicleByID(r.Context(), id)
	if err != nil || vehicle == nil {
		respondError(w, http.StatusNotFound, "not_found", "ТС не найдено")
		return
	}
	respondJSON(w, http.StatusOK, vehicle)
}

func (h *Handler) UpdateVehicle(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var v models.Vehicle
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON")
		return
	}
	v.ID = id
	if err := h.storage.UpdateVehicle(r.Context(), &v); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка обновления ТС: "+err.Error())
		return
	}
	respondJSON(w, http.StatusOK, v)
}

func (h *Handler) DeleteVehicle(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.storage.DeleteVehicle(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка удаления ТС: "+err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]bool{"success": true})
}

// ---------------- ORDERS HANDLERS ----------------

func (h *Handler) ListOrders(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	orders, err := h.storage.GetOrders(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка получения заявок: "+err.Error())
		return
	}
	for i := range orders {
		orders[i].RouteFrom = ati.CleanCityString(orders[i].RouteFrom)
		orders[i].RouteTo = ati.CleanCityString(orders[i].RouteTo)
	}
	respondJSON(w, http.StatusOK, orders)
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	var o models.ATIOrder
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON")
		return
	}
	o.CompanyID = claims.CompanyID
	if o.OrderNumber == "" || o.RouteFrom == "" || o.RouteTo == "" {
		respondError(w, http.StatusBadRequest, "missing_fields", "Номер заявки и маршрут обязательны")
		return
	}
	if o.StateHash == "" {
		o.StateHash = "initial"
	}

	if err := h.storage.CreateOrder(r.Context(), &o); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка создания заявки: "+err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, o)
}

func (h *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	order, err := h.storage.GetOrderByID(r.Context(), id)
	if err != nil || order == nil {
		respondError(w, http.StatusNotFound, "not_found", "Заявка не найдена")
		return
	}
	respondJSON(w, http.StatusOK, order)
}

type UpdateStatusRequest struct {
	Status string `json:"status"`
}

func (h *Handler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Status == "" {
		respondError(w, http.StatusBadRequest, "invalid_input", "Укажите новый статус")
		return
	}

	if err := h.storage.UpdateOrderStatus(r.Context(), id, req.Status); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка обновления статуса: "+err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"id": id, "status": req.Status})
}

type AssignDriverRequest struct {
	DriverID  string `json:"driver_id"`
	TractorID string `json:"tractor_id"`
	TrailerID string `json:"trailer_id"`
}

func (h *Handler) AssignDriverToOrder(w http.ResponseWriter, r *http.Request) {
	orderID := chi.URLParam(r, "id")
	var req AssignDriverRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.DriverID == "" {
		respondError(w, http.StatusBadRequest, "invalid_input", "Водитель обязателен для связывания")
		return
	}

	if err := h.storage.AssignDriverToOrder(r.Context(), orderID, req.DriverID, req.TractorID, req.TrailerID); err != nil {
		respondError(w, http.StatusInternalServerError, "db_error", "Ошибка связывания заявки с водителем: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"order_id":   orderID,
		"driver_id":  req.DriverID,
		"tractor_id": req.TractorID,
		"trailer_id": req.TrailerID,
		"status":     "assigned",
	})
}

// ---------------- HELPERS ----------------

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   code,
		"message": message,
	})
}
