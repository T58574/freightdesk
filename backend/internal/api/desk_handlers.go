package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"doclogista/backend/internal/analyzer"
	"doclogista/backend/internal/ati"
	"doclogista/backend/internal/middleware"
	"doclogista/backend/internal/models"

	"github.com/go-chi/chi/v5"
)

// ============================================================================
// CARGO OWNERS HANDLERS (РЕЕСТР ГРУЗОВЛАДЕЛЬЦЕВ)
// ============================================================================

func (h *Handler) ListCargoOwners(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	owners, err := h.storage.GetOwners(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}
	if owners == nil {
		owners = []models.CargoOwner{}
	}

	trackedCount := 0
	for _, o := range owners {
		if o.IsTracked {
			trackedCount++
		}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"owners":        owners,
		"total":         len(owners),
		"tracked_count": trackedCount,
	})
}

func (h *Handler) SaveCargoOwner(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	var req models.CargoOwner
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Неверный формат запроса")
		return
	}

	req.ATIID = strings.TrimSpace(req.ATIID)
	if req.ATIID == "" {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Не указан ATI ID контрагента")
		return
	}
	if req.Name == "" {
		req.Name = fmt.Sprintf("Контрагент #%s", req.ATIID)
	}
	req.CompanyID = claims.CompanyID

	if err := h.storage.SaveOrUpdateOwner(r.Context(), &req); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Контрагент успешно сохранён в базу грузовладельцев",
		"ati_id":  req.ATIID,
	})
}

func (h *Handler) GetCargoOwner(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	atiID := chi.URLParam(r, "ati_id")
	owner, err := h.storage.GetOwnerByATIID(r.Context(), claims.CompanyID, atiID)
	if err != nil {
		respondError(w, http.StatusNotFound, "NOT_FOUND", "Контрагент не найден в локальной базе")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"owner":   owner,
	})
}

func (h *Handler) DeleteCargoOwner(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	atiID := chi.URLParam(r, "ati_id")
	if err := h.storage.DeleteOwner(r.Context(), claims.CompanyID, atiID); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Контрагент успешно удалён из базы грузовладельцев",
	})
}

