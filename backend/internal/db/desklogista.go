package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"doclogista/backend/internal/ati"
	"doclogista/backend/internal/models"
)

// ============================================================================
// CARGO OWNERS (РЕЕСТР ГРУЗОВЛАДЕЛЬЦЕВ / ЗАКАЗЧИКОВ)
// ============================================================================

func (s *SQLStorage) SaveOrUpdateOwner(ctx context.Context, owner *models.CargoOwner) error {
	now := time.Now()
	if owner.CreatedAt.IsZero() {
		owner.CreatedAt = now
	}
	owner.UpdatedAt = now

	trackedInt := 0
	if owner.IsTracked {
		trackedInt = 1
	}

	query := `
		INSERT INTO cargo_owners (
			company_id, ati_id, inn, name, brand, city, rating, score_desc,
			claims_count, recommendations_count, traffic_light, contact_info_changed,
			contacts_json, raw_data, notes, is_tracked, last_loads_snapshot, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(company_id, ati_id) DO UPDATE SET
			inn=excluded.inn,
			name=excluded.name,
			brand=excluded.brand,
			city=excluded.city,
			rating=excluded.rating,
			score_desc=excluded.score_desc,
			claims_count=excluded.claims_count,
			recommendations_count=excluded.recommendations_count,
			traffic_light=excluded.traffic_light,
			contact_info_changed=excluded.contact_info_changed,
			contacts_json=excluded.contacts_json,
			raw_data=excluded.raw_data,
			notes=CASE WHEN excluded.notes != '' THEN excluded.notes ELSE cargo_owners.notes END,
			is_tracked=excluded.is_tracked,
			last_loads_snapshot=CASE WHEN excluded.last_loads_snapshot != '' THEN excluded.last_loads_snapshot ELSE cargo_owners.last_loads_snapshot END,
			updated_at=excluded.updated_at
	`

	_, err := s.db.ExecContext(ctx, query,
		owner.CompanyID, owner.ATIID, owner.INN, owner.Name, owner.Brand, owner.City,
		owner.Rating, owner.ScoreDesc, owner.ClaimsCount, owner.RecommendationsCount,
		owner.TrafficLight, owner.ContactInfoChanged, owner.ContactsJSON, owner.RawData,
		owner.Notes, trackedInt, owner.LastLoadsSnapshot, owner.CreatedAt, owner.UpdatedAt,
	)
	return err
}

