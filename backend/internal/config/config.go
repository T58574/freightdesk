package config

import (
	"os"
	"strconv"
)

// Config содержит конфигурацию приложения
type Config struct {
	Port                string
	DBDriver            string // Всегда "sqlite"
	DBDSN               string // Путь к файлу sqlite (по умолчанию "doclogista.db")
	JWTSecret           string
	AESKey              string // 32 байта для AES-256-GCM
	Environment         string
	SingleActiveSession bool
	StorageDir          string
}

// LoadConfig загружает параметры из переменных окружения или использует дефолты
func LoadConfig() *Config {
	port := getEnv("PORT", "8080")
	dbDriver := "sqlite"
	dbDSN := getEnv("DB_DSN", "doclogista.db")
	jwtSecret := getEnv("JWT_SECRET", "doclogista_dev_jwt_secret_key_super_secure_32b")
	aesKey := getEnv("AES_KEY", "doclogista_32byte_aes_gcm_secret!") // 32 байта
	env := getEnv("ENVIRONMENT", "development")
	singleSession, _ := strconv.ParseBool(getEnv("SINGLE_ACTIVE_SESSION", "true"))
	storageDir := getEnv("STORAGE_DIR", "storage")

	return &Config{
		Port:                port,
		DBDriver:            dbDriver,
		DBDSN:               dbDSN,
		JWTSecret:           jwtSecret,
		AESKey:              aesKey,
		Environment:         env,
		SingleActiveSession: singleSession,
		StorageDir:          storageDir,
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