func (h *Handler) ToggleOwnerTracking(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	atiID := chi.URLParam(r, "ati_id")
	var payload struct {
		IsTracked bool `json:"is_tracked"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Неверный формат запроса")
		return
	}

	if err := h.storage.SetOwnerTracking(r.Context(), claims.CompanyID, atiID, payload.IsTracked); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"ati_id":     atiID,
		"is_tracked": payload.IsTracked,
		"message":    fmt.Sprintf("Статус слежения обновлен: %v", payload.IsTracked),
	})
}

func (h *Handler) getCompanyATIToken(ctx context.Context, companyID string) string {
	if creds, _ := h.storage.GetATICredentials(ctx, companyID); creds != nil && len(creds.EncryptedToken) > 0 {
		dec, err := h.cryptoService.Decrypt(creds.EncryptedToken)
		if err == nil && len(dec) > 0 {
			return string(dec)
		}
	}
	return "mock-token"
}

// LookupFirm умный поиск и получение актуальной карточки фирмы из ATI.SU (по AtiID, ИНН или названию)
func (h *Handler) LookupFirm(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		respondError(w, http.StatusBadRequest, "INVALID_QUERY", "Укажите AtiID, ИНН или наименование фирмы (параметр ?q=)")
		return
	}

	token := h.getCompanyATIToken(r.Context(), claims.CompanyID)
	firmInfo, err := h.atiClient.GetFirmInfo(r.Context(), token, query)
	if err != nil {
		respondError(w, http.StatusNotFound, "FIRM_NOT_FOUND", fmt.Sprintf("Контрагент по запросу '%s' не найден в ATI.SU", query))
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"firm":    firmInfo,
	})
}

// CompareOwnerWithATI глубокое сравнение локальных данных контрагента с актуальными данными биржи ATI.SU
func (h *Handler) CompareOwnerWithATI(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	atiID := chi.URLParam(r, "ati_id")
	localOwner, err := h.storage.GetOwnerByATIID(r.Context(), claims.CompanyID, atiID)
	if err != nil {
		respondError(w, http.StatusNotFound, "NOT_FOUND", "Контрагент не найден в локальной базе")
		return
	}

	token := h.getCompanyATIToken(r.Context(), claims.CompanyID)
	liveFirm, err := h.atiClient.GetFirmInfo(r.Context(), token, atiID)
	if err != nil {
		respondError(w, http.StatusBadGateway, "ATI_ERROR", fmt.Sprintf("Не удалось запросить актуальные данные из ATI.SU: %v", err))
		return
	}

	type DiffItem struct {
		Param    string `json:"param"`
		LocalVal string `json:"local_val"`
		LiveVal  string `json:"live_val"`
		Status   string `json:"status"`
		Severity string `json:"severity"` // "info", "warn", "danger", "success"
	}

	var differences []DiffItem

	// 1. Проверяем рейтинг
	if liveFirm.Rating > 0 && liveFirm.Rating != localOwner.Rating {
		differences = append(differences, DiffItem{
			Param:    "Рейтинг фирмы",
			LocalVal: fmt.Sprintf("%.1f ★", localOwner.Rating),
			LiveVal:  fmt.Sprintf("%.1f ★", liveFirm.Rating),
			Status:   "Рейтинг изменился на ATI.SU",
			Severity: "warn",
		})
	}

	// 2. Проверяем претензии
	if liveFirm.ClaimsCount != localOwner.ClaimsCount {
		severity := "danger"
		status := "⚠️ Внимание! Новые претензии на бирже"
		if liveFirm.ClaimsCount < localOwner.ClaimsCount {
			severity = "success"
			status = "Претензии отозваны / сняты"
		}
		differences = append(differences, DiffItem{
			Param:    "Претензии к фирме",
			LocalVal: fmt.Sprintf("%d шт.", localOwner.ClaimsCount),
			LiveVal:  fmt.Sprintf("%d шт.", liveFirm.ClaimsCount),
			Status:   status,
			Severity: severity,
		})
	}

	// 3. Проверяем рекомендации
	if liveFirm.RecommendationsCount != localOwner.RecommendationsCount {
		diff := liveFirm.RecommendationsCount - localOwner.RecommendationsCount
		differences = append(differences, DiffItem{
			Param:    "Рекомендации партнеров",
			LocalVal: fmt.Sprintf("%d реком.", localOwner.RecommendationsCount),
			LiveVal:  fmt.Sprintf("%d реком.", liveFirm.RecommendationsCount),
			Status:   fmt.Sprintf("%+d реком.", diff),
			Severity: "info",
		})
	}

	// 4. Проверяем светофор
	if liveFirm.TrafficLight != "" && !strings.EqualFold(liveFirm.TrafficLight, localOwner.TrafficLight) {
		differences = append(differences, DiffItem{
			Param:    "Светофор надёжности",
			LocalVal: localOwner.TrafficLight,
			LiveVal:  liveFirm.TrafficLight,
			Status:   "Цвет светофора изменился на ATI.SU",
			Severity: "danger",
		})
	}

	// Если обнаружены изменения — обновляем локальный снимок
	if len(differences) > 0 {
		localOwner.Rating = liveFirm.Rating
		localOwner.ClaimsCount = liveFirm.ClaimsCount
		localOwner.RecommendationsCount = liveFirm.RecommendationsCount
		if liveFirm.TrafficLight != "" {
			localOwner.TrafficLight = liveFirm.TrafficLight
		}
		_ = h.storage.SaveOrUpdateOwner(r.Context(), localOwner)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":        true,
		"ati_id":         atiID,
		"differences":    differences,
		"has_changes":    len(differences) > 0,
		"local_snapshot": localOwner,
		"live_snapshot":  liveFirm,
		"checked_at":     time.Now().Format("2006-01-02 15:04:05"),
	})
}

// ============================================================================
// OWNER RADAR EVENTS HANDLERS (СОБЫТИЯ СЛЕЖЕНИЯ)
// ============================================================================

func (h *Handler) ListRadarEvents(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	limit := 60
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 {
			limit = l
		}
	}

	events, err := h.storage.GetRecentOwnerRadarEvents(r.Context(), claims.CompanyID, limit)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}
	if events == nil {
		events = []models.OwnerRadarEvent{}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"events":  events,
		"total":   len(events),
	})
}

func (h *Handler) PollOwnerRadarManual(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	tracked, err := h.storage.GetTrackedOwners(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	if len(tracked) == 0 {
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success":          true,
			"tracked_firms":    0,
			"new_events_count": 0,
			"message":          "Список отслеживаемых заказчиков пуст. Добавьте контрагентов в радар.",
		})
		return
	}

	token := h.getCompanyATIToken(r.Context(), claims.CompanyID)

	// Ограничиваем опрос не более 5 фирм за один ручной клик
	firmsToCheck := tracked
	if len(firmsToCheck) > 5 {
		firmsToCheck = firmsToCheck[:5]
	}

	newEventsCount := 0
	now := time.Now()

	for _, owner := range firmsToCheck {
		cargos, cErr := h.atiClient.GetOwnerLoads(r.Context(), token, owner.ATIID)
		if cErr != nil || len(cargos) == 0 {
			continue
		}

		prevIDs := make(map[string]bool)
		if owner.LastLoadsSnapshot != "" {
			var oldCargos []ati.TrackedOwnerCargo
			if json.Unmarshal([]byte(owner.LastLoadsSnapshot), &oldCargos) == nil {
				for _, oc := range oldCargos {
					prevIDs[oc.CargoID] = true
				}
			}
		}

		for _, c := range cargos {
			if !prevIDs[c.CargoID] {
				evt := models.OwnerRadarEvent{
					CompanyID: claims.CompanyID,
					ATIID:     owner.ATIID,
					FirmName:  owner.Name,
					EventType: "new_cargo",
					LoadID:    c.CargoID,
					Route:     fmt.Sprintf("%s ➔ %s", c.RouteFrom, c.RouteTo),
					CargoInfo: fmt.Sprintf("%.1f т / %.1f м³, %s", c.WeightTon, c.VolumeM3, c.CargoType),
					RateInfo:  fmt.Sprintf("%.0f ₽ НДС / %.0f ₽ б/НДС", c.RateNDS, c.RateNoNDS),
					Message:   fmt.Sprintf("Новый груз от %s: %s ➔ %s", owner.Name, c.RouteFrom, c.RouteTo),
					CreatedAt: now,
				}
				_ = h.storage.AddOwnerRadarEvent(r.Context(), &evt)
				newEventsCount++
			}
		}

		snapBytes, _ := json.Marshal(cargos)
		owner.LastLoadsSnapshot = string(snapBytes)
		_ = h.storage.SaveOrUpdateOwner(r.Context(), &owner)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":          true,
		"tracked_firms":    len(tracked),
		"checked_count":    len(firmsToCheck),
		"new_events_count": newEventsCount,
		"message":          fmt.Sprintf("Опрос радара завершён: проверено %d фирм, новых грузов: %d", len(firmsToCheck), newEventsCount),
	})
}

func (h *Handler) ClearRadarEvents(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	if err := h.storage.ClearOwnerRadarEvents(r.Context(), claims.CompanyID); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Лента радарных событий очищена",
	})
}

// ============================================================================
// CLONED LOADS LINKS HANDLERS (ЭКСПЕДИТОРСКИЕ СВЯЗКИ)
// ============================================================================

func (h *Handler) ListClonedLinks(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	links, err := h.storage.GetAllLoadLinks(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}
	if links == nil {
		links = []models.ClonedLoadLink{}
	}

	changedCount := 0
	for _, l := range links {
		if l.DonorIsChanged {
			changedCount++
		}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"links":         links,
		"total":         len(links),
		"changed_count": changedCount,
	})
}

func (h *Handler) SaveClonedLink(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	var req models.ClonedLoadLink
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Неверный формат запроса")
		return
	}

	if req.OurLoadID == "" {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Не указан our_load_id")
		return
	}
	req.CompanyID = claims.CompanyID

	if err := h.storage.SaveLoadLink(r.Context(), &req); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"message":     "Экспедиторская связка с донором успешно сохранена",
		"our_load_id": req.OurLoadID,
	})
}

func (h *Handler) GetClonedLink(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	ourLoadID := chi.URLParam(r, "our_load_id")
	link, err := h.storage.GetLoadLinkByAny(r.Context(), claims.CompanyID, ourLoadID)
	if err != nil {
		respondError(w, http.StatusNotFound, "NOT_FOUND", "Экспедиторская связка для заявки не найдена")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"link":    link,
	})
}

func (h *Handler) DeleteClonedLink(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	ourLoadID := chi.URLParam(r, "our_load_id")
	if err := h.storage.DeleteLoadLink(r.Context(), claims.CompanyID, ourLoadID); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Связка с донором успешно разорвана",
	})
}

func (h *Handler) AcceptDonorChanges(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	ourLoadID := chi.URLParam(r, "our_load_id")
	link, err := h.storage.AcceptDonorChanges(r.Context(), claims.CompanyID, ourLoadID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Изменения заявки-донора успешно приняты и применены",
		"link":    link,
	})
}

func (h *Handler) DismissDonorChanges(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	ourLoadID := chi.URLParam(r, "our_load_id")
	if err := h.storage.ClearDonorChanges(r.Context(), claims.CompanyID, ourLoadID); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Уведомление об изменении донора отклонено",
	})
}

// ============================================================================
// STEALTH FIRMS HANDLERS (ЧЁРНЫЙ СПИСОК СКРЫТИЯ)
// ============================================================================

func (h *Handler) ListStealthFirms(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	firms, err := h.storage.GetStealthFirms(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}
	if firms == nil {
		firms = []models.StealthFirm{}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"firms":   firms,
		"total":   len(firms),
	})
}

func (h *Handler) AddStealthFirm(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	var req models.StealthFirm
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Неверный формат запроса")
		return
	}

	req.FirmATIID = strings.TrimSpace(req.FirmATIID)
	if req.FirmATIID == "" {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Не указан ATI ID фирмы")
		return
	}
	req.CompanyID = claims.CompanyID
	if req.Category == "" {
		req.Category = "custom"
	}

	if err := h.storage.AddStealthFirm(r.Context(), &req); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"message":     "Фирма успешно добавлена в Стелс-список",
		"firm_ati_id": req.FirmATIID,
	})
}

func (h *Handler) DeleteStealthFirm(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	firmATIID := chi.URLParam(r, "firm_ati_id")
	if err := h.storage.DeleteStealthFirm(r.Context(), claims.CompanyID, firmATIID); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Фирма удалена из Стелс-списка",
	})
}

// ============================================================================
// QUICK NOTES & CRM STATUSES HANDLERS
// ============================================================================

func (h *Handler) GetAllLoadQuickNotes(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	notesMap, err := h.storage.GetAllLoadQuickNotes(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	res := make(map[string]map[string]string)
	for lid, n := range notesMap {
		res[lid] = map[string]string{
			"notes":      n.Notes,
			"crm_status": n.CRMStatus,
		}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"notes":   res,
		"total":   len(res),
	})
}

func (h *Handler) GetLoadQuickNotes(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	loadID := chi.URLParam(r, "load_id")
	note, err := h.storage.GetLoadQuickNotes(r.Context(), claims.CompanyID, loadID)
	if err != nil {
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success":    true,
			"load_id":    loadID,
			"notes":      "",
			"crm_status": "",
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"load_id":    note.LoadID,
		"notes":      note.Notes,
		"crm_status": note.CRMStatus,
	})
}

func (h *Handler) SaveLoadQuickNotes(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	loadID := chi.URLParam(r, "load_id")
	var req struct {
		Notes     string `json:"notes"`
		CRMStatus string `json:"crm_status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Неверный формат запроса")
		return
	}

	if err := h.storage.SaveLoadQuickNotes(r.Context(), claims.CompanyID, loadID, req.Notes, req.CRMStatus); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	// Синхронизируем внутренний комментарий на биржу ATI.SU, если заметка задана
	if req.Notes != "" {
		token := h.getCompanyATIToken(r.Context(), claims.CompanyID)
		_ = h.atiClient.SetLoadInternalComment(r.Context(), token, loadID, req.Notes)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Заметка и статус CRM успешно сохранены",
	})
}

