package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"doclogista/backend/internal/ati"
	"doclogista/backend/internal/auth"
	"doclogista/backend/internal/config"
	"doclogista/backend/internal/models"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

// Storage интерфейс для работы с БД
type Storage interface {
	Close() error
	GetDB() *sql.DB

	// Users & Auth
	SeedTestUser(ctx context.Context)
	CreateCompany(ctx context.Context, name, inn string) (*models.Company, error)
	GetCompanyByID(ctx context.Context, id string) (*models.Company, error)
	UpdateCompany(ctx context.Context, company *models.Company) error
	CreateUser(ctx context.Context, companyID, email, passwordHash, fullName string, role models.UserRole) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	UpdateUserSession(ctx context.Context, userID, sessionToken string) error
	UpdateUserProfile(ctx context.Context, userID, fullName, email, newPasswordHash string) error

	// ATI.SU Credentials
	SaveATICredentials(ctx context.Context, creds *models.CompanyATICredentials) error
	GetATICredentials(ctx context.Context, companyID string) (*models.CompanyATICredentials, error)

	// Drivers
	CreateDriver(ctx context.Context, driver *models.Driver) error
	GetDrivers(ctx context.Context, companyID string) ([]models.Driver, error)
	GetDriverByID(ctx context.Context, id string) (*models.Driver, error)
	UpdateDriver(ctx context.Context, driver *models.Driver) error
	DeleteDriver(ctx context.Context, id string) error

	// Vehicles
	CreateVehicle(ctx context.Context, v *models.Vehicle) error
	GetVehicles(ctx context.Context, companyID string) ([]models.Vehicle, error)
	GetVehicleByID(ctx context.Context, id string) (*models.Vehicle, error)
	UpdateVehicle(ctx context.Context, v *models.Vehicle) error
	DeleteVehicle(ctx context.Context, id string) error

	// Orders
	CreateOrder(ctx context.Context, order *models.ATIOrder) error
	GetOrders(ctx context.Context, companyID string) ([]models.ATIOrder, error)
	GetOrderByID(ctx context.Context, id string) (*models.ATIOrder, error)
	UpdateOrderStatus(ctx context.Context, id, status string) error
	AssignDriverToOrder(ctx context.Context, orderID, driverID, tractorID, trailerID string) error

	// Documents
	CreateDocument(ctx context.Context, doc *models.Document) error
	GetDocuments(ctx context.Context, companyID string) ([]models.Document, error)
	GetDocumentByID(ctx context.Context, id string) (*models.Document, error)
	UpdateDocumentStatus(ctx context.Context, id, status string) error

	// Uploads
	SaveUpload(ctx context.Context, u *models.UploadFile) error
	GetUploadByID(ctx context.Context, id string) (*models.UploadFile, error)
	GetUploadsByCompany(ctx context.Context, companyID, category string) ([]models.UploadFile, error)
	DeleteUpload(ctx context.Context, id string) error

	// DeskLogista: Cargo Owners
	SaveOrUpdateOwner(ctx context.Context, owner *models.CargoOwner) error
	GetOwners(ctx context.Context, companyID string) ([]models.CargoOwner, error)
	GetOwnerByATIID(ctx context.Context, companyID, atiID string) (*models.CargoOwner, error)
	DeleteOwner(ctx context.Context, companyID, atiID string) error
	SetOwnerTracking(ctx context.Context, companyID, atiID string, isTracked bool) error
	GetTrackedOwners(ctx context.Context, companyID string) ([]models.CargoOwner, error)
	SaveOwnerLoadsSnapshot(ctx context.Context, companyID, atiID, snapshot string) error
	GetOwnerLoadsSnapshot(ctx context.Context, companyID, atiID string) (string, error)

	// DeskLogista: Cloned Loads & Expediter Links
	SaveLoadLink(ctx context.Context, link *models.ClonedLoadLink) error
	GetLoadLink(ctx context.Context, companyID, ourLoadID string) (*models.ClonedLoadLink, error)
	GetLoadLinkByAny(ctx context.Context, companyID, query string) (*models.ClonedLoadLink, error)
	GetAllLoadLinks(ctx context.Context, companyID string) ([]models.ClonedLoadLink, error)
	DeleteLoadLink(ctx context.Context, companyID, ourLoadID string) error
	RecordDonorChange(ctx context.Context, companyID, identifier, notice, liveDonorJSON string) error
	RecordDonorClosed(ctx context.Context, companyID, identifier, notice string) error
	ClearDonorChanges(ctx context.Context, companyID, identifier string) error
	AcceptDonorChanges(ctx context.Context, companyID, identifier string) (*models.ClonedLoadLink, error)

	// DeskLogista: Owner Radar Events
	AddOwnerRadarEvent(ctx context.Context, event *models.OwnerRadarEvent) error
	GetRecentOwnerRadarEvents(ctx context.Context, companyID string, limit int) ([]models.OwnerRadarEvent, error)
	ClearOwnerRadarEvents(ctx context.Context, companyID string) error

	// DeskLogista: Stealth Firms
	GetStealthFirms(ctx context.Context, companyID string) ([]models.StealthFirm, error)
	AddStealthFirm(ctx context.Context, firm *models.StealthFirm) error
	DeleteStealthFirm(ctx context.Context, companyID, firmATIID string) error
	SeedStealthFirms(ctx context.Context, companyID string) error

	// DeskLogista: Carrier Email Logs
	RecordCarrierEmail(ctx context.Context, logEntry *models.CarrierEmailLog) error
	GetCarrierEmailsForLoad(ctx context.Context, companyID, loadID string) ([]models.CarrierEmailLog, error)

	// DeskLogista: Quick Notes & CRM Statuses
	SaveLoadQuickNotes(ctx context.Context, companyID, loadID, notes, crmStatus string) error
	GetLoadQuickNotes(ctx context.Context, companyID, loadID string) (*models.LoadQuickNote, error)
	GetAllLoadQuickNotes(ctx context.Context, companyID string) (map[string]models.LoadQuickNote, error)

	// DeskLogista: Migration & Seeding
	MigrateFromLegacyAelita(ctx context.Context, companyID, legacyDBPath string) error
	SeedBaseCargoOwnersFromJSON(ctx context.Context, companyID, jsonFilePath string) (int, error)

	// DeskLogista: Cities
	InitCitiesCache(ctx context.Context, jsonFilePath string) (int, error)
	ResolveCityNameByID(ctx context.Context, cityID int) (string, error)
	LookupCities(ctx context.Context, query string, limit int) ([]models.CityEntry, error)

	// Active ATI Credentials
	GetAllActiveATICredentials(ctx context.Context) ([]models.CompanyATICredentials, error)

	// App Settings & Dynamic Managers (Централизованная конфигурация в БД)
	SaveAppSetting(ctx context.Context, companyID, key, value string) error
	GetAppSetting(ctx context.Context, companyID, key string) (string, error)
	GetAllAppSettings(ctx context.Context, companyID string) (map[string]string, error)
	GetCompanyManagers(ctx context.Context, companyID string) ([]models.ManagerConfig, error)
	SaveCompanyManagers(ctx context.Context, companyID string, managers []models.ManagerConfig) error

	// User Daily Quotas (Персистентные суточные счетчики на SQLite, не сбрасываются при перезапуске)
	GetUserDailyQuota(ctx context.Context, userID, quotaDate string) (*models.UserDailyQuota, error)
	IncrementUserDailyQuota(ctx context.Context, userID, quotaDate, field string) (*models.UserDailyQuota, error)
	GetUserDailyQuotaStatus(ctx context.Context, userID string, contactsCount int) (ati.DailyQuotaStatus, error)
}


