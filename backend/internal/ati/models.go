package ati

import (
	"fmt"
	"time"
)

// ATIResponse отклик перевозчика на наш опубликованный груз
type ATIResponse struct {
	ResponseID  string    `json:"response_id"`
	LoadID      string    `json:"load_id"`
	CarrierID   string    `json:"carrier_id"`
	CarrierName string    `json:"carrier_name"`
	CarrierINN  string    `json:"carrier_inn"`
	CarrierPhone string   `json:"carrier_phone"`
	CarrierEmail string   `json:"carrier_email,omitempty"`
	PriceNDS    float64   `json:"price_nds"`
	PriceNoNDS  float64   `json:"price_no_nds"`
	Comment     string    `json:"comment"`
	CreatedAt   time.Time `json:"created_at"`
}

// CounterOffer встречное ценовое предложение перевозчика (торги)
type CounterOffer struct {
	OfferID     string    `json:"offer_id"`
	CargoID     string    `json:"cargo_id"`
	CarrierName string    `json:"carrier_name"`
	Price       float64   `json:"price"`
	Currency    string    `json:"currency"`
	State       string    `json:"state"` // 'active', 'accepted', 'rejected'
	CreatedAt   time.Time `json:"created_at"`
}

// TrackedOwnerCargo груз отслеживаемого прямого заказчика
type TrackedOwnerCargo struct {
	CargoID     string    `json:"cargo_id"`
	OwnerAtiID  string    `json:"owner_ati_id"`
	OwnerName   string    `json:"owner_name"`
	RouteFrom   string    `json:"route_from"`
	RouteTo     string    `json:"route_to"`
	RateNDS     float64   `json:"rate_nds"`
	RateNoNDS   float64   `json:"rate_no_nds"`
	WeightTon   float64   `json:"weight_ton"`
	VolumeM3    float64   `json:"volume_m3"`
	CargoType   string    `json:"cargo_type"`
	Notes       string    `json:"notes,omitempty"`
	StateHash   string    `json:"state_hash"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CloneLocation точка погрузки или выгрузки
type CloneLocation struct {
	CityID int    `json:"city_id,omitempty"`
	City   string `json:"city,omitempty"`
	Street string `json:"street,omitempty"`
	Ready  bool   `json:"ready,omitempty"`
}

// CloneCargo параметры груза
type CloneCargo struct {
	CargoType   string  `json:"cargo_type,omitempty"`
	CargoTypeID int     `json:"cargo_type_id,omitempty"`
	Weight      float64 `json:"weight,omitempty"`
	Volume      float64 `json:"volume,omitempty"`
	Length      float64 `json:"length,omitempty"`
	Width       float64 `json:"width,omitempty"`
	Height      float64 `json:"height,omitempty"`
	Diameter    float64 `json:"diameter,omitempty"`
	DogruzType  int     `json:"dogruz_type,omitempty"` // 1 = отдельная машина, 2 = догруз
}

// CloneTransport требования к подвижному составу биржи ATI.SU
type CloneTransport struct {
	CarType                     int    `json:"car_type,omitempty"` // Битовая маска типов ТС (1=тент, 2=контейнер, 4=реф, 8=изотерм, 16=фургон, 32=микроавтобус, 64=цельномет, 128=борт, 4096=самосвал, 8192=шаланда, 536870912=трал)
	CarTypeString               string `json:"car_type_string,omitempty"`
	LoadingType                 int    `json:"loading_type,omitempty"` // 1=верх, 2=бок, 4=зад, 7=любая
	LoadingLogicalOperator      int    `json:"loading_logical_operator,omitempty"` // 0/1=ИЛИ, 2=И
	LoadingLogicalOperatorStr   string `json:"loading_logical_operator_str,omitempty"` // "OR" / "AND"
	UnloadingType               int    `json:"unloading_type,omitempty"`
	UnloadingLogicalOperator    int    `json:"unloading_logical_operator,omitempty"`
	UnloadingLogicalOperatorStr string `json:"unloading_logical_operator_str,omitempty"` // "OR" / "AND"
	TrucksQuantity              int    `json:"trucks_quantity,omitempty"`
	Koniki                      bool   `json:"koniki,omitempty"`
	Stsepka                     bool   `json:"stsepka,omitempty"`
	Pnevmohod                   bool   `json:"pnevmohod,omitempty"`
	TIR                         bool   `json:"tir,omitempty"`
	CMR                         bool   `json:"cmr,omitempty"`
	T1                          bool   `json:"t1,omitempty"`
	SanPassport                 bool   `json:"san_passport,omitempty"`
}

// ClonePayment финансовые условия
type ClonePayment struct {
	CurrencyID           int     `json:"currency_id,omitempty"` // 1 = RUB
	MoneyType            int     `json:"money_type,omitempty"`  // 1 = безнал
	SumWithNDS           float64 `json:"sum_with_nds,omitempty"`
	SumWithoutNDS        float64 `json:"sum_without_nds,omitempty"`
	PayDays              int     `json:"pay_days,omitempty"`
	PayDaysEnabled       bool    `json:"pay_days_enabled,omitempty"`
	FixedRate            bool    `json:"fixed_rate,omitempty"`
	Torg                 bool    `json:"torg,omitempty"`
	PrepayPercent        float64 `json:"prepay_percent,omitempty"`
	PrepayPercentEnabled bool    `json:"prepay_percent_enabled,omitempty"`
	OnUnloading          bool    `json:"on_unloading,omitempty"`
}

// StealthCloneRequest запрос на стелс-клонирование заявки
type StealthCloneRequest struct {
	DonorLoadID     string  `json:"donor_load_id"`
	DonorRate       float64 `json:"donor_rate"`
	OurRate         float64 `json:"our_rate"`
	StealthListID   string  `json:"stealth_list_id"`
	RawNotes        string  `json:"raw_notes"`
	RouteFrom       string  `json:"route_from"`
	RouteTo         string  `json:"route_to"`
	CargoInfo       string  `json:"cargo_info"`
	DonorFirmName   string  `json:"donor_firm_name,omitempty"`
	DonorLogistName string  `json:"donor_logist_name,omitempty"`
	DonorPhone      string  `json:"donor_phone,omitempty"`
	DonorEmail      string  `json:"donor_email,omitempty"`
	DonorATIID      string  `json:"donor_ati_id,omitempty"`
	InternalComment string  `json:"internal_comment,omitempty"`

	// Полные поля ATI.SU OpenAPI 3.0
	FirstDate string          `json:"first_date,omitempty"` // YYYY-MM-DD или ISO-8601
	LastDate  string          `json:"last_date,omitempty"`
	DateType  int             `json:"date_type,omitempty"`  // 0 = точная дата, 1 = диапазон дат
	Ready     bool            `json:"ready,omitempty"`      // готов к погрузке сегодня
	Loading   *CloneLocation  `json:"loading,omitempty"`
	Unloading *CloneLocation  `json:"unloading,omitempty"`
	Cargo     *CloneCargo     `json:"cargo,omitempty"`
	Transport *CloneTransport `json:"transport,omitempty"`
	Payment   *ClonePayment   `json:"payment,omitempty"`
}

// StealthCloneResult результат клонирования с рассчитанной маржой
type StealthCloneResult struct {
	ClonedLoadID string  `json:"cloned_load_id"`
	DonorLoadID  string  `json:"donor_load_id"`
	DonorRate    float64 `json:"donor_rate"`
	OurRate      float64 `json:"our_rate"`
	MarginRub     float64 `json:"margin_rub"` // Экспедиторская маржа (donor_rate - our_rate)
	MarginPercent float64 `json:"margin_percent"`
	CleanedNotes  string  `json:"cleaned_notes"`
	Status       string  `json:"status"`
}

// RawATILoad подробное представление заявки груза из шлюза ATI.SU API
type RawATILoad struct {
	ID         string  `json:"Id"`
	LoadNumber string  `json:"LoadNumber"`
	Distance   float64 `json:"Distance"`
	Loading    struct {
		CityId int `json:"CityId"`
	} `json:"Loading"`
	Unloading struct {
		CityId int `json:"CityId"`
	} `json:"Unloading"`
	Cargo struct {
		Weight    float64 `json:"Weight"`
		Volume    float64 `json:"Volume"`
		CargoType string  `json:"CargoType"`
	} `json:"Cargo"`
	Payment struct {
		SumWithNDS    float64 `json:"SumWithNDS"`
		SumWithoutNDS float64 `json:"SumWithoutNDS"`
		RateSum       float64 `json:"RateSum"`
	} `json:"Payment"`
	Stealth *struct {
		ListIdToHide string `json:"ListIdToHide"`
	} `json:"Stealth,omitempty"`
	ResponseCount int `json:"ResponseCount"`
	OfferCount    int `json:"OfferCount"`
}

// ATIUsageStatistics статистика использования лицензии API ATI.SU (GET /license/v1/usage-statistics)
type ATIUsageStatistics struct {
	MonthlyLimit       int       `json:"monthly_limit"`
	CurrentPeriodUsage int       `json:"current_period_usage"`
	RemainingRequests  int       `json:"remaining_requests"`
	CounterResetDate   time.Time `json:"counter_reset_date"`
}

// DailyQuotaStatus состояние суточных лимитов биржи ATI.SU (публикации макс 500*N, обновления макс 5000 на контакт)
type DailyQuotaStatus struct {
	PublishedToday   int       `json:"published_today"`
	DailyLimit       int       `json:"daily_limit"`
	Remaining        int       `json:"remaining"`
	UpdatesToday     int       `json:"updates_today"`
	UpdatesLimit     int       `json:"updates_limit"`
	UpdatesRemaining int       `json:"updates_remaining"`
	ContactsCount    int       `json:"contacts_count"`
	APIRequestsToday int       `json:"api_requests_today"`
	ResetAtUTC       time.Time `json:"reset_at_utc"`
}

// ATIError структурированная ошибка, возвращаемая шлюзом биржи ATI.SU
type ATIError struct {
	StatusCode     int      `json:"status_code"`
	ErrorCode      string   `json:"error"`
	Reason         string   `json:"reason"`
	ConflictLoadID string   `json:"conflict_load_id,omitempty"`
	ErrorsList     []string `json:"error_list,omitempty"`
}

func (e *ATIError) Error() string {
	if e.ConflictLoadID != "" {
		return fmt.Sprintf("ati: %s (%s, conflict_load_id=%s)", e.Reason, e.ErrorCode, e.ConflictLoadID)
	}
	if e.ErrorCode != "" {
		return fmt.Sprintf("ati: %s (%s)", e.Reason, e.ErrorCode)
	}
	return fmt.Sprintf("ati: HTTP %d: %s", e.StatusCode, e.Reason)
}

// FirmContact контактное лицо компании из ATI.SU
type FirmContact struct {
	ContactID int    `json:"contact_id"`
	FullName  string `json:"full_name"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	Position  string `json:"position"`
	IsDefault bool   `json:"is_default"`
	ICQ       string `json:"icq,omitempty"`
	Skype     string `json:"skype,omitempty"`
}

// FirmInfoResponse карточка компании из ATI.SU (скоринг, светофор, контакты)
type FirmInfoResponse struct {
	AtiID                string        `json:"ati_id"`
	INN                  string        `json:"inn"`
	Name                 string        `json:"name"`
	Brand                string        `json:"brand"`
	City                 string        `json:"city"`
	Rating               float64       `json:"rating"`
	ScoreDesc            string        `json:"score_desc"`
	ClaimsCount          int           `json:"claims_count"`
	RecommendationsCount int           `json:"recommendations_count"`
	TrafficLight         string        `json:"traffic_light"` // 'Green', 'Yellow', 'Red'
	ContactInfoChanged   string        `json:"contact_info_changed"`
	Contacts             []FirmContact `json:"contacts"`
	RawData              string        `json:"raw_data,omitempty"`
}