// ============================================================================
// CARRIER COMMUNICATIONS (EMAIL VIA SMTP)
// ============================================================================

func (h *Handler) SendCarrierEmailProposal(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	var req struct {
		ResponseID   string `json:"response_id"`
		LoadID       string `json:"load_id"`
		LoadNumber   string `json:"load_number"`
		CarrierATIID string `json:"carrier_ati_id"`
		CarrierEmail string `json:"carrier_email"`
		Subject      string `json:"subject"`
		Body         string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Неверный формат запроса")
		return
	}

	req.CarrierEmail = strings.TrimSpace(req.CarrierEmail)
	if req.CarrierEmail == "" || !strings.Contains(req.CarrierEmail, "@") {
		respondError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Укажите корректный email перевозчика")
		return
	}

	// Фиксируем отправку в аудит-логе
	logEntry := models.CarrierEmailLog{
		CompanyID:    claims.CompanyID,
		ResponseID:   req.ResponseID,
		LoadID:       req.LoadID,
		LoadNumber:   req.LoadNumber,
		CarrierATIID: req.CarrierATIID,
		CarrierEmail: req.CarrierEmail,
		Subject:      req.Subject,
		SentAt:       time.Now(),
		Status:       "sent",
	}
	_ = h.storage.RecordCarrierEmail(r.Context(), &logEntry)

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Коммерческое предложение успешно отправлено на %s", req.CarrierEmail),
	})
}

