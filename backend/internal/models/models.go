package models

import (
	"time"
)

// UserRole роли пользователей
type UserRole string

const (
	RoleAdmin      UserRole = "admin"
	RoleDispatcher UserRole = "dispatcher"
	RoleViewer     UserRole = "viewer"
)

// Company организация / тенант
type Company struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	INN           string    `json:"inn"`
	KPP           string    `json:"kpp,omitempty"`
	OGRN          string    `json:"ogrn,omitempty"`
	Address       string    `json:"address,omitempty"`
	DirectorTitle string    `json:"director_title,omitempty"` // например: "Генеральный директор" или "Индивидуальный предприниматель"
	DirectorName  string    `json:"director_name,omitempty"`  // например: "Иванов И.И."
	Phone         string    `json:"phone,omitempty"`
	Email         string    `json:"email,omitempty"`
	BankName      string    `json:"bank_name,omitempty"`
	BIK           string    `json:"bik,omitempty"`
	CorrAccount   string    `json:"corr_account,omitempty"`
	CurrAccount   string    `json:"curr_account,omitempty"`
	Basis         string    `json:"basis,omitempty"` // "Устава" или "Свидетельства ОГРНИП №..."
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// User пользователь системы
type User struct {
	ID           string    `json:"id"`
	CompanyID    string    `json:"company_id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	FullName     string    `json:"full_name"`
	Role         UserRole  `json:"role"`
	SessionToken string    `json:"session_token,omitempty"` // Для Single Active Session
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Driver водитель в парке
type Driver struct {
	ID                string    `json:"id"`
	CompanyID         string    `json:"company_id"`
	FullName          string    `json:"full_name"`
	Phone             string    `json:"phone"`
	PassportEncrypted []byte    `json:"-"`                      // Зашифрованные ПДн (AES-256-GCM)
	PassportSeriesNum string    `json:"passport_series_num"`    // Маскированный номер (например: 45 12 ***123)
	LicenseNumber     string    `json:"license_number"`         // Водительское удостоверение
	Status            string    `json:"status"`                 // active, on_trip, archived
	Rating            float64   `json:"rating"`                 // 1.0 - 5.0
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Vehicle транспортное средство (тягач или полуприцеп)
type Vehicle struct {
	ID          string    `json:"id"`
	CompanyID   string    `json:"company_id"`
	Type        string    `json:"type"`        // "tractor" или "trailer"
	MakeModel   string    `json:"make_model"`  // например, "Scania R450" или "Schmitz Cargobull"
	PlateNumber string    `json:"plate_number"`// госномер (например, "А 123 ВС 777")
	STSNumber   string    `json:"sts_number"`  // номер свидетельства о регистрации
	CapacityTon float64   `json:"capacity_ton"`// грузоподъемность (тонн)
	VolumeM3    float64   `json:"volume_m3"`   // объем кузова (м3)
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CompanyATICredentials данные доступа к бирже ATI.SU
type CompanyATICredentials struct {
	ID             string     `json:"id"`
	CompanyID      string     `json:"company_id"`
	ATIID          string     `json:"ati_id"`
	EncryptedToken []byte     `json:"-"`
	TokenMasked    string     `json:"token_masked,omitempty"`
	HasToken       bool       `json:"has_token"`
	StealthListID  string     `json:"stealth_list_id"`
	TokenStatus    string     `json:"token_status"`
	PollingEnabled bool       `json:"polling_enabled"`
	LastPollAt     *time.Time `json:"last_poll_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// ATIOrder заявка из ATI.SU или внутренняя заявка
type ATIOrder struct {
	ID             string    `json:"id"`
	CompanyID      string    `json:"company_id"`
	ATIOrderID     string    `json:"ati_order_id"`
	OrderNumber    string    `json:"order_number"`
	Status         string    `json:"status"` // new, assigned, in_transit, unloaded, closed, canceled
	RouteFrom      string    `json:"route_from"` // JSON: город, дата погрузки, адрес
	RouteTo        string    `json:"route_to"`   // JSON: город, дата выгрузки, адрес
	CargoInfo      string    `json:"cargo_info"` // JSON: наименование, вес, объем, тип кузова
	RateNDS        float64   `json:"rate_nds"`
	RateNoNDS      float64   `json:"rate_no_nds"`
	DistanceKm     int       `json:"distance_km"`
	RatePerKm      float64   `json:"rate_per_km"`
	ShipperInfo    string    `json:"shipper_info"` // JSON: заказчик, контакты, ati_id
	DonorLoadID    string    `json:"donor_load_id,omitempty"`
	DonorRate      float64   `json:"donor_rate,omitempty"`
	MarginRub      float64   `json:"margin_rub,omitempty"`
	DriverID       *string   `json:"driver_id,omitempty"`
	TractorID      *string   `json:"tractor_id,omitempty"`
	TrailerID      *string   `json:"trailer_id,omitempty"`
	GeneratedDocID *string   `json:"generated_doc_id,omitempty"`
	StateHash      string    `json:"state_hash"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Document юридический документ (Договор-заявка, Трудовой, Аренда)
type Document struct {
	ID        string    `json:"id"`
	CompanyID string    `json:"company_id"`
	Type      string    `json:"type"`      // "order_agreement", "employment", "vehicle_lease"
	DocNumber string    `json:"doc_number"`// Номер договора (например: "ТКЛ-003768/ДЗ")
	OrderID   *string   `json:"order_id,omitempty"`
	DriverID  *string   `json:"driver_id,omitempty"`
	FilePath  string    `json:"file_path"`
	DocxPath  string    `json:"docx_path,omitempty"`
	Status    string    `json:"status"`    // "draft", "signed", "archived"
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Session активная сессия пользователя
type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Token     string    `json:"token"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// UploadFile метаданные сохраненного скана или документа в хранилище
type UploadFile struct {
	ID           string    `json:"id"`
	CompanyID    string    `json:"company_id"`
	Category     string    `json:"category"`
	OriginalName string    `json:"original_name"`
	RelativePath string    `json:"relative_path"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	IsPrivate    bool      `json:"is_private"` // true для факсимиле/печатей (запрет отдачи через публичный API)
	CreatedAt    time.Time `json:"created_at"`
}

// ==========================================
// DESKLOGISTA: МОДЕЛИ ДИСПЕТЧЕРСКОГО ТЕРМИНАЛА
// ==========================================

// CargoOwner заказчик / грузовладелец из локального реестра
type CargoOwner struct {
	ID                   int64     `json:"id"`
	CompanyID            string    `json:"company_id"`
	ATIID                string    `json:"ati_id"`
	INN                  string    `json:"inn"`
	Name                 string    `json:"name"`
	Brand                string    `json:"brand"`
	City                 string    `json:"city"`
	Rating               float64   `json:"rating"`
	ScoreDesc            string    `json:"score_desc"`
	ClaimsCount          int       `json:"claims_count"`
	RecommendationsCount int       `json:"recommendations_count"`
	TrafficLight         string    `json:"traffic_light"` // "Green", "Yellow", "Red"
	ContactInfoChanged   string    `json:"contact_info_changed"`
	ContactsJSON         string    `json:"contacts_json"`
	RawData              string    `json:"raw_data"`
	Notes                string    `json:"notes"`
	IsTracked            bool      `json:"is_tracked"`
	LastLoadsSnapshot    string    `json:"last_loads_snapshot"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// ClonedLoadLink экспедиторская связка: наша опубликованная заявка ➔ заявка-донор
type ClonedLoadLink struct {
	ID                int64     `json:"id"`
	CompanyID         string    `json:"company_id"`
	OurLoadID         string    `json:"our_load_id"`
	OurLoadNumber     string    `json:"our_load_number"`
	DonorLoadID       string    `json:"donor_load_id"`
	DonorLoadNumber   string    `json:"donor_load_number"`
	DonorFirmID       string    `json:"donor_firm_id"`
	DonorFirmName     string    `json:"donor_firm_name"`
	DonorLogistName   string    `json:"donor_logist_name"`
	DonorLogistPhone  string    `json:"donor_logist_phone"`
	DonorLogistEmail  string    `json:"donor_logist_email"`
	DonorRateNDS      float64   `json:"donor_rate_nds"`
	DonorRateNoNDS    float64   `json:"donor_rate_nonds"`
	OurRate           float64   `json:"our_rate"`
	Margin            float64   `json:"margin"`
	RouteFrom         string    `json:"route_from"`
	RouteTo           string    `json:"route_to"`
	RawDonorJSON      string    `json:"raw_donor_json"`
	DonorChangeNotice string    `json:"donor_change_notice"`
	DonorIsChanged    bool      `json:"donor_is_changed"`
	LiveDonorJSON     string    `json:"live_donor_json"`
	ManualNote        bool      `json:"manual_note"`
	CreatedAt         time.Time `json:"created_at"`
}

// OwnerRadarEvent событие радарного слежения за отслеживаемыми заказчиками
type OwnerRadarEvent struct {
	ID              int64     `json:"id"`
	CompanyID       string    `json:"company_id"`
	ATIID           string    `json:"ati_id"`
	FirmName        string    `json:"firm_name"`
	EventType       string    `json:"event_type"` // "new_load", "rate_changed", "closed"
	LoadID          string    `json:"load_id"`
	LoadNumber      string    `json:"load_number"`
	Route           string    `json:"route"`
	CargoInfo       string    `json:"cargo_info"`
	RateInfo        string    `json:"rate_info"`
	Distance        float64   `json:"distance"`
	RatePerKm       string    `json:"rate_per_km"`
	IsLinked        bool      `json:"is_linked"`
	LinkedOurNumber string    `json:"linked_our_number"`
	Message         string    `json:"message"`
	RawJSON         string    `json:"raw_json"`
	CreatedAt       time.Time `json:"created_at"`
}

// StealthFirm фирма из чёрного/стелс-списка (скрытие наших грузов от доноров и конкурентов)
type StealthFirm struct {
	FirmATIID string    `json:"firm_ati_id"`
	CompanyID string    `json:"company_id"`
	FirmName  string    `json:"firm_name"`
	Rating    float64   `json:"rating"`
	Category  string    `json:"category"` // "base", "competitor", "custom"
	Notes     string    `json:"notes"`
	AddedAt   time.Time `json:"added_at"`
}

// CarrierEmailLog журнал отправленных коммерческих предложений перевозчикам по email
type CarrierEmailLog struct {
	ID           int64     `json:"id"`
	CompanyID    string    `json:"company_id"`
	ResponseID   string    `json:"response_id"`
	LoadID       string    `json:"load_id"`
	LoadNumber   string    `json:"load_number"`
	CarrierATIID string    `json:"carrier_ati_id"`
	CarrierEmail string    `json:"carrier_email"`
	Subject      string    `json:"subject"`
	SentAt       time.Time `json:"sent_at"`
	Status       string    `json:"status"` // "sent", "failed"
}

// LoadQuickNote быстрая заметка и CRM-статус по заявке
type LoadQuickNote struct {
	LoadID    string    `json:"load_id"`
	CompanyID string    `json:"company_id"`
	Notes     string    `json:"notes"`
	CRMStatus string    `json:"crm_status"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CityEntry представление города из справочника биржи ATI.SU
type CityEntry struct {
	CityID   int    `json:"city_id"`
	CityName string `json:"city_name"`
}

// ManagerConfig настройка логиста / менеджера компании
type ManagerConfig struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Role            string   `json:"role,omitempty"`             // Должность: Старший логист, Логист-диспетчер, Менеджер ВЭД
	Phone           string   `json:"phone,omitempty"`            // Телефон (+7...)
	Email           string   `json:"email,omitempty"`            // Email
	Telegram        string   `json:"telegram,omitempty"`         // Telegram (@user)
	Keyword         string   `json:"keyword"`                    // Ключевое слово для авто-сопоставления
	ContactID       string   `json:"contactId,omitempty"`        // ATI contact ID
	Status          string   `json:"status,omitempty"`           // "active", "vacation", "duty", "inactive"
	Color           string   `json:"color,omitempty"`            // Цвет для бейджа
	MaxLoads        int      `json:"max_loads,omitempty"`        // Лимит активных заявок
	AssignedLoadIDs []string `json:"assigned_load_ids,omitempty"`// Явно привязанные ID грузов
}

// UserDailyQuota суточный счетчик квот биржи ATI.SU конкретного пользователя (сохраняется в SQLite, не сбрасывается при перезапуске)
type UserDailyQuota struct {
	UserID           string    `json:"user_id"`
	QuotaDate        string    `json:"quota_date"` // YYYY-MM-DD (UTC)
	PublishedCount   int       `json:"published_count"`
	UpdatesCount     int       `json:"updates_count"`
	APIRequestsCount int       `json:"api_requests_count"`
	UpdatedAt        time.Time `json:"updated_at"`
}

