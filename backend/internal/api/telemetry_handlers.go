package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	appLogger "doclogista/backend/internal/logger"
)

type ClientLogPayload struct {
	Level      string                 `json:"level"`
	Component  string                 `json:"component"`
	Message    string                 `json:"message"`
	URL        string                 `json:"url"`
	StackTrace string                 `json:"stack,omitempty"`
	Details    map[string]interface{} `json:"details,omitempty"`
}

// IngestClientLog принимает логи и ошибки от браузерного фронтенда (React)
func (h *Handler) IngestClientLog(w http.ResponseWriter, r *http.Request) {
	var payload ClientLogPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_json", "Некорректный JSON лога")
		return
	}

	level := appLogger.LevelInfo
	switch strings.ToUpper(payload.Level) {
	case "ERROR":
		level = appLogger.LevelError
	case "WARN", "WARNING":
		level = appLogger.LevelWarn
	case "DEBUG":
		level = appLogger.LevelDebug
	}

	comp := payload.Component
	if comp == "" {
		comp = "ClientApp"
	}

	msg := fmt.Sprintf("[%s] %s (url: %s, ip: %s)", comp, payload.Message, payload.URL, r.RemoteAddr)
	if payload.StackTrace != "" {
		msg += fmt.Sprintf(" | stack: %s", payload.StackTrace)
	}

	fields := map[string]interface{}{
		"component":   payload.Component,
		"url":         payload.URL,
		"remote_ip":   r.RemoteAddr,
		"details":     payload.Details,
		"stack_trace": payload.StackTrace,
	}

	appLogger.LogWithFields(appLogger.SubsystemFrontend, level, msg, fields)

	respondJSON(w, http.StatusOK, map[string]bool{"logged": true})
}