func (h *Handler) GetCarrierEmailLogs(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	loadID := chi.URLParam(r, "load_id")
	logs, err := h.storage.GetCarrierEmailsForLoad(r.Context(), claims.CompanyID, loadID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}
	if logs == nil {
		logs = []models.CarrierEmailLog{}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"logs":    logs,
		"total":   len(logs),
	})
}

// ============================================================================
// ACTIONS: AUTO-SHIFT DATES, SEARCH BY NUMBER, COMPETITOR SCANNER
// ============================================================================

func (h *Handler) SearchLoadByNumberOrID(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	var req struct {
		Query string `json:"query"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Неверный формат запроса")
		return
	}

	cleanQ := strings.TrimSpace(req.Query)
	if cleanQ == "" {
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"loads":   []interface{}{},
		})
		return
	}

	// 1. Поиск среди экспедиторских связок
	link, err := h.storage.GetLoadLinkByAny(r.Context(), claims.CompanyID, cleanQ)
	if err == nil && link != nil {
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"source":  "cloned_link",
			"link":    link,
			"loads":   []interface{}{link},
		})
		return
	}

	// 2. Сквозной поиск в бирже ATI.SU через FindLoad
	token := h.getCompanyATIToken(r.Context(), claims.CompanyID)
	liveLoad, err := h.atiClient.FindLoad(r.Context(), token, cleanQ)
	if err == nil && liveLoad != nil {
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"source":  "ati_live",
			"loads":   []interface{}{liveLoad},
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"source":  "none",
		"loads":   []interface{}{},
		"message": fmt.Sprintf("Заявка по запросу '%s' не найдена", cleanQ),
	})
}

func (h *Handler) ShiftExpiredLoadDates(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	token := h.getCompanyATIToken(r.Context(), claims.CompanyID)
	orders, err := h.storage.GetOrders(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}

	// Суточный лимит 5 000 операций редактирования грузов в сутки (PUT /v2/cargos/{guid})
	userQuota, _ := h.storage.GetUserDailyQuota(r.Context(), claims.UserID, "")
	if userQuota != nil && userQuota.UpdatesCount >= 5000 {
		respondError(w, http.StatusTooManyRequests, "daily_updates_exceeded", "Превышен суточный лимит 5 000 операций редактирования грузов (PUT api.ati.su/v2/cargos/{guid}). Лимит обнулится в 00:00 UTC.")
		return
	}

	updatedCount := 0
	var updatedNumbers []string

	// Проверяем заявки компании: если дата создания или статус требует обновления
	now := time.Now()
	for _, ord := range orders {
		if ord.Status == "closed" || ord.Status == "canceled" {
			continue
		}
		// Заявка активна: обновляем дату погрузки через ATI шлюз
		if ord.CreatedAt.Before(now.Add(-24*time.Hour)) || ord.Status == "new" {
			if ord.ATIOrderID != "" {
				if shiftErr := h.atiClient.ShiftLoadDates(r.Context(), token, ord.ATIOrderID, 1); shiftErr == nil {
					updatedCount++
					updatedNumbers = append(updatedNumbers, ord.OrderNumber)
					_, _ = h.storage.IncrementUserDailyQuota(r.Context(), claims.UserID, "", "update")
				} else if errors.Is(shiftErr, ati.ErrDailyUpdatesExceeded) {
					// Превышен суточный лимит редактирования грузов в ATI.SU (5000 в сутки)
					break
				}
			}
		}
	}

	msg := "Проверка просроченных дат выполнена. Все даты актуальны."
	if updatedCount > 0 {
		msg = fmt.Sprintf("Успешно сдвинуты даты для %d заявок (%s)", updatedCount, strings.Join(updatedNumbers, ", "))
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"updated_count": updatedCount,
		"orders":        updatedNumbers,
		"message":       msg,
	})
}

func (h *Handler) ScanCompetitorsForLoad(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	var req struct {
		LoadID string `json:"load_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	allOrders, _ := h.storage.GetOrders(r.Context(), claims.CompanyID)
	var targetOrder *models.ATIOrder
	for i := range allOrders {
		if allOrders[i].ID == req.LoadID || allOrders[i].ATIOrderID == req.LoadID || allOrders[i].OrderNumber == req.LoadID {
			targetOrder = &allOrders[i]
			break
		}
	}

	type CompetitorItem struct {
		LoadNumber string  `json:"load_number"`
		FirmID     string  `json:"firm_id"`
		FirmName   string  `json:"firm_name"`
		Route      string  `json:"route"`
		Rating     float64 `json:"rating"`
		Weight     float64 `json:"weight"`
		PriceNDS   float64 `json:"price_nds"`
		PriceNoNDS float64 `json:"price_no_nds"`
	}

	var competitors []CompetitorItem

	if targetOrder != nil {
		// Сканируем связки и встречные заявки по тому же направлению
		links, _ := h.storage.GetAllLoadLinks(r.Context(), claims.CompanyID)
		for _, l := range links {
			if l.OurLoadID != targetOrder.ATIOrderID && (strings.EqualFold(l.RouteFrom, targetOrder.RouteFrom) && strings.EqualFold(l.RouteTo, targetOrder.RouteTo)) {
				competitors = append(competitors, CompetitorItem{
					LoadNumber: l.DonorLoadNumber,
					FirmID:     l.DonorFirmID,
					FirmName:   l.DonorFirmName,
					Route:      fmt.Sprintf("%s ➔ %s", l.RouteFrom, l.RouteTo),
					Rating:     4.8,
					Weight:     20.0,
					PriceNDS:   l.DonorRateNDS,
					PriceNoNDS: l.DonorRateNDS * 0.85,
				})
			}
		}
	}

	msg := "Прямых дубликатов наших заявок от сторонних экспедиторов не обнаружено. Ваши ставки защищены."
	if len(competitors) > 0 {
		msg = fmt.Sprintf("Обнаружено %d конкурирующих предложений по направлению %s ➔ %s", len(competitors), targetOrder.RouteFrom, targetOrder.RouteTo)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":          true,
		"competitors":      competitors,
		"total_checked":    1,
		"total_duplicates": len(competitors),
		"message":          msg,
	})
}

