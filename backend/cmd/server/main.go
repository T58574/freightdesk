package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"doclogista/backend/internal/api"
	"doclogista/backend/internal/ati"
	"doclogista/backend/internal/config"
	"doclogista/backend/internal/crypto"
	"doclogista/backend/internal/db"
	"doclogista/backend/internal/generator"
	appLogger "doclogista/backend/internal/logger"
	"doclogista/backend/internal/storage"
)

func main() {
	// Инициализация централизованного логгера (backend.log, frontend.log, combined.log, app.json.log)
	appLogger.InitLogger("logs")
	defer appLogger.Get().Close()

	appLogger.Info(appLogger.SubsystemCore, "DocLogista API starting up...")

	// 1. Загрузка конфигурации
	cfg := config.LoadConfig()
	appLogger.Info(appLogger.SubsystemCore, "Config loaded. Driver: %s, Port: %s, Env: %s", cfg.DBDriver, cfg.Port, cfg.Environment)

	// 2. Инициализация криптографического сервиса AES-256-GCM (152-ФЗ)
	cryptoService, err := crypto.NewCipherService(cfg.AESKey)
	if err != nil {
		appLogger.Error(appLogger.SubsystemCrypto, "Failed to initialize AES cipher service: %v", err)
		log.Fatalf("[Crypto Error] Failed to initialize AES cipher service: %v\n", err)
	}

	// 3. Инициализация файлового хранилища
	storageProvider, err := storage.NewLocalStorage(cfg.StorageDir)
	if err != nil {
		appLogger.Error(appLogger.SubsystemCore, "Failed to initialize storage provider: %v", err)
		log.Fatalf("[Storage Error] Failed to initialize storage provider: %v\n", err)
	}

	// 4. Подключение к базе данных (SQLite: doclogista.db)
	dbStorage, err := db.NewStorage(cfg)
	if err != nil {
		appLogger.Error(appLogger.SubsystemDB, "Failed to initialize database: %v", err)
		log.Fatalf("[DB Error] Failed to initialize database: %v\n", err)
	}
	defer func() {
		if err := dbStorage.Close(); err != nil {
			appLogger.Error(appLogger.SubsystemDB, "Error closing storage: %v", err)
		}
	}()

	// 5. Инициализация реального боевого клиента биржи ATI.SU и фонового радара
	var atiClient ati.ATIClient = ati.NewClient()
	radarService := ati.NewDualRadarService(atiClient)

	// Фоновый автозапуск DualRadarService для компаний с активными токенами ATI.SU и прогрев справочника городов
	go func() {
		time.Sleep(500 * time.Millisecond)
		bgCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		// Прогреваем справочник городов (160 460 записей) в памяти
		if count, err := ati.InitCitiesCache("assets/cities_cache.json"); err == nil && count > 0 {
			appLogger.Info(appLogger.SubsystemCore, "Loaded %d cities into ATI fast resolver memory cache", count)
		}
		go func() {
			_, _ = dbStorage.InitCitiesCache(context.Background(), "assets/cities_cache.json")
		}()

		// Автозапуск радара для всех компаний с включенным мониторингом
		activeCreds, err := dbStorage.GetAllActiveATICredentials(bgCtx)
		if err == nil && len(activeCreds) > 0 {
			for _, cr := range activeCreds {
				tokenStr := "mock-token"
				if len(cr.EncryptedToken) > 0 {
					dec, err := cryptoService.Decrypt(cr.EncryptedToken)
					if err == nil && len(dec) > 0 {
						tokenStr = string(dec)
					}
				}
				appLogger.Info(appLogger.SubsystemRadar, "Autostarting dual radar for company %s (ATI ID: %s)", cr.CompanyID, cr.ATIID)
				radarService.StartRadar(cr.CompanyID, tokenStr, 60*time.Second, 3*time.Minute)
			}
		}
	}()

	// 6. Инициализация генератора документов
	generatorClient := generator.NewHTTPClient("http://127.0.0.1:8081")

	// 7. Инициализация маршрутизатора Chi
	router := api.SetupRouter(cfg, dbStorage, storageProvider, cryptoService, atiClient, radarService, generatorClient)

	// 8. Запуск HTTP-сервера с надежными таймаутами для тяжелых запросов и OCR (60с)
	addr := fmt.Sprintf(":%s", cfg.Port)
	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Канал для перехвата сигналов ОС (Graceful Shutdown)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		appLogger.Info(appLogger.SubsystemCore, "HTTP Server listening on http://localhost:%s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Error(appLogger.SubsystemCore, "Server Listen error: %v", err)
			log.Fatalf("[Server Error] Listen error: %v\n", err)
		}
	}()

	<-stop
	appLogger.Info(appLogger.SubsystemCore, "Server shutting down gracefully...")

	// Останавливаем фоновые горутины радаров
	radarService.StopAll()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		appLogger.Error(appLogger.SubsystemCore, "Server forced to shutdown: %v", err)
		log.Fatalf("[Server Error] Server forced to shutdown: %v\n", err)
	}

	appLogger.Info(appLogger.SubsystemCore, "Server stopped.")
}
