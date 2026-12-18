package auth

import (
	"errors"
	"time"

	"doclogista/backend/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidToken = errors.New("invalid or expired token")
)

// Claims расширенные клеймы JWT с поддержкой Single Active Session
type Claims struct {
	UserID       string          `json:"user_id"`
	CompanyID    string          `json:"company_id"`
	Email        string          `json:"email"`
	Role         models.UserRole `json:"role"`
	SessionToken string          `json:"session_token"`
	jwt.RegisteredClaims
}

// HashPassword хеширует пароль через bcrypt
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CheckPassword проверяет совпадение пароля с хешем
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateNewSessionToken генерирует уникальный токен активной сессии
func GenerateNewSessionToken() string {
	return uuid.New().String()
}

// GenerateJWT выпускает JWT токен для пользователя
func GenerateJWT(user *models.User, sessionToken, secretKey string, duration time.Duration) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:       user.ID,
		CompanyID:    user.CompanyID,
		Email:        user.Email,
		Role:         user.Role,
		SessionToken: sessionToken,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "DocLogista-Core",
			Subject:   user.ID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secretKey))
}

// ValidateJWT валидирует токен и возвращает клеймы
func ValidateJWT(tokenString, secretKey string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(secretKey), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