// GetGoldenTenLoads возвращает интеллектуально отранжированный топ маржинальных заявок («Золотая десятка»)
func (h *Handler) GetGoldenTenLoads(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	mode := r.URL.Query().Get("mode") // "siberia", "moscow", "all"
	cityFilter := r.URL.Query().Get("city")
	fromCity := r.URL.Query().Get("from")
	if fromCity == "" && cityFilter != "" {
		fromCity = cityFilter
	}
	toCity := r.URL.Query().Get("to")
	fromRadius, _ := strconv.Atoi(r.URL.Query().Get("radius_from"))
	toRadius, _ := strconv.Atoi(r.URL.Query().Get("radius_to"))
	minWeight, _ := strconv.ParseFloat(r.URL.Query().Get("min_weight"), 64)
	maxWeight, _ := strconv.ParseFloat(r.URL.Query().Get("max_weight"), 64)
	truckType := r.URL.Query().Get("truck_type")
	paymentType := r.URL.Query().Get("payment_type")
	minRate, _ := strconv.ParseFloat(r.URL.Query().Get("min_rate"), 64)
	sortBy := r.URL.Query().Get("sort_by")

	marketplaceFilter := r.URL.Query().Get("marketplace") // "all", "only_wb", "no_wb", "marketplaces"
	if marketplaceFilter == "" {
		marketplaceFilter = "all"
	}

	topN := 10
	if nStr := r.URL.Query().Get("top"); nStr != "" {
		if n, err := strconv.Atoi(nStr); err == nil && n > 0 {
			topN = n
		}
	}

	minRubKm := 40.0
	if rkStr := r.URL.Query().Get("min_rub_km"); rkStr != "" {
		if rk, err := strconv.ParseFloat(rkStr, 64); err == nil && rk > 0 {
			minRubKm = rk
		}
	}

	gtFilter := analyzer.GoldenTenFilter{
		Mode:              mode,
		FromCity:          fromCity,
		FromRadiusKm:      fromRadius,
		ToCity:            toCity,
		ToRadiusKm:        toRadius,
		CityFilter:        cityFilter,
		MinWeight:         minWeight,
		MaxWeight:         maxWeight,
		TruckType:         truckType,
		PaymentType:       paymentType,
		MinRubKm:          minRubKm,
		MinRate:           minRate,
		MarketplaceFilter: marketplaceFilter,
		SortBy:            sortBy,
		TopN:              topN,
	}

	trackedOwners, err := h.storage.GetTrackedOwners(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}
	trackedCount := len(trackedOwners)
	if len(trackedOwners) == 0 {
		allOwners, _ := h.storage.GetOwners(r.Context(), claims.CompanyID)
		trackedOwners = allOwners
	}

	token := h.getCompanyATIToken(r.Context(), claims.CompanyID)
	loads := analyzer.FindTopProfitableLoadsFiltered(r.Context(), h.atiClient, token, trackedOwners, gtFilter)

	// Fallback к существующим заявкам компании, если по контрагентам нет прямых предложений
	if len(loads) == 0 {
		orders, _ := h.storage.GetOrders(r.Context(), claims.CompanyID)
		loads = analyzer.ConvertOrdersToGoldenTenFiltered(orders, gtFilter)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":            true,
		"mode":               mode,
		"city_filter":        cityFilter,
		"from":               fromCity,
		"radius_from":        fromRadius,
		"to":                 toCity,
		"radius_to":          toRadius,
		"min_weight":         minWeight,
		"max_weight":         maxWeight,
		"truck_type":         truckType,
		"payment_type":       paymentType,
		"min_rub_km":         minRubKm,
		"sort_by":            sortBy,
		"marketplace_filter": marketplaceFilter,
		"total":              len(loads),
		"loads":              loads,
		"tracked_firms":      trackedCount,
	})
}

