package api

import (
	"doclogista/backend/internal/ati"
	"doclogista/backend/internal/config"
	"doclogista/backend/internal/crypto"
	"doclogista/backend/internal/db"
	"doclogista/backend/internal/generator"
	appMiddleware "doclogista/backend/internal/middleware"
	"doclogista/backend/internal/static"
	"doclogista/backend/internal/storage"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// SetupRouter настраивает маршруты Chi и цепочку middleware
func SetupRouter(
	cfg *config.Config,
	dbStorage db.Storage,
	storageProvider storage.StorageProvider,
	cryptoService *crypto.CipherService,
	atiClient ati.ATIClient,
	radarService *ati.DualRadarService,
	gen generator.Generator,
) *chi.Mux {
	r := chi.NewRouter()

	// Базовые middleware
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(appMiddleware.HTTPStructuredLogger())
	r.Use(middleware.Recoverer)

	// Настройка CORS (разрешаем работу локального Vite SPA http://localhost:5173 и production доменов)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000", "http://127.0.0.1:5173"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-Request-ID"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	h := NewHandler(cfg, dbStorage, storageProvider, cryptoService, atiClient, radarService, gen)

	// Публичные эндпоинты
	r.Get("/api/v1/health", h.HealthCheck)
	r.Post("/api/v1/auth/register", h.Register)
	r.Post("/api/v1/auth/login", h.Login)
	r.Post("/api/v1/telemetry/log", h.IngestClientLog)

	// Защищенные эндпоинты (JWT + Single Active Session)
	r.Group(func(protected chi.Router) {
		protected.Use(appMiddleware.AuthMiddleware(cfg, dbStorage))

		protected.Post("/api/v1/auth/logout", h.Logout)
		protected.Get("/api/v1/auth/me", h.GetMe)

		// Drivers
		protected.Route("/api/v1/drivers", func(dr chi.Router) {
			dr.Get("/", h.ListDrivers)
			dr.Post("/", h.CreateDriver)
			dr.Get("/{id}", h.GetDriver)
			dr.Put("/{id}", h.UpdateDriver)
			dr.Delete("/{id}", h.DeleteDriver)
		})

		// Vehicles
		protected.Route("/api/v1/vehicles", func(vr chi.Router) {
			vr.Get("/", h.ListVehicles)
			vr.Post("/", h.CreateVehicle)
			vr.Get("/{id}", h.GetVehicle)
			vr.Put("/{id}", h.UpdateVehicle)
			vr.Delete("/{id}", h.DeleteVehicle)
		})

		// Orders
		protected.Route("/api/v1/orders", func(or chi.Router) {
			or.Get("/", h.ListOrders)
			or.Post("/", h.CreateOrder)
			or.Get("/{id}", h.GetOrder)
			or.Put("/{id}/status", h.UpdateOrderStatus)
			or.Post("/{id}/assign", h.AssignDriverToOrder)
		})

		// Documents
		protected.Route("/api/v1/documents", func(dor chi.Router) {
			dor.Get("/", h.ListDocuments)
			dor.Post("/generate", h.GenerateDocument)
			dor.Get("/{id}", h.GetDocument)
			dor.Get("/{id}/download", h.DownloadDocumentFile)
		})

		// Uploads & Scans (с валидацией 25 МБ, magic bytes и изоляцией тенанта)
		protected.Route("/api/v1/uploads", func(ur chi.Router) {
			ur.Get("/", h.ListUploads)
			ur.Post("/scan", h.UploadScan)
			ur.Post("/facsimile", h.UploadFacsimile)
			ur.Get("/{id}", h.GetUploadFile)
		})

		// ATI.SU Integration & Stealth Cloning
		protected.Route("/api/v1/ati", func(ar chi.Router) {
			ar.Post("/clone", h.StealthCloneOrder)
			ar.Post("/radar/poll", h.PollRadarManual)
			ar.Get("/radar/status", h.GetRadarStatus)
			ar.Put("/radar/toggle", h.ToggleRadarPolling)
			ar.Get("/loads/{load_id}/responses", h.GetLoadResponses)
			ar.Get("/loads/{load_id}/counter-offers", h.GetLoadCounterOffers)
			ar.Get("/cities/lookup", h.LookupCities)
		})

		// DeskLogista: CRM & Expediter Terminal
		protected.Route("/api/v1/desk", func(dr chi.Router) {
			// Cargo Owners (Заказчики)
			dr.Route("/owners", func(ow chi.Router) {
				ow.Get("/", h.ListCargoOwners)
				ow.Post("/", h.SaveCargoOwner)
				ow.Get("/{ati_id}", h.GetCargoOwner)
				ow.Delete("/{ati_id}", h.DeleteCargoOwner)
				ow.Put("/{ati_id}/tracking", h.ToggleOwnerTracking)
				ow.Post("/{ati_id}/compare", h.CompareOwnerWithATI)
			})

			// Radar Events (Радар грузовладельцев)
			dr.Route("/radar", func(rr chi.Router) {
				rr.Get("/events", h.ListRadarEvents)
				rr.Post("/poll", h.PollOwnerRadarManual)
				rr.Delete("/events", h.ClearRadarEvents)
			})

			// Cloned Loads Links (Экспедиторские связки донор ➔ наш груз)
			dr.Route("/links", func(lr chi.Router) {
				lr.Get("/", h.ListClonedLinks)
				lr.Post("/", h.SaveClonedLink)
				lr.Get("/{our_load_id}", h.GetClonedLink)
				lr.Delete("/{our_load_id}", h.DeleteClonedLink)
				lr.Post("/{our_load_id}/accept", h.AcceptDonorChanges)
				lr.Post("/{our_load_id}/dismiss", h.DismissDonorChanges)
			})

			// Stealth Firms (Чёрный список скрытия от доноров и конкурентов)
			dr.Route("/stealth", func(sr chi.Router) {
				sr.Get("/", h.ListStealthFirms)
				sr.Post("/", h.AddStealthFirm)
				sr.Delete("/{firm_ati_id}", h.DeleteStealthFirm)
			})

			// Quick Notes & CRM Statuses (Заметки логиста)
			dr.Route("/notes", func(nr chi.Router) {
				nr.Get("/", h.GetAllLoadQuickNotes)
				nr.Get("/{load_id}", h.GetLoadQuickNotes)
				nr.Put("/{load_id}", h.SaveLoadQuickNotes)
			})

			// Carrier Communications (Email proposals via SMTP)
			dr.Route("/carrier-emails", func(er chi.Router) {
				er.Post("/send", h.SendCarrierEmailProposal)
				er.Get("/{load_id}", h.GetCarrierEmailLogs)
			})

			// Actions: Auto-shift dates, search by number, competitor scanner, firm lookup, golden ten
			dr.Get("/firms/lookup", h.LookupFirm)
			dr.Get("/golden-ten", h.GetGoldenTenLoads)
			dr.Get("/route-analytics", h.GetRouteAnalytics)
			dr.Post("/loads/search-by-number", h.SearchLoadByNumberOrID)
			dr.Post("/loads/shift-dates", h.ShiftExpiredLoadDates)
			dr.Post("/loads/competitors", h.ScanCompetitorsForLoad)

			// Dynamic Managers & Workers (Управление сотрудниками и назначениями)
			dr.Route("/managers", func(mr chi.Router) {
				mr.Get("/", h.GetCompanyManagers)
				mr.Put("/", h.SaveCompanyManagers)
				mr.Post("/", h.SaveCompanyManagers)
				mr.Post("/assign", h.AssignLoadToManager)
				mr.Post("/reassign-all", h.ReassignAllLoads)
			})

			// Архивные грузы ATI.SU (Unpublished Loads)
			dr.Get("/loads/unpublished", h.ListUnpublishedLoads)
			dr.Post("/loads/restore", h.RestoreUnpublishedLoads)
			dr.Delete("/loads/unpublished/{id}", h.DeleteUnpublishedLoad)

			// Суточные лимиты и квоты пользователя (5000 обновлений, 500 постов)
			dr.Get("/quota", h.GetUserQuotaStatus)
		})

		// Settings & Account (Организация, ATI.SU, Факсимиле, Профиль)
		protected.Route("/api/v1/settings", func(sr chi.Router) {
			sr.Get("/", h.GetSettings)
			sr.Put("/company", h.UpdateCompanySettings)
			sr.Put("/ati", h.UpdateATISettings)
			sr.Put("/profile", h.UpdateUserProfile)
			sr.Post("/stamp", h.UploadStamp)
			sr.Post("/signature", h.UploadSignature)
			sr.Get("/facsimile/{type}", h.GetFacsimilePreview)
			sr.Delete("/facsimile/{type}", h.DeleteFacsimile)
		})
	})

	// Вшитый в бинарник React SPA (0-install Portable 1-Click поставка)
	static.MountSPAHandler(r)

	return r
}