type SQLStorage struct {
	db *sql.DB
}

func nullIfEmptyStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func nullIfEmptyPtr(s *string) interface{} {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

// NewStorage инициализирует подключение к SQLite (doclogista.db)
func NewStorage(cfg *config.Config) (*SQLStorage, error) {
	db, err := sql.Open("sqlite", cfg.DBDSN)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	// Настройка пула соединений для локальной легковесной работы
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(10 * time.Minute)

	// Включаем WAL режим, foreign keys и busy timeout для максимальной надежности
	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA foreign_keys=ON;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA synchronous=NORMAL;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			log.Printf("[DB Pragma Warning] Failed to execute '%s': %v", p, err)
		}
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping sqlite database: %w", err)
	}

	storage := &SQLStorage{
		db: db,
	}

	if err := storage.initSchema(); err != nil {
		return nil, fmt.Errorf("failed to initialize sqlite schema: %w", err)
	}

	log.Printf("[DB] Successfully connected to SQLite (%s)", cfg.DBDSN)
	return storage, nil
}

func (s *SQLStorage) Close() error {
	return s.db.Close()
}

func (s *SQLStorage) GetDB() *sql.DB {
	return s.db
}

// initSchema создает таблицы SQLite
func (s *SQLStorage) initSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS companies (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		inn TEXT NOT NULL,
		kpp TEXT DEFAULT '',
		ogrn TEXT DEFAULT '',
		address TEXT DEFAULT '',
		director_title TEXT DEFAULT 'Генеральный директор',
		director_name TEXT DEFAULT '',
		phone TEXT DEFAULT '',
		email TEXT DEFAULT '',
		bank_name TEXT DEFAULT '',
		bik TEXT DEFAULT '',
		corr_account TEXT DEFAULT '',
		curr_account TEXT DEFAULT '',
		basis TEXT DEFAULT 'Устава',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		email TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		full_name TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'dispatcher',
		session_token TEXT DEFAULT '',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS drivers (
		id TEXT PRIMARY KEY,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		full_name TEXT NOT NULL,
		phone TEXT NOT NULL,
		passport_encrypted BLOB,
		passport_series_num TEXT DEFAULT '',
		license_number TEXT DEFAULT '',
		status TEXT DEFAULT 'active',
		rating REAL DEFAULT 5.0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS vehicles (
		id TEXT PRIMARY KEY,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		type TEXT NOT NULL,
		make_model TEXT NOT NULL,
		plate_number TEXT NOT NULL,
		sts_number TEXT DEFAULT '',
		capacity_ton REAL DEFAULT 20.0,
		volume_m3 REAL DEFAULT 86.0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS ati_orders (
		id TEXT PRIMARY KEY,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		ati_order_id TEXT NOT NULL,
		order_number TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'new',
		route_from TEXT NOT NULL,
		route_to TEXT NOT NULL,
		cargo_info TEXT NOT NULL,
		rate_nds REAL DEFAULT 0,
		rate_nonds REAL DEFAULT 0,
		distance_km INTEGER DEFAULT 0,
		rate_per_km REAL DEFAULT 0,
		shipper_info TEXT NOT NULL,
		donor_load_id TEXT DEFAULT '',
		donor_rate REAL DEFAULT 0,
		margin_rub REAL DEFAULT 0,
		driver_id TEXT REFERENCES drivers(id) ON DELETE SET NULL,
		tractor_id TEXT REFERENCES vehicles(id) ON DELETE SET NULL,
		trailer_id TEXT REFERENCES vehicles(id) ON DELETE SET NULL,
		generated_doc_id TEXT,
		state_hash TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(company_id, ati_order_id)
	);

	CREATE TABLE IF NOT EXISTS documents (
		id TEXT PRIMARY KEY,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		type TEXT NOT NULL,
		doc_number TEXT NOT NULL,
		order_id TEXT REFERENCES ati_orders(id) ON DELETE SET NULL,
		driver_id TEXT REFERENCES drivers(id) ON DELETE SET NULL,
		file_path TEXT NOT NULL,
		docx_path TEXT DEFAULT '',
		status TEXT NOT NULL DEFAULT 'draft',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS company_ati_credentials (
		id TEXT PRIMARY KEY,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		ati_id TEXT NOT NULL,
		encrypted_token BLOB NOT NULL,
		stealth_list_id TEXT DEFAULT '',
		token_status TEXT DEFAULT 'active',
		polling_enabled INTEGER DEFAULT 1,
		last_poll_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS ati_cities (
		city_id INTEGER PRIMARY KEY,
		city_name TEXT NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_ati_cities_name ON ati_cities(city_name COLLATE NOCASE);

	CREATE TABLE IF NOT EXISTS uploads (
		id TEXT PRIMARY KEY,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		category TEXT NOT NULL,
		original_name TEXT NOT NULL,
		relative_path TEXT NOT NULL,
		mime_type TEXT NOT NULL,
		size_bytes INTEGER NOT NULL,
		is_private INTEGER DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS cargo_owners (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		ati_id TEXT NOT NULL,
		inn TEXT DEFAULT '',
		name TEXT NOT NULL,
		brand TEXT DEFAULT '',
		city TEXT DEFAULT '',
		rating REAL DEFAULT 5.0,
		score_desc TEXT DEFAULT '5.0 звёзд',
		claims_count INTEGER DEFAULT 0,
		recommendations_count INTEGER DEFAULT 0,
		traffic_light TEXT DEFAULT 'Green',
		contact_info_changed TEXT DEFAULT '',
		contacts_json TEXT DEFAULT '[]',
		raw_data TEXT DEFAULT '{}',
		notes TEXT DEFAULT '',
		is_tracked INTEGER DEFAULT 0,
		last_loads_snapshot TEXT DEFAULT '',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(company_id, ati_id)
	);

	CREATE TABLE IF NOT EXISTS cloned_loads_links (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		our_load_id TEXT NOT NULL,
		our_load_number TEXT DEFAULT '',
		donor_load_id TEXT DEFAULT '',
		donor_load_number TEXT DEFAULT '',
		donor_firm_id TEXT DEFAULT '',
		donor_firm_name TEXT DEFAULT '',
		donor_logist_name TEXT DEFAULT '',
		donor_logist_phone TEXT DEFAULT '',
		donor_logist_email TEXT DEFAULT '',
		donor_rate_nds REAL DEFAULT 0,
		donor_rate_nonds REAL DEFAULT 0,
		our_rate REAL DEFAULT 0,
		margin REAL DEFAULT 0,
		route_from TEXT DEFAULT '',
		route_to TEXT DEFAULT '',
		raw_donor_json TEXT DEFAULT '{}',
		donor_change_notice TEXT DEFAULT '',
		donor_is_changed INTEGER DEFAULT 0,
		live_donor_json TEXT DEFAULT '',
		manual_note INTEGER DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(company_id, our_load_id)
	);

	CREATE TABLE IF NOT EXISTS owner_radar_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		ati_id TEXT NOT NULL,
		firm_name TEXT NOT NULL,
		event_type TEXT NOT NULL,
		load_id TEXT DEFAULT '',
		load_number TEXT DEFAULT '',
		route TEXT DEFAULT '',
		cargo_info TEXT DEFAULT '',
		rate_info TEXT DEFAULT '',
		distance REAL DEFAULT 0.0,
		rate_per_km TEXT DEFAULT '',
		is_linked INTEGER DEFAULT 0,
		linked_our_number TEXT DEFAULT '',
		message TEXT DEFAULT '',
		raw_json TEXT DEFAULT '{}',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE INDEX IF NOT EXISTS idx_radar_events_comp_date ON owner_radar_events(company_id, created_at DESC);

	CREATE TABLE IF NOT EXISTS stealth_firms (
		firm_ati_id TEXT NOT NULL,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		firm_name TEXT NOT NULL,
		rating REAL DEFAULT 0.0,
		category TEXT DEFAULT 'custom',
		notes TEXT DEFAULT '',
		added_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY(company_id, firm_ati_id)
	);

	CREATE TABLE IF NOT EXISTS carrier_email_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		response_id TEXT DEFAULT '',
		load_id TEXT DEFAULT '',
		load_number TEXT DEFAULT '',
		carrier_ati_id TEXT DEFAULT '',
		carrier_email TEXT NOT NULL,
		subject TEXT DEFAULT '',
		sent_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		status TEXT DEFAULT 'sent'
	);
	CREATE INDEX IF NOT EXISTS idx_carrier_email_load ON carrier_email_logs(company_id, load_id);

	CREATE TABLE IF NOT EXISTS load_quick_notes (
		load_id TEXT NOT NULL,
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		notes TEXT DEFAULT '',
		crm_status TEXT DEFAULT '',
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY(company_id, load_id)
	);

	CREATE TABLE IF NOT EXISTS app_settings (
		company_id TEXT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
		setting_key TEXT NOT NULL,
		setting_val TEXT NOT NULL,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY(company_id, setting_key)
	);

	CREATE TABLE IF NOT EXISTS user_daily_quotas (
		user_id TEXT NOT NULL,
		quota_date TEXT NOT NULL,
		published_count INTEGER NOT NULL DEFAULT 0,
		updates_count INTEGER NOT NULL DEFAULT 0,
		api_requests_count INTEGER NOT NULL DEFAULT 0,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY(user_id, quota_date)
	);
	`

	_, err := s.db.Exec(schema)
	if err != nil {
		return err
	}
	s.migrateSchema()
	s.SeedTestUser(context.Background())
	return nil
}

// SeedTestUser инициализирует учетную запись admin / pass: admin для локального тестирования и разработки
func (s *SQLStorage) SeedTestUser(ctx context.Context) {
	// 1. Инициализируем или находим компанию
	var targetCompanyID string
	existingAdmin, _ := s.GetUserByEmail(ctx, "admin")
	existingTest, _ := s.GetUserByEmail(ctx, "test@test.com")

	if existingAdmin != nil {
		targetCompanyID = existingAdmin.CompanyID
		if !auth.CheckPassword("admin", existingAdmin.PasswordHash) {
			newHash, err := auth.HashPassword("admin")
			if err == nil {
				_ = s.UpdateUserProfile(ctx, existingAdmin.ID, existingAdmin.FullName, existingAdmin.Email, newHash)
				log.Println("[DB Seed] Reset admin account password to 'admin'")
			}
		}
	} else if existingTest != nil {
		targetCompanyID = existingTest.CompanyID
	} else {
		comp, err := s.CreateCompany(ctx, "ООО «Тест Логистик»", "7701000000")
		if err != nil {
			log.Printf("[DB Seed Warning] Failed to create test company: %v\n", err)
			return
		}
		targetCompanyID = comp.ID
	}

	// 2. Создаем учетную запись admin / admin
	if existingAdmin == nil && targetCompanyID != "" {
		pwdHash, err := auth.HashPassword("admin")
		if err == nil {
			_, err = s.CreateUser(ctx, targetCompanyID, "admin", pwdHash, "Главный Администратор", models.RoleAdmin)
			if err == nil {
				log.Println("[DB Seed] Created admin account: admin / pass: admin")
			}
		}
	}

	// 3. Обеспечиваем наличие test@test.com / pass: test для обратной совместимости юнит-тестов
	if existingTest == nil && targetCompanyID != "" {
		pwdHash, err := auth.HashPassword("test")
		if err == nil {
			_, _ = s.CreateUser(ctx, targetCompanyID, "test@test.com", pwdHash, "Тестовый Диспетчер", models.RoleAdmin)
			log.Println("[DB Seed] Created test account: test@test.com / pass: test")
		}
	} else if existingTest != nil {
		if !auth.CheckPassword("test", existingTest.PasswordHash) {
			newHash, err := auth.HashPassword("test")
			if err == nil {
				_ = s.UpdateUserProfile(ctx, existingTest.ID, existingTest.FullName, existingTest.Email, newHash)
			}
		}
	}

	if targetCompanyID != "" {
		// Автоматическое наполнение базового Стелс-списка (14 доноров + 22 конкурента)
		_ = s.SeedStealthFirms(ctx, targetCompanyID)

	}
}

// migrateSchema безопасно добавляет недостающие столбцы в существующие базы данных
func (s *SQLStorage) migrateSchema() {
	cols := []struct {
		table string
		col   string
		typ   string
		def   string
	}{
		{"companies", "director_title", "TEXT", "'Генеральный директор'"},
		{"companies", "director_name", "TEXT", "''"},
		{"companies", "phone", "TEXT", "''"},
		{"companies", "email", "TEXT", "''"},
		{"companies", "bank_name", "TEXT", "''"},
		{"companies", "bik", "TEXT", "''"},
		{"companies", "corr_account", "TEXT", "''"},
		{"companies", "curr_account", "TEXT", "''"},
		{"companies", "basis", "TEXT", "'Устава'"},
	}
	for _, c := range cols {
		q := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s DEFAULT %s", c.table, c.col, c.typ, c.def)
		_, _ = s.db.Exec(q)
	}
}

// Users & Auth
func (s *SQLStorage) CreateCompany(ctx context.Context, name, inn string) (*models.Company, error) {
	id := uuid.New().String()
	now := time.Now()
	query := `INSERT INTO companies (id, name, inn, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, query, id, name, inn, now, now)
	if err != nil {
		return nil, err
	}
	return &models.Company{
		ID:            id,
		Name:          name,
		INN:           inn,
		DirectorTitle: "Генеральный директор",
		Basis:         "Устава",
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func (s *SQLStorage) GetCompanyByID(ctx context.Context, id string) (*models.Company, error) {
	query := `SELECT id, name, inn, 
		COALESCE(kpp, ''), COALESCE(ogrn, ''), COALESCE(address, ''), 
		COALESCE(director_title, 'Генеральный директор'), COALESCE(director_name, ''),
		COALESCE(phone, ''), COALESCE(email, ''), COALESCE(bank_name, ''),
		COALESCE(bik, ''), COALESCE(corr_account, ''), COALESCE(curr_account, ''),
		COALESCE(basis, 'Устава'), created_at, updated_at 
		FROM companies WHERE id = ?`
	c := &models.Company{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&c.ID, &c.Name, &c.INN, &c.KPP, &c.OGRN, &c.Address,
		&c.DirectorTitle, &c.DirectorName, &c.Phone, &c.Email,
		&c.BankName, &c.BIK, &c.CorrAccount, &c.CurrAccount,
		&c.Basis, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (s *SQLStorage) UpdateCompany(ctx context.Context, c *models.Company) error {
	now := time.Now()
	c.UpdatedAt = now
	query := `UPDATE companies SET name = ?, inn = ?, kpp = ?, ogrn = ?, address = ?, director_title = ?, director_name = ?, phone = ?, email = ?, bank_name = ?, bik = ?, corr_account = ?, curr_account = ?, basis = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, c.Name, c.INN, c.KPP, c.OGRN, c.Address, c.DirectorTitle, c.DirectorName, c.Phone, c.Email, c.BankName, c.BIK, c.CorrAccount, c.CurrAccount, c.Basis, now, c.ID)
	return err
}

func (s *SQLStorage) CreateUser(ctx context.Context, companyID, email, passwordHash, fullName string, role models.UserRole) (*models.User, error) {
	id := uuid.New().String()
	now := time.Now()
	query := `INSERT INTO users (id, company_id, email, password_hash, full_name, role, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, query, id, companyID, email, passwordHash, fullName, string(role), now, now)
	if err != nil {
		return nil, err
	}
	return &models.User{
		ID:           id,
		CompanyID:    companyID,
		Email:        email,
		PasswordHash: passwordHash,
		FullName:     fullName,
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

func (s *SQLStorage) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT id, company_id, email, password_hash, full_name, role, session_token, created_at, updated_at FROM users WHERE email = ?`
	row := s.db.QueryRowContext(ctx, query, email)
	u := &models.User{}
	var roleStr string
	err := row.Scan(&u.ID, &u.CompanyID, &u.Email, &u.PasswordHash, &u.FullName, &roleStr, &u.SessionToken, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	u.Role = models.UserRole(roleStr)
	return u, nil
}

func (s *SQLStorage) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	query := `SELECT id, company_id, email, password_hash, full_name, role, session_token, created_at, updated_at FROM users WHERE id = ?`
	row := s.db.QueryRowContext(ctx, query, id)
	u := &models.User{}
	var roleStr string
	err := row.Scan(&u.ID, &u.CompanyID, &u.Email, &u.PasswordHash, &u.FullName, &roleStr, &u.SessionToken, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	u.Role = models.UserRole(roleStr)
	return u, nil
}

func (s *SQLStorage) UpdateUserSession(ctx context.Context, userID, sessionToken string) error {
	query := `UPDATE users SET session_token = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, sessionToken, time.Now(), userID)
	return err
}

// Drivers CRUD
func (s *SQLStorage) CreateDriver(ctx context.Context, d *models.Driver) error {
	if d.ID == "" {
		d.ID = uuid.New().String()
	}
	d.CreatedAt = time.Now()
	d.UpdatedAt = time.Now()
	if d.Status == "" {
		d.Status = "active"
	}
	if d.Rating == 0 {
		d.Rating = 5.0
	}

	query := `INSERT INTO drivers (id, company_id, full_name, phone, passport_encrypted, passport_series_num, license_number, status, rating, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, query, d.ID, d.CompanyID, d.FullName, d.Phone, d.PassportEncrypted, d.PassportSeriesNum, d.LicenseNumber, d.Status, d.Rating, d.CreatedAt, d.UpdatedAt)
	return err
}

func (s *SQLStorage) GetDrivers(ctx context.Context, companyID string) ([]models.Driver, error) {
	query := `SELECT id, company_id, full_name, phone, passport_series_num, license_number, status, rating, created_at, updated_at 
	          FROM drivers WHERE company_id = ? ORDER BY created_at DESC`
	rows, err := s.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	drivers := []models.Driver{}
	for rows.Next() {
		var d models.Driver
		if err := rows.Scan(&d.ID, &d.CompanyID, &d.FullName, &d.Phone, &d.PassportSeriesNum, &d.LicenseNumber, &d.Status, &d.Rating, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		drivers = append(drivers, d)
	}
	return drivers, nil
}

func (s *SQLStorage) GetDriverByID(ctx context.Context, id string) (*models.Driver, error) {
	query := `SELECT id, company_id, full_name, phone, passport_encrypted, passport_series_num, license_number, status, rating, created_at, updated_at 
	          FROM drivers WHERE id = ?`
	d := &models.Driver{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(&d.ID, &d.CompanyID, &d.FullName, &d.Phone, &d.PassportEncrypted, &d.PassportSeriesNum, &d.LicenseNumber, &d.Status, &d.Rating, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (s *SQLStorage) UpdateDriver(ctx context.Context, d *models.Driver) error {
	d.UpdatedAt = time.Now()
	query := `UPDATE drivers SET full_name = ?, phone = ?, passport_series_num = ?, license_number = ?, status = ?, rating = ?, passport_encrypted = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, d.FullName, d.Phone, d.PassportSeriesNum, d.LicenseNumber, d.Status, d.Rating, d.PassportEncrypted, d.UpdatedAt, d.ID)
	return err
}

func (s *SQLStorage) DeleteDriver(ctx context.Context, id string) error {
	query := `DELETE FROM drivers WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}

// Vehicles CRUD
func (s *SQLStorage) CreateVehicle(ctx context.Context, v *models.Vehicle) error {
	if v.ID == "" {
		v.ID = uuid.New().String()
	}
	v.CreatedAt = time.Now()
	v.UpdatedAt = time.Now()

	query := `INSERT INTO vehicles (id, company_id, type, make_model, plate_number, sts_number, capacity_ton, volume_m3, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, query, v.ID, v.CompanyID, v.Type, v.MakeModel, v.PlateNumber, v.STSNumber, v.CapacityTon, v.VolumeM3, v.CreatedAt, v.UpdatedAt)
	return err
}

func (s *SQLStorage) GetVehicles(ctx context.Context, companyID string) ([]models.Vehicle, error) {
	query := `SELECT id, company_id, type, make_model, plate_number, sts_number, capacity_ton, volume_m3, created_at, updated_at 
	          FROM vehicles WHERE company_id = ? ORDER BY created_at DESC`
	rows, err := s.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vehicles := []models.Vehicle{}
	for rows.Next() {
		var v models.Vehicle
		if err := rows.Scan(&v.ID, &v.CompanyID, &v.Type, &v.MakeModel, &v.PlateNumber, &v.STSNumber, &v.CapacityTon, &v.VolumeM3, &v.CreatedAt, &v.UpdatedAt); err != nil {
			return nil, err
		}
		vehicles = append(vehicles, v)
	}
	return vehicles, nil
}

func (s *SQLStorage) GetVehicleByID(ctx context.Context, id string) (*models.Vehicle, error) {
	query := `SELECT id, company_id, type, make_model, plate_number, sts_number, capacity_ton, volume_m3, created_at, updated_at 
	          FROM vehicles WHERE id = ?`
	v := &models.Vehicle{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(&v.ID, &v.CompanyID, &v.Type, &v.MakeModel, &v.PlateNumber, &v.STSNumber, &v.CapacityTon, &v.VolumeM3, &v.CreatedAt, &v.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (s *SQLStorage) UpdateVehicle(ctx context.Context, v *models.Vehicle) error {
	v.UpdatedAt = time.Now()
	query := `UPDATE vehicles SET type = ?, make_model = ?, plate_number = ?, sts_number = ?, capacity_ton = ?, volume_m3 = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, v.Type, v.MakeModel, v.PlateNumber, v.STSNumber, v.CapacityTon, v.VolumeM3, v.UpdatedAt, v.ID)
	return err
}

func (s *SQLStorage) DeleteVehicle(ctx context.Context, id string) error {
	query := `DELETE FROM vehicles WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}

// Orders CRUD
func (s *SQLStorage) CreateOrder(ctx context.Context, o *models.ATIOrder) error {
	if o.ID == "" {
		o.ID = uuid.New().String()
	}
	o.CreatedAt = time.Now()
	o.UpdatedAt = time.Now()
	if o.Status == "" {
		o.Status = "new"
	}

	query := `INSERT INTO ati_orders (id, company_id, ati_order_id, order_number, status, route_from, route_to, cargo_info, rate_nds, rate_nonds, distance_km, rate_per_km, shipper_info, donor_load_id, donor_rate, margin_rub, driver_id, tractor_id, trailer_id, state_hash, created_at, updated_at)
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, query, o.ID, o.CompanyID, o.ATIOrderID, o.OrderNumber, o.Status, o.RouteFrom, o.RouteTo, o.CargoInfo, o.RateNDS, o.RateNoNDS, o.DistanceKm, o.RatePerKm, o.ShipperInfo, o.DonorLoadID, o.DonorRate, o.MarginRub, nullIfEmptyPtr(o.DriverID), nullIfEmptyPtr(o.TractorID), nullIfEmptyPtr(o.TrailerID), o.StateHash, o.CreatedAt, o.UpdatedAt)
	return err
}

func (s *SQLStorage) GetOrders(ctx context.Context, companyID string) ([]models.ATIOrder, error) {
	query := `SELECT id, company_id, ati_order_id, order_number, status, route_from, route_to, cargo_info, rate_nds, rate_nonds, distance_km, rate_per_km, shipper_info, donor_load_id, donor_rate, margin_rub, driver_id, tractor_id, trailer_id, generated_doc_id, state_hash, created_at, updated_at 
	          FROM ati_orders WHERE company_id = ? ORDER BY created_at DESC`
	rows, err := s.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []models.ATIOrder{}
	for rows.Next() {
		var o models.ATIOrder
		if err := rows.Scan(&o.ID, &o.CompanyID, &o.ATIOrderID, &o.OrderNumber, &o.Status, &o.RouteFrom, &o.RouteTo, &o.CargoInfo, &o.RateNDS, &o.RateNoNDS, &o.DistanceKm, &o.RatePerKm, &o.ShipperInfo, &o.DonorLoadID, &o.DonorRate, &o.MarginRub, &o.DriverID, &o.TractorID, &o.TrailerID, &o.GeneratedDocID, &o.StateHash, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func (s *SQLStorage) GetOrderByID(ctx context.Context, id string) (*models.ATIOrder, error) {
	query := `SELECT id, company_id, ati_order_id, order_number, status, route_from, route_to, cargo_info, rate_nds, rate_nonds, distance_km, rate_per_km, shipper_info, donor_load_id, donor_rate, margin_rub, driver_id, tractor_id, trailer_id, generated_doc_id, state_hash, created_at, updated_at 
	          FROM ati_orders WHERE id = ?`
	o := &models.ATIOrder{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(&o.ID, &o.CompanyID, &o.ATIOrderID, &o.OrderNumber, &o.Status, &o.RouteFrom, &o.RouteTo, &o.CargoInfo, &o.RateNDS, &o.RateNoNDS, &o.DistanceKm, &o.RatePerKm, &o.ShipperInfo, &o.DonorLoadID, &o.DonorRate, &o.MarginRub, &o.DriverID, &o.TractorID, &o.TrailerID, &o.GeneratedDocID, &o.StateHash, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return o, nil
}

func (s *SQLStorage) UpdateOrderStatus(ctx context.Context, id, status string) error {
	query := `UPDATE ati_orders SET status = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, status, time.Now(), id)
	return err
}

func (s *SQLStorage) AssignDriverToOrder(ctx context.Context, orderID, driverID, tractorID, trailerID string) error {
	query := `UPDATE ati_orders SET driver_id = ?, tractor_id = ?, trailer_id = ?, status = 'assigned', updated_at = ? WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, nullIfEmptyStr(driverID), nullIfEmptyStr(tractorID), nullIfEmptyStr(trailerID), time.Now(), orderID)
	return err
}

// Documents CRUD
func (s *SQLStorage) CreateDocument(ctx context.Context, doc *models.Document) error {
	if doc.ID == "" {
		doc.ID = uuid.New().String()
	}
	doc.CreatedAt = time.Now()
	doc.UpdatedAt = time.Now()

	query := `INSERT INTO documents (id, company_id, type, doc_number, order_id, driver_id, file_path, docx_path, status, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, query, doc.ID, doc.CompanyID, doc.Type, doc.DocNumber, nullIfEmptyPtr(doc.OrderID), nullIfEmptyPtr(doc.DriverID), doc.FilePath, doc.DocxPath, doc.Status, doc.CreatedAt, doc.UpdatedAt)
	return err
}

func (s *SQLStorage) GetDocuments(ctx context.Context, companyID string) ([]models.Document, error) {
	query := `SELECT id, company_id, type, doc_number, order_id, driver_id, file_path, COALESCE(docx_path, ''), status, created_at, updated_at 
	          FROM documents WHERE company_id = ? ORDER BY created_at DESC`
	rows, err := s.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	docs := []models.Document{}
	for rows.Next() {
		var doc models.Document
		if err := rows.Scan(&doc.ID, &doc.CompanyID, &doc.Type, &doc.DocNumber, &doc.OrderID, &doc.DriverID, &doc.FilePath, &doc.DocxPath, &doc.Status, &doc.CreatedAt, &doc.UpdatedAt); err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func (s *SQLStorage) GetDocumentByID(ctx context.Context, id string) (*models.Document, error) {
	query := `SELECT id, company_id, type, doc_number, order_id, driver_id, file_path, COALESCE(docx_path, ''), status, created_at, updated_at 
	          FROM documents WHERE id = ?`
	doc := &models.Document{}
	err := s.db.QueryRowContext(ctx, query, id).Scan(&doc.ID, &doc.CompanyID, &doc.Type, &doc.DocNumber, &doc.OrderID, &doc.DriverID, &doc.FilePath, &doc.DocxPath, &doc.Status, &doc.CreatedAt, &doc.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func (s *SQLStorage) UpdateDocumentStatus(ctx context.Context, id, status string) error {
	query := `UPDATE documents SET status = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, status, time.Now(), id)
	return err
}

// Uploads Storage
func (s *SQLStorage) SaveUpload(ctx context.Context, u *models.UploadFile) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	u.CreatedAt = time.Now()
	isPrivateInt := 0
	if u.IsPrivate {
		isPrivateInt = 1
	}

	query := `INSERT INTO uploads (id, company_id, category, original_name, relative_path, mime_type, size_bytes, is_private, created_at)
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, query, u.ID, u.CompanyID, u.Category, u.OriginalName, u.RelativePath, u.MimeType, u.SizeBytes, isPrivateInt, u.CreatedAt)
	return err
}

func (s *SQLStorage) GetUploadByID(ctx context.Context, id string) (*models.UploadFile, error) {
	query := `SELECT id, company_id, category, original_name, relative_path, mime_type, size_bytes, is_private, created_at
	          FROM uploads WHERE id = ?`
	u := &models.UploadFile{}
	var isPrivInt int
	err := s.db.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.CompanyID, &u.Category, &u.OriginalName, &u.RelativePath, &u.MimeType, &u.SizeBytes, &isPrivInt, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	u.IsPrivate = isPrivInt == 1
	return u, nil
}

func (s *SQLStorage) GetUploadsByCompany(ctx context.Context, companyID, category string) ([]models.UploadFile, error) {
	query := `SELECT id, company_id, category, original_name, relative_path, mime_type, size_bytes, is_private, created_at
	          FROM uploads WHERE company_id = ?`
	args := []interface{}{companyID}

	if category != "" {
		query += ` AND category = ?`
		args = append(args, category)
	}
	query += ` ORDER BY created_at DESC`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	uploads := []models.UploadFile{}
	for rows.Next() {
		var u models.UploadFile
		var isPrivInt int
		if err := rows.Scan(&u.ID, &u.CompanyID, &u.Category, &u.OriginalName, &u.RelativePath, &u.MimeType, &u.SizeBytes, &isPrivInt, &u.CreatedAt); err != nil {
			return nil, err
		}
		u.IsPrivate = isPrivInt == 1
		uploads = append(uploads, u)
	}
	return uploads, nil
}

func (s *SQLStorage) DeleteUpload(ctx context.Context, id string) error {
	query := `DELETE FROM uploads WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, id)
	return err
}

func (s *SQLStorage) UpdateUserProfile(ctx context.Context, userID, fullName, email, newPasswordHash string) error {
	now := time.Now()
	if newPasswordHash != "" {
		query := `UPDATE users SET full_name = ?, email = ?, password_hash = ?, updated_at = ? WHERE id = ?`
		_, err := s.db.ExecContext(ctx, query, fullName, email, newPasswordHash, now, userID)
		return err
	}
	query := `UPDATE users SET full_name = ?, email = ?, updated_at = ? WHERE id = ?`
	_, err := s.db.ExecContext(ctx, query, fullName, email, now, userID)
	return err
}

func (s *SQLStorage) SaveATICredentials(ctx context.Context, creds *models.CompanyATICredentials) error {
	now := time.Now()
	if creds.ID == "" {
		creds.ID = uuid.New().String()
	}
	creds.UpdatedAt = now
	if creds.CreatedAt.IsZero() {
		creds.CreatedAt = now
	}

	existing, _ := s.GetATICredentials(ctx, creds.CompanyID)
	pollingInt := 0
	if creds.PollingEnabled {
		pollingInt = 1
	}

	if existing == nil {
		query := `INSERT INTO company_ati_credentials (id, company_id, ati_id, encrypted_token, stealth_list_id, token_status, polling_enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
		_, err := s.db.ExecContext(ctx, query, creds.ID, creds.CompanyID, creds.ATIID, creds.EncryptedToken, creds.StealthListID, creds.TokenStatus, pollingInt, now, now)
		return err
	}

	query := `UPDATE company_ati_credentials SET ati_id = ?, encrypted_token = ?, stealth_list_id = ?, token_status = ?, polling_enabled = ?, updated_at = ? WHERE company_id = ?`
	_, err := s.db.ExecContext(ctx, query, creds.ATIID, creds.EncryptedToken, creds.StealthListID, creds.TokenStatus, pollingInt, now, creds.CompanyID)
	return err
}

func (s *SQLStorage) GetATICredentials(ctx context.Context, companyID string) (*models.CompanyATICredentials, error) {
	query := `SELECT id, company_id, ati_id, encrypted_token, stealth_list_id, token_status, polling_enabled, last_poll_at, created_at, updated_at FROM company_ati_credentials WHERE company_id = ?`
	row := s.db.QueryRowContext(ctx, query, companyID)
	c := &models.CompanyATICredentials{}
	var pollingInt int
	var lastPoll sql.NullTime
	err := row.Scan(&c.ID, &c.CompanyID, &c.ATIID, &c.EncryptedToken, &c.StealthListID, &c.TokenStatus, &pollingInt, &lastPoll, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	c.PollingEnabled = (pollingInt == 1)
	if lastPoll.Valid {
		c.LastPollAt = &lastPoll.Time
	}
	return c, nil
}