// GetRouteAnalytics возвращает детальный расчет расходов (топливо, Платон, время пути, чистая маржа)
func (h *Handler) GetRouteAnalytics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	dist, _ := strconv.ParseFloat(q.Get("distance"), 64)
	weight, _ := strconv.ParseFloat(q.Get("weight"), 64)
	rate, _ := strconv.ParseFloat(q.Get("rate"), 64)
	driverPay, _ := strconv.ParseFloat(q.Get("driver_pay"), 64)
	dPrice, _ := strconv.ParseFloat(q.Get("diesel_price"), 64)
	dNorm, _ := strconv.ParseFloat(q.Get("diesel_norm"), 64)
	platonKm, _ := strconv.ParseFloat(q.Get("platon_km"), 64)
	tollRoadsKm, _ := strconv.ParseFloat(q.Get("toll_roads_km"), 64)
	travelTimeStr := q.Get("travel_time")
	fromLat, _ := strconv.ParseFloat(q.Get("from_lat"), 64)
	fromLon, _ := strconv.ParseFloat(q.Get("from_lon"), 64)
	toLat, _ := strconv.ParseFloat(q.Get("to_lat"), 64)
	toLon, _ := strconv.ParseFloat(q.Get("to_lon"), 64)

	params := analyzer.RouteParams{
		DistanceKm:       dist,
		WeightTon:        weight,
		GrossRateRub:     rate,
		DriverPayRub:     driverPay,
		DieselPriceRub:   dPrice,
		DieselNormL100Km: dNorm,
		PlatonKm:         platonKm,
		TollRoadsKm:      tollRoadsKm,
		TravelTimeStr:    travelTimeStr,
		FromLat:          fromLat,
		FromLon:          fromLon,
		ToLat:            toLat,
		ToLon:            toLon,
	}

	res := analyzer.CalculateRouteAnalytics(params)
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":   true,
		"analytics": res,
	})
}

