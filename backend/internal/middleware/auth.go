package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"doclogista/backend/internal/auth"
	"doclogista/backend/internal/config"
	"doclogista/backend/internal/db"
)

type contextKey string

const UserClaimsKey contextKey = "user_claims"

// AuthMiddleware проверяет валидность JWT и следит за Single Active Session
func AuthMiddleware(cfg *config.Config, storage db.Storage) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			var tokenStr string
			if authHeader != "" {
				parts := strings.Split(authHeader, " ")
				if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
					tokenStr = parts[1]
				} else {
					respondJSONError(w, http.StatusUnauthorized, "invalid_auth_header", "Неверный формат заголовка Authorization")
					return
				}
			} else {
				// Разрешаем токен из query параметра (для безопасного скачивания файлов и предпросмотра)
				tokenStr = r.URL.Query().Get("token")
			}

			if tokenStr == "" {
				respondJSONError(w, http.StatusUnauthorized, "missing_auth_header", "Требуется авторизация")
				return
			}
			claims, err := auth.ValidateJWT(tokenStr, cfg.JWTSecret)
			if err != nil {
				respondJSONError(w, http.StatusUnauthorized, "invalid_token", "Токен недействителен или срок его действия истек")
				return
			}

			// Single Active Session Verification (Защита от шеринга аккаунта)
			if cfg.SingleActiveSession {
				user, err := storage.GetUserByID(r.Context(), claims.UserID)
				if err != nil || user == nil {
					respondJSONError(w, http.StatusUnauthorized, "user_not_found", "Пользователь не найден")
					return
				}

				// Если сессионный токен в БД не совпадает с токеном из JWT (кто-то зашел с другого ПК)
				if user.SessionToken != "" && user.SessionToken != claims.SessionToken {
					respondJSONError(w, http.StatusUnauthorized, "session_terminated", "Выполнен вход с другого устройства. Данная сессия аннулирована.")
					return
				}
			}

			ctx := context.WithValue(r.Context(), UserClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserClaims извлекает клеймы авторизованного пользователя из контекста
func GetUserClaims(ctx context.Context) *auth.Claims {
	claims, ok := ctx.Value(UserClaimsKey).(*auth.Claims)
	if !ok {
		return nil
	}
	return claims
}

func respondJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   code,
		"message": message,
	})
}