func (s *SQLStorage) GetOwners(ctx context.Context, companyID string) ([]models.CargoOwner, error) {
	query := `
		SELECT id, company_id, ati_id, inn, name, brand, city, rating, score_desc,
		       claims_count, recommendations_count, traffic_light, contact_info_changed,
		       contacts_json, raw_data, notes, is_tracked, last_loads_snapshot, created_at, updated_at
		FROM cargo_owners
		WHERE company_id = ?
		ORDER BY updated_at DESC
	`
	rows, err := s.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var owners []models.CargoOwner
	for rows.Next() {
		var o models.CargoOwner
		var trackedInt int
		if err := rows.Scan(
			&o.ID, &o.CompanyID, &o.ATIID, &o.INN, &o.Name, &o.Brand, &o.City,
			&o.Rating, &o.ScoreDesc, &o.ClaimsCount, &o.RecommendationsCount,
			&o.TrafficLight, &o.ContactInfoChanged, &o.ContactsJSON, &o.RawData,
			&o.Notes, &trackedInt, &o.LastLoadsSnapshot, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		o.IsTracked = (trackedInt == 1)
		owners = append(owners, o)
	}
	return owners, nil
}

func (s *SQLStorage) GetOwnerByATIID(ctx context.Context, companyID, atiID string) (*models.CargoOwner, error) {
	query := `
		SELECT id, company_id, ati_id, inn, name, brand, city, rating, score_desc,
		       claims_count, recommendations_count, traffic_light, contact_info_changed,
		       contacts_json, raw_data, notes, is_tracked, last_loads_snapshot, created_at, updated_at
		FROM cargo_owners
		WHERE company_id = ? AND ati_id = ?
	`
	row := s.db.QueryRowContext(ctx, query, companyID, atiID)
	var o models.CargoOwner
	var trackedInt int
	err := row.Scan(
		&o.ID, &o.CompanyID, &o.ATIID, &o.INN, &o.Name, &o.Brand, &o.City,
		&o.Rating, &o.ScoreDesc, &o.ClaimsCount, &o.RecommendationsCount,
		&o.TrafficLight, &o.ContactInfoChanged, &o.ContactsJSON, &o.RawData,
		&o.Notes, &trackedInt, &o.LastLoadsSnapshot, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	o.IsTracked = (trackedInt == 1)
	return &o, nil
}

func (s *SQLStorage) DeleteOwner(ctx context.Context, companyID, atiID string) error {
	query := `DELETE FROM cargo_owners WHERE company_id = ? AND ati_id = ?`
	_, err := s.db.ExecContext(ctx, query, companyID, atiID)
	return err
}

func (s *SQLStorage) SetOwnerTracking(ctx context.Context, companyID, atiID string, isTracked bool) error {
	trackedInt := 0
	if isTracked {
		trackedInt = 1
	}
	query := `UPDATE cargo_owners SET is_tracked = ?, updated_at = ? WHERE company_id = ? AND ati_id = ?`
	_, err := s.db.ExecContext(ctx, query, trackedInt, time.Now(), companyID, atiID)
	return err
}

func (s *SQLStorage) GetTrackedOwners(ctx context.Context, companyID string) ([]models.CargoOwner, error) {
	query := `
		SELECT id, company_id, ati_id, inn, name, brand, city, rating, score_desc,
		       claims_count, recommendations_count, traffic_light, contact_info_changed,
		       contacts_json, raw_data, notes, is_tracked, last_loads_snapshot, created_at, updated_at
		FROM cargo_owners
		WHERE company_id = ? AND is_tracked = 1
		ORDER BY updated_at DESC
	`
	rows, err := s.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var owners []models.CargoOwner
	for rows.Next() {
		var o models.CargoOwner
		var trackedInt int
		if err := rows.Scan(
			&o.ID, &o.CompanyID, &o.ATIID, &o.INN, &o.Name, &o.Brand, &o.City,
			&o.Rating, &o.ScoreDesc, &o.ClaimsCount, &o.RecommendationsCount,
			&o.TrafficLight, &o.ContactInfoChanged, &o.ContactsJSON, &o.RawData,
			&o.Notes, &trackedInt, &o.LastLoadsSnapshot, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		o.IsTracked = true
		owners = append(owners, o)
	}
	return owners, nil
}

func (s *SQLStorage) SaveOwnerLoadsSnapshot(ctx context.Context, companyID, atiID, snapshot string) error {
	query := `UPDATE cargo_owners SET last_loads_snapshot = ?, updated_at = ? WHERE company_id = ? AND ati_id = ?`
	_, err := s.db.ExecContext(ctx, query, snapshot, time.Now(), companyID, atiID)
	return err
}

func (s *SQLStorage) GetOwnerLoadsSnapshot(ctx context.Context, companyID, atiID string) (string, error) {
	query := `SELECT last_loads_snapshot FROM cargo_owners WHERE company_id = ? AND ati_id = ?`
	var snapshot string
	err := s.db.QueryRowContext(ctx, query, companyID, atiID).Scan(&snapshot)
	return snapshot, err
}

// ============================================================================
// CLONED LOADS & EXPEDITER LINKS (СВЯЗКИ НАШ ГРУЗ ➔ ДОНОР)
// ============================================================================

func (s *SQLStorage) SaveLoadLink(ctx context.Context, link *models.ClonedLoadLink) error {
	now := time.Now()
	if link.CreatedAt.IsZero() {
		link.CreatedAt = now
	}

	changedInt := 0
	if link.DonorIsChanged {
		changedInt = 1
	}
	manualInt := 0
	if link.ManualNote {
		manualInt = 1
	}

	query := `
		INSERT INTO cloned_loads_links (
			company_id, our_load_id, our_load_number, donor_load_id, donor_load_number,
			donor_firm_id, donor_firm_name, donor_logist_name, donor_logist_phone,
			donor_logist_email, donor_rate_nds, donor_rate_nonds, our_rate, margin,
			route_from, route_to, raw_donor_json, donor_change_notice, donor_is_changed,
			live_donor_json, manual_note, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(company_id, our_load_id) DO UPDATE SET
			our_load_number=excluded.our_load_number,
			donor_load_id=excluded.donor_load_id,
			donor_load_number=excluded.donor_load_number,
			donor_firm_id=excluded.donor_firm_id,
			donor_firm_name=excluded.donor_firm_name,
			donor_logist_name=excluded.donor_logist_name,
			donor_logist_phone=excluded.donor_logist_phone,
			donor_logist_email=excluded.donor_logist_email,
			donor_rate_nds=excluded.donor_rate_nds,
			donor_rate_nonds=excluded.donor_rate_nonds,
			our_rate=excluded.our_rate,
			margin=excluded.margin,
			route_from=excluded.route_from,
			route_to=excluded.route_to,
			raw_donor_json=excluded.raw_donor_json,
			donor_change_notice=excluded.donor_change_notice,
			donor_is_changed=excluded.donor_is_changed,
			live_donor_json=excluded.live_donor_json,
			manual_note=excluded.manual_note
	`

	_, err := s.db.ExecContext(ctx, query,
		link.CompanyID, link.OurLoadID, link.OurLoadNumber, link.DonorLoadID, link.DonorLoadNumber,
		link.DonorFirmID, link.DonorFirmName, link.DonorLogistName, link.DonorLogistPhone,
		link.DonorLogistEmail, link.DonorRateNDS, link.DonorRateNoNDS, link.OurRate, link.Margin,
		link.RouteFrom, link.RouteTo, link.RawDonorJSON, link.DonorChangeNotice, changedInt,
		link.LiveDonorJSON, manualInt, link.CreatedAt,
	)
	return err
}

func (s *SQLStorage) GetLoadLink(ctx context.Context, companyID, ourLoadID string) (*models.ClonedLoadLink, error) {
	query := `
		SELECT id, company_id, our_load_id, our_load_number, donor_load_id, donor_load_number,
		       donor_firm_id, donor_firm_name, donor_logist_name, donor_logist_phone,
		       donor_logist_email, donor_rate_nds, donor_rate_nonds, our_rate, margin,
		       route_from, route_to, raw_donor_json, donor_change_notice, donor_is_changed,
		       live_donor_json, manual_note, created_at
		FROM cloned_loads_links
		WHERE company_id = ? AND our_load_id = ?
	`
	row := s.db.QueryRowContext(ctx, query, companyID, ourLoadID)
	var l models.ClonedLoadLink
	var changedInt, manualInt int
	err := row.Scan(
		&l.ID, &l.CompanyID, &l.OurLoadID, &l.OurLoadNumber, &l.DonorLoadID, &l.DonorLoadNumber,
		&l.DonorFirmID, &l.DonorFirmName, &l.DonorLogistName, &l.DonorLogistPhone,
		&l.DonorLogistEmail, &l.DonorRateNDS, &l.DonorRateNoNDS, &l.OurRate, &l.Margin,
		&l.RouteFrom, &l.RouteTo, &l.RawDonorJSON, &l.DonorChangeNotice, &changedInt,
		&l.LiveDonorJSON, &manualInt, &l.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	l.DonorIsChanged = (changedInt == 1)
	l.ManualNote = (manualInt == 1)
	return &l, nil
}

func (s *SQLStorage) GetLoadLinkByAny(ctx context.Context, companyID, queryStr string) (*models.ClonedLoadLink, error) {
	clean := strings.TrimSpace(queryStr)
	if clean == "" {
		return nil, sql.ErrNoRows
	}

	query := `
		SELECT id, company_id, our_load_id, our_load_number, donor_load_id, donor_load_number,
		       donor_firm_id, donor_firm_name, donor_logist_name, donor_logist_phone,
		       donor_logist_email, donor_rate_nds, donor_rate_nonds, our_rate, margin,
		       route_from, route_to, raw_donor_json, donor_change_notice, donor_is_changed,
		       live_donor_json, manual_note, created_at
		FROM cloned_loads_links
		WHERE company_id = ? AND (
			our_load_id = ? OR our_load_number = ? OR UPPER(our_load_number) = UPPER(?) OR
			donor_load_id = ? OR donor_load_number = ? OR UPPER(donor_load_number) = UPPER(?)
		)
		LIMIT 1
	`
	row := s.db.QueryRowContext(ctx, query, companyID, clean, clean, clean, clean, clean, clean)
	var l models.ClonedLoadLink
	var changedInt, manualInt int
	err := row.Scan(
		&l.ID, &l.CompanyID, &l.OurLoadID, &l.OurLoadNumber, &l.DonorLoadID, &l.DonorLoadNumber,
		&l.DonorFirmID, &l.DonorFirmName, &l.DonorLogistName, &l.DonorLogistPhone,
		&l.DonorLogistEmail, &l.DonorRateNDS, &l.DonorRateNoNDS, &l.OurRate, &l.Margin,
		&l.RouteFrom, &l.RouteTo, &l.RawDonorJSON, &l.DonorChangeNotice, &changedInt,
		&l.LiveDonorJSON, &manualInt, &l.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	l.DonorIsChanged = (changedInt == 1)
	l.ManualNote = (manualInt == 1)
	return &l, nil
}

func (s *SQLStorage) GetAllLoadLinks(ctx context.Context, companyID string) ([]models.ClonedLoadLink, error) {
	query := `
		SELECT id, company_id, our_load_id, our_load_number, donor_load_id, donor_load_number,
		       donor_firm_id, donor_firm_name, donor_logist_name, donor_logist_phone,
		       donor_logist_email, donor_rate_nds, donor_rate_nonds, our_rate, margin,
		       route_from, route_to, raw_donor_json, donor_change_notice, donor_is_changed,
		       live_donor_json, manual_note, created_at
		FROM cloned_loads_links
		WHERE company_id = ?
		ORDER BY created_at DESC
	`
	rows, err := s.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []models.ClonedLoadLink
	for rows.Next() {
		var l models.ClonedLoadLink
		var changedInt, manualInt int
		if err := rows.Scan(
			&l.ID, &l.CompanyID, &l.OurLoadID, &l.OurLoadNumber, &l.DonorLoadID, &l.DonorLoadNumber,
			&l.DonorFirmID, &l.DonorFirmName, &l.DonorLogistName, &l.DonorLogistPhone,
			&l.DonorLogistEmail, &l.DonorRateNDS, &l.DonorRateNoNDS, &l.OurRate, &l.Margin,
			&l.RouteFrom, &l.RouteTo, &l.RawDonorJSON, &l.DonorChangeNotice, &changedInt,
			&l.LiveDonorJSON, &manualInt, &l.CreatedAt,
		); err != nil {
			return nil, err
		}
		l.DonorIsChanged = (changedInt == 1)
		l.ManualNote = (manualInt == 1)
		links = append(links, l)
	}
	return links, nil
}

func (s *SQLStorage) DeleteLoadLink(ctx context.Context, companyID, ourLoadID string) error {
	query := `DELETE FROM cloned_loads_links WHERE company_id = ? AND our_load_id = ?`
	_, err := s.db.ExecContext(ctx, query, companyID, ourLoadID)
	return err
}

func (s *SQLStorage) RecordDonorChange(ctx context.Context, companyID, identifier, notice, liveDonorJSON string) error {
	query := `
		UPDATE cloned_loads_links
		SET donor_change_notice = ?, donor_is_changed = 1, live_donor_json = ?
		WHERE company_id = ? AND (our_load_id = ? OR our_load_number = ? OR donor_load_id = ?)
	`
	_, err := s.db.ExecContext(ctx, query, notice, liveDonorJSON, companyID, identifier, identifier, identifier)
	return err
}

func (s *SQLStorage) RecordDonorClosed(ctx context.Context, companyID, identifier, notice string) error {
	if notice == "" {
		notice = "Заявка-донор удалена / снята с торгов биржи ATI.SU"
	}
	query := `
		UPDATE cloned_loads_links
		SET donor_change_notice = ?, donor_is_changed = 1
		WHERE company_id = ? AND (our_load_id = ? OR our_load_number = ? OR donor_load_id = ?)
	`
	_, err := s.db.ExecContext(ctx, query, notice, companyID, identifier, identifier, identifier)
	return err
}

func (s *SQLStorage) ClearDonorChanges(ctx context.Context, companyID, identifier string) error {
	query := `
		UPDATE cloned_loads_links
		SET donor_change_notice = '', donor_is_changed = 0, live_donor_json = ''
		WHERE company_id = ? AND (our_load_id = ? OR our_load_number = ? OR donor_load_id = ?)
	`
	_, err := s.db.ExecContext(ctx, query, companyID, identifier, identifier, identifier)
	return err
}

func (s *SQLStorage) AcceptDonorChanges(ctx context.Context, companyID, identifier string) (*models.ClonedLoadLink, error) {
	link, err := s.GetLoadLinkByAny(ctx, companyID, identifier)
	if err != nil {
		return nil, err
	}

	// Очищаем статус изменений
	if err := s.ClearDonorChanges(ctx, companyID, identifier); err != nil {
		return nil, err
	}

	link.DonorIsChanged = false
	link.DonorChangeNotice = ""
	return link, nil
}

// ============================================================================
// OWNER RADAR EVENTS (СОБЫТИЯ СЛЕЖЕНИЯ ЗА ЗАКАЗЧИКАМИ)
// ============================================================================

func (s *SQLStorage) AddOwnerRadarEvent(ctx context.Context, event *models.OwnerRadarEvent) error {
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}

	linkedInt := 0
	if event.IsLinked {
		linkedInt = 1
	}

	query := `
		INSERT INTO owner_radar_events (
			company_id, ati_id, firm_name, event_type, load_id, load_number,
			route, cargo_info, rate_info, distance, rate_per_km, is_linked,
			linked_our_number, message, raw_json, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	res, err := s.db.ExecContext(ctx, query,
		event.CompanyID, event.ATIID, event.FirmName, event.EventType, event.LoadID, event.LoadNumber,
		event.Route, event.CargoInfo, event.RateInfo, event.Distance, event.RatePerKm, linkedInt,
		event.LinkedOurNumber, event.Message, event.RawJSON, event.CreatedAt,
	)
	if err == nil {
		id, _ := res.LastInsertId()
		event.ID = id
	}
	return err
}

func (s *SQLStorage) GetRecentOwnerRadarEvents(ctx context.Context, companyID string, limit int) ([]models.OwnerRadarEvent, error) {
	if limit <= 0 {
		limit = 60
	}
	query := `
		SELECT id, company_id, ati_id, firm_name, event_type, load_id, load_number,
		       route, cargo_info, rate_info, distance, rate_per_km, is_linked,
		       linked_our_number, message, raw_json, created_at
		FROM owner_radar_events
		WHERE company_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`
	rows, err := s.db.QueryContext(ctx, query, companyID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []models.OwnerRadarEvent
	for rows.Next() {
		var e models.OwnerRadarEvent
		var linkedInt int
		if err := rows.Scan(
			&e.ID, &e.CompanyID, &e.ATIID, &e.FirmName, &e.EventType, &e.LoadID, &e.LoadNumber,
			&e.Route, &e.CargoInfo, &e.RateInfo, &e.Distance, &e.RatePerKm, &linkedInt,
			&e.LinkedOurNumber, &e.Message, &e.RawJSON, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		e.IsLinked = (linkedInt == 1)
		events = append(events, e)
	}
	return events, nil
}

func (s *SQLStorage) ClearOwnerRadarEvents(ctx context.Context, companyID string) error {
	query := `DELETE FROM owner_radar_events WHERE company_id = ?`
	_, err := s.db.ExecContext(ctx, query, companyID)
	return err
}

// ============================================================================
// STEALTH FIRMS (ЧЁРНЫЙ СПИСОК ДОНОРОВ И КОНКУРЕНТОВ)
// ============================================================================

func (s *SQLStorage) GetStealthFirms(ctx context.Context, companyID string) ([]models.StealthFirm, error) {
	query := `
		SELECT firm_ati_id, company_id, firm_name, rating, category, notes, added_at
		FROM stealth_firms
		WHERE company_id = ?
		ORDER BY firm_name ASC
	`
	rows, err := s.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var firms []models.StealthFirm
	for rows.Next() {
		var f models.StealthFirm
		if err := rows.Scan(
			&f.FirmATIID, &f.CompanyID, &f.FirmName, &f.Rating, &f.Category, &f.Notes, &f.AddedAt,
		); err != nil {
			return nil, err
		}
		firms = append(firms, f)
	}
	return firms, nil
}

func (s *SQLStorage) AddStealthFirm(ctx context.Context, firm *models.StealthFirm) error {
	if firm.AddedAt.IsZero() {
		firm.AddedAt = time.Now()
	}
	query := `
		INSERT INTO stealth_firms (firm_ati_id, company_id, firm_name, rating, category, notes, added_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(company_id, firm_ati_id) DO UPDATE SET
			firm_name = excluded.firm_name,
			rating = excluded.rating,
			category = excluded.category,
			notes = excluded.notes
	`
	_, err := s.db.ExecContext(ctx, query,
		firm.FirmATIID, firm.CompanyID, firm.FirmName, firm.Rating, firm.Category, firm.Notes, firm.AddedAt,
	)
	return err
}

func (s *SQLStorage) DeleteStealthFirm(ctx context.Context, companyID, firmATIID string) error {
	query := `DELETE FROM stealth_firms WHERE company_id = ? AND firm_ati_id = ?`
	_, err := s.db.ExecContext(ctx, query, companyID, firmATIID)
	return err
}

// SeedStealthFirms наполняет стелс-список 14 базовыми фирмами и 22 конкурентами
func (s *SQLStorage) SeedStealthFirms(ctx context.Context, companyID string) error {
	baseFirms := []struct {
		atiID, name, cat, notes string
		rating                  float64
	}{
		{"100001", "Demo Freight Partner LLC", "base", "Demo stealth list entry", 5.0},
		{"100002", "Demo Competitor Logistics LLC", "competitor", "Demo competitor entry", 4.5},
	}

	for _, bf := range baseFirms {
		_ = s.AddStealthFirm(ctx, &models.StealthFirm{
			FirmATIID: bf.atiID,
			CompanyID: companyID,
			FirmName:  bf.name,
			Rating:    bf.rating,
			Category:  bf.cat,
			Notes:     bf.notes,
			AddedAt:   time.Now(),
		})
	}
	return nil
}

// ============================================================================
// CARRIER EMAIL LOGS (ЖУРНАЛ ОТПРАВКИ КП ПЕРЕВОЗЧИКАМ)
// ============================================================================

func (s *SQLStorage) RecordCarrierEmail(ctx context.Context, logEntry *models.CarrierEmailLog) error {
	if logEntry.SentAt.IsZero() {
		logEntry.SentAt = time.Now()
	}
	query := `
		INSERT INTO carrier_email_logs (company_id, response_id, load_id, load_number, carrier_ati_id, carrier_email, subject, sent_at, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	res, err := s.db.ExecContext(ctx, query,
		logEntry.CompanyID, logEntry.ResponseID, logEntry.LoadID, logEntry.LoadNumber,
		logEntry.CarrierATIID, logEntry.CarrierEmail, logEntry.Subject, logEntry.SentAt, logEntry.Status,
	)
	if err == nil {
		id, _ := res.LastInsertId()
		logEntry.ID = id
	}
	return err
}

func (s *SQLStorage) GetCarrierEmailsForLoad(ctx context.Context, companyID, loadID string) ([]models.CarrierEmailLog, error) {
	query := `
		SELECT id, company_id, response_id, load_id, load_number, carrier_ati_id, carrier_email, subject, sent_at, status
		FROM carrier_email_logs
		WHERE company_id = ? AND load_id = ?
		ORDER BY sent_at DESC
	`
	rows, err := s.db.QueryContext(ctx, query, companyID, loadID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.CarrierEmailLog
	for rows.Next() {
		var l models.CarrierEmailLog
		if err := rows.Scan(
			&l.ID, &l.CompanyID, &l.ResponseID, &l.LoadID, &l.LoadNumber,
			&l.CarrierATIID, &l.CarrierEmail, &l.Subject, &l.SentAt, &l.Status,
		); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, nil
}

// ============================================================================
// LOAD QUICK NOTES & CRM STATUSES
// ============================================================================

func (s *SQLStorage) SaveLoadQuickNotes(ctx context.Context, companyID, loadID, notes, crmStatus string) error {
	query := `
		INSERT INTO load_quick_notes (load_id, company_id, notes, crm_status, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(company_id, load_id) DO UPDATE SET
			notes = CASE WHEN excluded.notes != '' THEN excluded.notes ELSE load_quick_notes.notes END,
			crm_status = CASE WHEN excluded.crm_status != '' THEN excluded.crm_status ELSE load_quick_notes.crm_status END,
			updated_at = excluded.updated_at
	`
	_, err := s.db.ExecContext(ctx, query, loadID, companyID, notes, crmStatus, time.Now())
	return err
}

func (s *SQLStorage) GetLoadQuickNotes(ctx context.Context, companyID, loadID string) (*models.LoadQuickNote, error) {
	query := `
		SELECT load_id, company_id, notes, crm_status, updated_at 
		FROM load_quick_notes 
		WHERE company_id = ? AND (
			load_id = ? 
			OR load_id IN (SELECT ati_order_id FROM ati_orders WHERE id = ?) 
			OR load_id IN (SELECT id FROM ati_orders WHERE ati_order_id = ?)
		)
		LIMIT 1
	`
	row := s.db.QueryRowContext(ctx, query, companyID, loadID, loadID, loadID)
	var n models.LoadQuickNote
	err := row.Scan(&n.LoadID, &n.CompanyID, &n.Notes, &n.CRMStatus, &n.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (s *SQLStorage) GetAllLoadQuickNotes(ctx context.Context, companyID string) (map[string]models.LoadQuickNote, error) {
	query := `SELECT load_id, company_id, notes, crm_status, updated_at FROM load_quick_notes WHERE company_id = ?`
	rows, err := s.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]models.LoadQuickNote)
	for rows.Next() {
		var n models.LoadQuickNote
		if err := rows.Scan(&n.LoadID, &n.CompanyID, &n.Notes, &n.CRMStatus, &n.UpdatedAt); err == nil {
			result[n.LoadID] = n
		}
	}
	return result, nil
}


// ============================================================================
// SEAMLESS DATA MIGRATION FROM LEGACY CARGO_OWNERS.DB
// ============================================================================

// MigrateFromLegacyAelita переносит накопленные данные из архивной базы без потерь
func (s *SQLStorage) MigrateFromLegacyAelita(ctx context.Context, companyID, legacyDBPath string) error {
	if _, err := os.Stat(legacyDBPath); os.IsNotExist(err) {
		return nil // Архивный файл отсутствует — миграция не требуется
	}

	dsn := legacyDBPath
	if !strings.Contains(dsn, "?") {
		dsn += "?mode=ro&_busy_timeout=5000"
	}
	legacyDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("failed to open legacy database: %w", err)
	}
	defer legacyDB.Close()

	log.Printf("[DeskLogista Migration] Starting data migration from %s into company %s...", legacyDBPath, companyID)

	// 1. Миграция cargo_owners
	ownersCount := 0
	ownerRows, err := legacyDB.QueryContext(ctx, `
		SELECT ati_id, inn, name, brand, city, rating, score_desc, claims_count,
		       recommendations_count, traffic_light, contact_info_changed, contacts_json,
		       raw_data, notes, is_tracked, last_loads_snapshot
		FROM cargo_owners
	`)
	if err != nil {
		log.Printf("[DeskLogista Migration] query owners error: %v", err)
	} else {
		defer ownerRows.Close()
		for ownerRows.Next() {
			var o models.CargoOwner
			o.CompanyID = companyID
			var trackedInt int
			var inn, brand, city, scoreDesc, tf, cic, cj, raw, notes, lls sql.NullString
			if err := ownerRows.Scan(
				&o.ATIID, &inn, &o.Name, &brand, &city, &o.Rating, &scoreDesc,
				&o.ClaimsCount, &o.RecommendationsCount, &tf, &cic, &cj, &raw,
				&notes, &trackedInt, &lls,
			); err != nil {
				log.Printf("[DeskLogista Migration] scan owner error: %v", err)
			} else {
				o.INN = inn.String
				o.Brand = brand.String
				o.City = city.String
				o.ScoreDesc = scoreDesc.String
				o.TrafficLight = tf.String
				o.ContactInfoChanged = cic.String
				o.ContactsJSON = cj.String
				o.RawData = raw.String
				o.Notes = notes.String
				o.IsTracked = (trackedInt == 1)
				o.LastLoadsSnapshot = lls.String
				if err := s.SaveOrUpdateOwner(ctx, &o); err != nil {
					log.Printf("[DeskLogista Migration] save owner error: %v", err)
				} else {
					ownersCount++
				}
			}
		}
	}

	// 2. Миграция cloned_loads_links
	linksCount := 0
	linkRows, err := legacyDB.QueryContext(ctx, `
		SELECT our_load_id, our_load_number, donor_load_id, donor_load_number,
		       donor_firm_id, donor_firm_name, donor_logist_name, donor_logist_phone,
		       donor_logist_email, donor_rate_nds, donor_rate_nonds, our_rate, margin,
		       route_from, route_to, raw_donor_json, donor_change_notice, donor_is_changed,
		       live_donor_json, manual_note
		FROM cloned_loads_links
	`)
	if err == nil {
		defer linkRows.Close()
		for linkRows.Next() {
			var l models.ClonedLoadLink
			l.CompanyID = companyID
			var changedInt, manualInt int
			var ourLNum, donorLID, donorLNum, donorFID, donorFName, donorLName, donorLPhone, donorLEmail, rFrom, rTo, rawJSON, notice, liveJSON sql.NullString
			if err := linkRows.Scan(
				&l.OurLoadID, &ourLNum, &donorLID, &donorLNum,
				&donorFID, &donorFName, &donorLName, &donorLPhone,
				&donorLEmail, &l.DonorRateNDS, &l.DonorRateNoNDS, &l.OurRate, &l.Margin,
				&rFrom, &rTo, &rawJSON, &notice, &changedInt, &liveJSON, &manualInt,
			); err == nil {
				l.OurLoadNumber = ourLNum.String
				l.DonorLoadID = donorLID.String
				l.DonorLoadNumber = donorLNum.String
				l.DonorFirmID = donorFID.String
				l.DonorFirmName = donorFName.String
				l.DonorLogistName = donorLName.String
				l.DonorLogistPhone = donorLPhone.String
				l.DonorLogistEmail = donorLEmail.String
				l.RouteFrom = rFrom.String
				l.RouteTo = rTo.String
				l.RawDonorJSON = rawJSON.String
				l.DonorChangeNotice = notice.String
				l.DonorIsChanged = (changedInt == 1)
				l.LiveDonorJSON = liveJSON.String
				l.ManualNote = (manualInt == 1)
				if err := s.SaveLoadLink(ctx, &l); err == nil {
					linksCount++
				}
			}
		}
	}

	// 3. Миграция stealth_firms
	stealthCount := 0
	stealthRows, err := legacyDB.QueryContext(ctx, `
		SELECT firm_ati_id, firm_name, rating, category, notes
		FROM stealth_firms
	`)
	if err == nil {
		defer stealthRows.Close()
		for stealthRows.Next() {
			var f models.StealthFirm
			f.CompanyID = companyID
			var notes sql.NullString
			if err := stealthRows.Scan(&f.FirmATIID, &f.FirmName, &f.Rating, &f.Category, &notes); err == nil {
				f.Notes = notes.String
				if err := s.AddStealthFirm(ctx, &f); err == nil {
					stealthCount++
				}
			}
		}
	}

	// 4. Миграция load_quick_notes
	notesCount := 0
	notesRows, err := legacyDB.QueryContext(ctx, `
		SELECT load_id, notes, status FROM load_quick_notes
	`)
	if err == nil {
		defer notesRows.Close()
		for notesRows.Next() {
			var lid string
			var notes, status sql.NullString
			if err := notesRows.Scan(&lid, &notes, &status); err == nil {
				if err := s.SaveLoadQuickNotes(ctx, companyID, lid, notes.String, status.String); err == nil {
					notesCount++
				}
			}
		}
	}

	log.Printf("[DeskLogista Migration] Successfully imported from legacy: %d cargo owners, %d links, %d stealth firms, %d quick notes.",
		ownersCount, linksCount, stealthCount, notesCount)

	return nil
}

// SeedBaseCargoOwnersFromJSON импортирует контрагентов из внешнего JSON-файла без хардкода в исходном коде
func (s *SQLStorage) SeedBaseCargoOwnersFromJSON(ctx context.Context, companyID, jsonFilePath string) (int, error) {
	if companyID == "" {
		companyID = "default"
	}

	data, err := os.ReadFile(jsonFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil // Файл не передан / не существует — ничего не делаем
		}
		return 0, err
	}

	var items []struct {
		ATIID        string  `json:"ati_id"`
		Name         string  `json:"name"`
		Brand        string  `json:"brand"`
		City         string  `json:"city"`
		Rating       float64 `json:"rating"`
		TrafficLight string  `json:"traffic_light"`
		Notes        string  `json:"notes"`
	}

	if err := json.Unmarshal(data, &items); err != nil {
		return 0, fmt.Errorf("invalid json in %s: %w", jsonFilePath, err)
	}

	count := 0
	now := time.Now()
	for _, it := range items {
		if it.ATIID == "" {
			continue
		}
		owner := &models.CargoOwner{
			CompanyID:    companyID,
			ATIID:        it.ATIID,
			Name:         it.Name,
			Brand:        it.Brand,
			City:         it.City,
			Rating:       it.Rating,
			TrafficLight: it.TrafficLight,
			Notes:        it.Notes,
			IsTracked:    true,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		if err := s.SaveOrUpdateOwner(ctx, owner); err == nil {
			count++
		}
	}

	log.Printf("[DeskLogista Seeding] Loaded %d cargo owners from %s for company %s", count, jsonFilePath, companyID)
	return count, nil
}

// GetAllActiveATICredentials возвращает список всех компаний с активными токенами ATI.SU для фонового радара
func (s *SQLStorage) GetAllActiveATICredentials(ctx context.Context) ([]models.CompanyATICredentials, error) {
	query := `SELECT id, company_id, ati_id, encrypted_token, stealth_list_id, token_status, polling_enabled, last_poll_at, created_at, updated_at FROM company_ati_credentials WHERE polling_enabled = 1 AND token_status != 'inactive'`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.CompanyATICredentials
	for rows.Next() {
		var c models.CompanyATICredentials
		var lastPoll sql.NullTime
		var encToken []byte
		if err := rows.Scan(&c.ID, &c.CompanyID, &c.ATIID, &encToken, &c.StealthListID, &c.TokenStatus, &c.PollingEnabled, &lastPoll, &c.CreatedAt, &c.UpdatedAt); err != nil {
			continue
		}
		if lastPoll.Valid {
			c.LastPollAt = &lastPoll.Time
		}
		c.EncryptedToken = encToken
		list = append(list, c)
	}
	return list, nil
}

// InitCitiesCache заполняет таблицу ati_cities из cities_cache.json (160 460 записей)
func (s *SQLStorage) InitCitiesCache(ctx context.Context, jsonFilePath string) (int, error) {
	var count int
	_ = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM ati_cities").Scan(&count)
	if count >= 1000 {
		return count, nil
	}

	candidatePaths := []string{
		jsonFilePath,
		"assets/cities_cache.json",
		"../assets/cities_cache.json",
		"../../assets/cities_cache.json",
		"../../../assets/cities_cache.json",


	}

	var foundPath string
	for _, p := range candidatePaths {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			foundPath = p
			break
		}
	}
	if foundPath == "" {
		return 0, nil
	}

	data, err := os.ReadFile(foundPath)
	if err != nil {
		return 0, err
	}

	var rawMap map[string]string
	if err := json.Unmarshal(data, &rawMap); err != nil {
		return 0, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, "INSERT OR IGNORE INTO ati_cities (city_id, city_name) VALUES (?, ?)")
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	inserted := 0
	for k, name := range rawMap {
		if id, err := strconv.Atoi(k); err == nil && id > 0 {
			_, _ = stmt.ExecContext(ctx, id, strings.TrimSpace(name))
			inserted++
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	log.Printf("[DeskLogista Cities] Populated %d cities into ati_cities from %s", inserted, foundPath)
	return inserted, nil
}

// ResolveCityNameByID возвращает название города по ID из базы данных
func (s *SQLStorage) ResolveCityNameByID(ctx context.Context, cityID int) (string, error) {
	if cityID <= 0 {
		return "Не указан", nil
	}
	var name string
	err := s.db.QueryRowContext(ctx, "SELECT city_name FROM ati_cities WHERE city_id = ?", cityID).Scan(&name)
	if err != nil {
		return "", err
	}
	return name, nil
}

// LookupCities производит поиск городов по названию в SQLite
func (s *SQLStorage) LookupCities(ctx context.Context, query string, limit int) ([]models.CityEntry, error) {
	q := strings.TrimSpace(query)
	if len([]rune(q)) < 2 {
		return []models.CityEntry{}, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	likePattern := "%" + q + "%"
	rows, err := s.db.QueryContext(ctx, `
		SELECT city_id, city_name 
		FROM ati_cities 
		WHERE city_name LIKE ? 
		ORDER BY 
			CASE 
				WHEN LOWER(city_name) = LOWER(?) THEN 1 
				WHEN LOWER(city_name) LIKE LOWER(?) || '%' THEN 2 
				ELSE 3 
			END,
			LENGTH(city_name) ASC
		LIMIT ?
	`, likePattern, q, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.CityEntry
	for rows.Next() {
		var item models.CityEntry
		if err := rows.Scan(&item.CityID, &item.CityName); err == nil {
			results = append(results, item)
		}
	}
	return results, nil
}

// ============================================================================
// APP SETTINGS & DYNAMIC MANAGERS (ХРАНЕНИЕ КОНФИГУРАЦИИ В БД)
// ============================================================================

func (s *SQLStorage) SaveAppSetting(ctx context.Context, companyID, key, value string) error {
	query := `
		INSERT INTO app_settings (company_id, setting_key, setting_val, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(company_id, setting_key) DO UPDATE SET
			setting_val = excluded.setting_val,
			updated_at = excluded.updated_at
	`
	_, err := s.db.ExecContext(ctx, query, companyID, key, value, time.Now())
	return err
}

func (s *SQLStorage) GetAppSetting(ctx context.Context, companyID, key string) (string, error) {
	query := `SELECT setting_val FROM app_settings WHERE company_id = ? AND setting_key = ?`
	var val string
	err := s.db.QueryRowContext(ctx, query, companyID, key).Scan(&val)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", err
	}
	return val, nil
}

func (s *SQLStorage) GetAllAppSettings(ctx context.Context, companyID string) (map[string]string, error) {
	query := `SELECT setting_key, setting_val FROM app_settings WHERE company_id = ?`
	rows, err := s.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err == nil {
			res[k] = v
		}
	}
	return res, nil
}

func (s *SQLStorage) GetCompanyManagers(ctx context.Context, companyID string) ([]models.ManagerConfig, error) {
	val, err := s.GetAppSetting(ctx, companyID, "desk_managers")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(val) != "" {
		var mgrs []models.ManagerConfig
		if err := json.Unmarshal([]byte(val), &mgrs); err == nil && len(mgrs) > 0 {
			return mgrs, nil
		}
	}

	// Дефолтные логисты/сотрудники, если в БД еще не заданы
	defaultMgrs := []models.ManagerConfig{
		{
			ID:        "sergey",
			Name:      "Сергей Смирнов",
			Role:      "Старший логист",
			Phone:     "+7 (916) 234-56-78",
			Email:     "smirnov@doclogista.ru",
			Telegram:  "@sergey_logist",
			Keyword:   "сергей",
			ContactID: "1",
			Status:    "active",
			Color:     "amber",
			MaxLoads:  25,
		},
		{
			ID:        "denis",
			Name:      "Денис Воронов",
			Role:      "Логист по негабариту",
			Phone:     "+7 (925) 345-67-89",
			Email:     "voronov@doclogista.ru",
			Telegram:  "@denis_freight",
			Keyword:   "денис",
			ContactID: "0",
			Status:    "duty",
			Color:     "emerald",
			MaxLoads:  20,
		},
		{
			ID:        "elena",
			Name:      "Елена Ковалева",
			Role:      "Диспетчер сборных грузов",
			Phone:     "+7 (903) 456-78-90",
			Email:     "kovaleva@doclogista.ru",
			Telegram:  "@elena_trans",
			Keyword:   "елена",
			ContactID: "2",
			Status:    "active",
			Color:     "purple",
			MaxLoads:  15,
		},
	}
	_ = s.SaveCompanyManagers(ctx, companyID, defaultMgrs)
	return defaultMgrs, nil
}

func (s *SQLStorage) SaveCompanyManagers(ctx context.Context, companyID string, managers []models.ManagerConfig) error {
	data, err := json.Marshal(managers)
	if err != nil {
		return err
	}
	return s.SaveAppSetting(ctx, companyID, "desk_managers", string(data))
}

// ============================================================================
// USER DAILY QUOTAS (СУТОЧНЫЕ ЛИМИТЫ ПОЛЬЗОВАТЕЛЕЙ В SQLITE)
// ============================================================================

func (s *SQLStorage) GetUserDailyQuota(ctx context.Context, userID, quotaDate string) (*models.UserDailyQuota, error) {
	if quotaDate == "" {
		quotaDate = time.Now().UTC().Format("2006-01-02")
	}
	var q models.UserDailyQuota
	err := s.db.QueryRowContext(ctx, `
		SELECT user_id, quota_date, published_count, updates_count, api_requests_count, updated_at
		FROM user_daily_quotas
		WHERE user_id = ? AND quota_date = ?
	`, userID, quotaDate).Scan(&q.UserID, &q.QuotaDate, &q.PublishedCount, &q.UpdatesCount, &q.APIRequestsCount, &q.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return &models.UserDailyQuota{
				UserID:           userID,
				QuotaDate:        quotaDate,
				PublishedCount:   0,
				UpdatesCount:     0,
				APIRequestsCount: 0,
				UpdatedAt:        time.Now().UTC(),
			}, nil
		}
		return nil, err
	}
	return &q, nil
}

func (s *SQLStorage) IncrementUserDailyQuota(ctx context.Context, userID, quotaDate, field string) (*models.UserDailyQuota, error) {
	if quotaDate == "" {
		quotaDate = time.Now().UTC().Format("2006-01-02")
	}
	now := time.Now().UTC()

	var query string
	switch field {
	case "publish":
		query = `
			INSERT INTO user_daily_quotas (user_id, quota_date, published_count, updates_count, api_requests_count, updated_at)
			VALUES (?, ?, 1, 0, 0, ?)
			ON CONFLICT(user_id, quota_date) DO UPDATE SET
				published_count = published_count + 1,
				updated_at = excluded.updated_at
		`
	case "update":
		query = `
			INSERT INTO user_daily_quotas (user_id, quota_date, published_count, updates_count, api_requests_count, updated_at)
			VALUES (?, ?, 0, 1, 0, ?)
			ON CONFLICT(user_id, quota_date) DO UPDATE SET
				updates_count = updates_count + 1,
				updated_at = excluded.updated_at
		`
	case "api_request":
		query = `
			INSERT INTO user_daily_quotas (user_id, quota_date, published_count, updates_count, api_requests_count, updated_at)
			VALUES (?, ?, 0, 0, 1, ?)
			ON CONFLICT(user_id, quota_date) DO UPDATE SET
				api_requests_count = api_requests_count + 1,
				updated_at = excluded.updated_at
		`
	default:
		return nil, fmt.Errorf("unknown quota field: %s", field)
	}

	_, err := s.db.ExecContext(ctx, query, userID, quotaDate, now)
	if err != nil {
		return nil, err
	}

	return s.GetUserDailyQuota(ctx, userID, quotaDate)
}

func (s *SQLStorage) GetUserDailyQuotaStatus(ctx context.Context, userID string, contactsCount int) (ati.DailyQuotaStatus, error) {
	today := time.Now().UTC().Format("2006-01-02")
	q, err := s.GetUserDailyQuota(ctx, userID, today)
	if err != nil {
		return ati.DailyQuotaStatus{}, err
	}

	if contactsCount <= 0 {
		contactsCount = 1
	}
	publishLimit := contactsCount * 500
	const updateLimit = 5000

	remPub := publishLimit - q.PublishedCount
	if remPub < 0 {
		remPub = 0
	}
	remUpd := updateLimit - q.UpdatesCount
	if remUpd < 0 {
		remUpd = 0
	}

	nowUTC := time.Now().UTC()
	nextMidnight := time.Date(nowUTC.Year(), nowUTC.Month(), nowUTC.Day()+1, 0, 0, 0, 0, time.UTC)

	return ati.DailyQuotaStatus{
		PublishedToday:   q.PublishedCount,
		DailyLimit:       publishLimit,
		Remaining:        remPub,
		UpdatesToday:     q.UpdatesCount,
		UpdatesLimit:     updateLimit,
		UpdatesRemaining: remUpd,
		ContactsCount:    contactsCount,
		APIRequestsToday: q.APIRequestsCount,
		ResetAtUTC:       nextMidnight,
	}, nil
}