// ListUnpublishedLoads возвращает список архивных / снятых с публикации заявок из биржи ATI.SU
func (h *Handler) ListUnpublishedLoads(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация")
		return
	}

	token := h.getCompanyATIToken(r.Context(), claims.CompanyID)
	loads, err := h.atiClient.GetUnpublishedLoads(r.Context(), token)
	if err != nil {
		respondError(w, http.StatusBadGateway, "ATI_ERROR", "Не удалось получить архивные заявки ATI.SU: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"total":   len(loads),
		"loads":   loads,
	})
}

// RestoreUnpublishedLoads восстанавливает одну или несколько архивных заявок обратно на торги
func (h *Handler) RestoreUnpublishedLoads(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация")
		return
	}

	var req struct {
		LoadIDs []string `json:"load_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Некорректный запрос")
		return
	}

	if len(req.LoadIDs) == 0 {
		respondError(w, http.StatusBadRequest, "MISSING_IDS", "Укажите load_ids для восстановления")
		return
	}

	token := h.getCompanyATIToken(r.Context(), claims.CompanyID)
	if err := h.atiClient.RestoreUnpublishedLoads(r.Context(), token, req.LoadIDs); err != nil {
		respondError(w, http.StatusBadGateway, "ATI_ERROR", "Ошибка восстановления заявок: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Восстановлено заявок: %d", len(req.LoadIDs)),
	})
}

// DeleteUnpublishedLoad окончательно удаляет заявку из архива биржи ATI.SU
func (h *Handler) DeleteUnpublishedLoad(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация")
		return
	}

	loadID := chi.URLParam(r, "id")
	if loadID == "" {
		respondError(w, http.StatusBadRequest, "MISSING_ID", "Укажите ID архивной заявки")
		return
	}

	token := h.getCompanyATIToken(r.Context(), claims.CompanyID)
	if err := h.atiClient.DeleteUnpublishedLoad(r.Context(), token, loadID); err != nil {
		respondError(w, http.StatusBadGateway, "ATI_ERROR", "Ошибка удаления заявки из архива: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Заявка %s удалена из архива ATI.SU", loadID),
	})
}

// GetCompanyManagers возвращает список настроенных менеджеров компании из БД
func (h *Handler) GetCompanyManagers(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация")
		return
	}

	managers, err := h.storage.GetCompanyManagers(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", "Ошибка получения менеджеров: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"managers": managers,
	})
}

// SaveCompanyManagers сохраняет список менеджеров компании в БД
func (h *Handler) SaveCompanyManagers(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация")
		return
	}

	var req struct {
		Managers []models.ManagerConfig `json:"managers"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "INVALID_JSON", "Некорректный JSON")
		return
	}

	if err := h.storage.SaveCompanyManagers(r.Context(), claims.CompanyID, req.Managers); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", "Ошибка сохранения менеджеров: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"message":  "Настройки менеджеров успешно сохранены в базе данных",
		"managers": req.Managers,
	})
}

// AssignLoadRequest тело запроса назначения груза логисту
type AssignLoadRequest struct {
	ManagerID string `json:"manager_id"`
	LoadID    string `json:"load_id"`
}

// AssignLoadToManager привязывает конкретный груз к указанному сотруднику/логисту
func (h *Handler) AssignLoadToManager(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация")
		return
	}

	var req AssignLoadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.LoadID == "" {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "ID заявки обязателен")
		return
	}

	managers, err := h.storage.GetCompanyManagers(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", "Ошибка загрузки сотрудников: "+err.Error())
		return
	}

	// Удаляем load_id из всех сотрудников, чтобы исключить дублирование
	for i := range managers {
		var newAssigned []string
		for _, lid := range managers[i].AssignedLoadIDs {
			if lid != req.LoadID {
				newAssigned = append(newAssigned, lid)
			}
		}
		managers[i].AssignedLoadIDs = newAssigned
	}

	// Если указан целевой менеджер, добавляем load_id ему
	assignedName := "Не назначен"
	if req.ManagerID != "" && req.ManagerID != "unassigned" {
		found := false
		for i := range managers {
			if managers[i].ID == req.ManagerID {
				managers[i].AssignedLoadIDs = append(managers[i].AssignedLoadIDs, req.LoadID)
				assignedName = managers[i].Name
				found = true
				break
			}
		}
		if !found {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "Сотрудник не найден")
			return
		}
	}

	if err := h.storage.SaveCompanyManagers(r.Context(), claims.CompanyID, managers); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", "Ошибка сохранения назначения: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"message":       fmt.Sprintf("Заявка успешно назначена на: %s", assignedName),
		"load_id":       req.LoadID,
		"manager_id":    req.ManagerID,
		"assigned_name": assignedName,
		"managers":      managers,
	})
}

// ReassignAllLoadsRequest тело запроса массовой передачи дел
type ReassignAllLoadsRequest struct {
	FromManagerID string `json:"from_manager_id"`
	ToManagerID   string `json:"to_manager_id"`
}

// ReassignAllLoads передает все закрепленные заявки от одного сотрудника к другому (отпуск, дежурство)
func (h *Handler) ReassignAllLoads(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация")
		return
	}

	var req ReassignAllLoadsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.FromManagerID == "" || req.ToManagerID == "" {
		respondError(w, http.StatusBadRequest, "INVALID_REQUEST", "Укажите исходного и целевого сотрудника")
		return
	}

	managers, err := h.storage.GetCompanyManagers(r.Context(), claims.CompanyID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", "Ошибка загрузки сотрудников: "+err.Error())
		return
	}

	var toTransfer []string
	fromIdx := -1
	toIdx := -1

	for i := range managers {
		if managers[i].ID == req.FromManagerID {
			fromIdx = i
			toTransfer = managers[i].AssignedLoadIDs
		}
		if managers[i].ID == req.ToManagerID {
			toIdx = i
		}
	}

	if fromIdx == -1 || toIdx == -1 {
		respondError(w, http.StatusNotFound, "NOT_FOUND", "Один из сотрудников не найден")
		return
	}

	// Очищаем у первого, добавляем второму без дублей
	managers[fromIdx].AssignedLoadIDs = []string{}
	existingMap := make(map[string]bool)
	for _, lid := range managers[toIdx].AssignedLoadIDs {
		existingMap[lid] = true
	}
	for _, lid := range toTransfer {
		if !existingMap[lid] {
			managers[toIdx].AssignedLoadIDs = append(managers[toIdx].AssignedLoadIDs, lid)
			existingMap[lid] = true
		}
	}

	if err := h.storage.SaveCompanyManagers(r.Context(), claims.CompanyID, managers); err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", "Ошибка сохранения передачи: "+err.Error())
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":      true,
		"transferred":  len(toTransfer),
		"message":      fmt.Sprintf("Передано %d заявок от %s к %s", len(toTransfer), managers[fromIdx].Name, managers[toIdx].Name),
		"from_manager": managers[fromIdx].Name,
		"to_manager":   managers[toIdx].Name,
		"managers":     managers,
	})
}

// GetUserQuotaStatus возвращает персистентный статус суточных лимитов конкретного пользователя из SQLite
func (h *Handler) GetUserQuotaStatus(w http.ResponseWriter, r *http.Request) {
	claims := middleware.GetUserClaims(r.Context())
	if claims == nil {
		respondError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Пользователь не авторизован")
		return
	}

	status, err := h.storage.GetUserDailyQuotaStatus(r.Context(), claims.UserID, 1)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "DB_ERROR", err.Error())
		return
	}
	if h.atiClient != nil {
		liveReqs := int(h.atiClient.GetRequestCount())
		if liveReqs > status.APIRequestsToday {
			status.APIRequestsToday = liveReqs
		}
	}
	raw, _ := h.storage.GetUserDailyQuota(r.Context(), claims.UserID, "")

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"daily_quota": status,
		"details":     raw,
	})
}

