package ati

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"
)

// RadarEventType тип события радара
type RadarEventType string

const (
	EventNewResponse     RadarEventType = "new_response"      // Новый отклик перевозчика
	EventNewCounterOffer RadarEventType = "new_counter_offer" // Встречное предложение по цене
	EventNewOwnerCargo   RadarEventType = "new_owner_cargo"   // Заказчик выставил новый груз
	EventOwnerCargoDelta RadarEventType = "owner_cargo_delta" // Изменилась ставка заказчика
)

// RadarEvent событие, отправляемое на клиент
type RadarEvent struct {
	Type      RadarEventType `json:"type"`
	CompanyID string         `json:"company_id"`
	Title     string         `json:"title"`
	Message   string         `json:"message"`
	Payload   interface{}    `json:"payload"`
	CreatedAt time.Time      `json:"created_at"`
}

// DualRadarService двухконтурный сервис фонового мониторинга биржи
type DualRadarService struct {
	client       ATIClient
	eventsChan   chan RadarEvent
	activeRadars map[string]context.CancelFunc
	stateHashes  map[string]string // key: "companyID:loadID" or "companyID:ownerID"
	mu           sync.RWMutex
}

func NewDualRadarService(client ATIClient) *DualRadarService {
	return &DualRadarService{
		client:       client,
		eventsChan:   make(chan RadarEvent, 1000),
		activeRadars: make(map[string]context.CancelFunc),
		stateHashes:  make(map[string]string),
	}
}

// Events возвращает канал событий для подписки WebSocket Hub
func (r *DualRadarService) Events() <-chan RadarEvent {
	return r.eventsChan
}

// StartRadar запускает два независимых контура мониторинга для компании
func (r *DualRadarService) StartRadar(companyID, token string, responseInterval, ownerInterval time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Если уже запущен, останавливаем старый
	if cancel, exists := r.activeRadars[companyID]; exists {
		cancel()
	}

	ctx, cancel := context.WithCancel(context.Background())
	r.activeRadars[companyID] = cancel

	if responseInterval < 30*time.Second {
		responseInterval = 60 * time.Second
	}
	if ownerInterval < 1*time.Minute {
		ownerInterval = 3 * time.Minute
	}

	log.Printf("[Radar] Starting dual radar for company %s (Response: %v, Owner: %v)", companyID, responseInterval, ownerInterval)

	// Контур 1: Response Radar
	go r.runResponseRadar(ctx, companyID, token, responseInterval)

	// Контур 2: Owner Radar
	go r.runOwnerRadar(ctx, companyID, token, ownerInterval)
}

// StopRadar останавливает мониторинг компании (отмена контекста)
func (r *DualRadarService) StopRadar(companyID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if cancel, exists := r.activeRadars[companyID]; exists {
		cancel()
		delete(r.activeRadars, companyID)
		log.Printf("[Radar] Stopped radar for company %s", companyID)
	}
}

// IsRunning возвращает true, если фоновый радар компании сейчас активен
func (r *DualRadarService) IsRunning(companyID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, exists := r.activeRadars[companyID]
	return exists
}

// StopAll останавливает все работающие радары всех компаний (для graceful shutdown)
func (r *DualRadarService) StopAll() {
	r.mu.Lock()
	defer r.mu.Unlock()

	for companyID, cancel := range r.activeRadars {
		cancel()
		log.Printf("[Radar] Stopped radar for company %s", companyID)
	}
	r.activeRadars = make(map[string]context.CancelFunc)
}

// PollOnceResponse выполняет одну итерацию проверки откликов
func (r *DualRadarService) PollOnceResponse(ctx context.Context, companyID, token string) ([]RadarEvent, error) {
	loads, err := r.client.GetMyLoadsDetailed(ctx, token)
	if err != nil {
		return nil, err
	}
	return r.CheckResponsesForLoads(ctx, companyID, token, loads)
}

// CheckResponsesForLoads опрашивает отклики и торги СТРОГО для грузов, у которых ResponseCount > 0 или OfferCount > 0.
// Если у грузов нет откликов, дочерние внешние запросы к ATI.SU НЕ ВЫЗЫВАЮТСЯ (0 запросов вместо N*2).
func (r *DualRadarService) CheckResponsesForLoads(ctx context.Context, companyID, token string, loads []RawATILoad) ([]RadarEvent, error) {
	newEvents := []RadarEvent{}

	type candidate struct {
		loadID    string
		hasResp   bool
		hasOffers bool
	}
	var candidates []candidate
	for _, ld := range loads {
		hasR := ld.ResponseCount > 0
		hasO := ld.OfferCount > 0
		if hasR || hasO {
			candidates = append(candidates, candidate{
				loadID:    ld.ID,
				hasResp:   hasR,
				hasOffers: hasO,
			})
		}
	}

	// Если ни у одного груза нет откликов — завершаем сразу без лишних сетевых вызовов
	if len(candidates) == 0 {
		return newEvents, nil
	}

	// Защитный потолок: не более 5 активных грузов за одну итерацию
	if len(candidates) > 5 {
		candidates = candidates[:5]
	}

	for _, cand := range candidates {
		if ctx.Err() != nil {
			break
		}

		// 1. Проверяем отклики только если они физически есть на бирже
		if cand.hasResp {
			resps, err := r.client.GetResponses(ctx, token, cand.loadID)
			if err == nil && len(resps) > 0 {
				hashKey := fmt.Sprintf("%s:resp:%s", companyID, cand.loadID)
				currHash := computeHash(resps)

				r.mu.Lock()
				prevHash, seen := r.stateHashes[hashKey]
				r.stateHashes[hashKey] = currHash
				r.mu.Unlock()

				if seen && prevHash != currHash {
					newest := resps[len(resps)-1]
					evt := RadarEvent{
						Type:      EventNewResponse,
						CompanyID: companyID,
						Title:     "Новый отклик перевозчика",
						Message:   fmt.Sprintf("По заявке %s поступил новый отклик от %s на сумму %.0f ₽", cand.loadID, newest.CarrierName, newest.PriceNDS),
						Payload:   newest,
						CreatedAt: time.Now(),
					}
					newEvents = append(newEvents, evt)
				}
			}
		}

		// 2. Проверяем встречные торги только если они есть
		if cand.hasOffers {
			offers, err := r.client.GetCounterOffers(ctx, token, cand.loadID)
			if err == nil && len(offers) > 0 {
				hashKey := fmt.Sprintf("%s:offer:%s", companyID, cand.loadID)
				currHash := computeHash(offers)

				r.mu.Lock()
				prevHash, seen := r.stateHashes[hashKey]
				r.stateHashes[hashKey] = currHash
				r.mu.Unlock()

				if seen && prevHash != currHash {
					newestOffer := offers[len(offers)-1]
					evt := RadarEvent{
						Type:      EventNewCounterOffer,
						CompanyID: companyID,
						Title:     "Встречное предложение (Торги)",
						Message:   fmt.Sprintf("По заявке %s перевозчик %s предложил ставку %.0f ₽", cand.loadID, newestOffer.CarrierName, newestOffer.Price),
						Payload:   newestOffer,
						CreatedAt: time.Now(),
					}
					newEvents = append(newEvents, evt)
				}
			}
		}
	}

	return newEvents, nil
}

func (r *DualRadarService) runResponseRadar(ctx context.Context, companyID, token string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Первичный опрос сразу при старте
	events, _ := r.PollOnceResponse(ctx, companyID, token)
	for _, ev := range events {
		r.emit(ev)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			evs, err := r.PollOnceResponse(ctx, companyID, token)
			if err != nil {
				log.Printf("[Radar Error] Response poll failed for company %s: %v", companyID, err)
				continue
			}
			for _, ev := range evs {
				r.emit(ev)
			}
		}
	}
}

func (r *DualRadarService) runOwnerRadar(ctx context.Context, companyID, token string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// В боевом режиме опрашиваются сохраненные AtiID из tracked_cargo_owners
			// Пока список пуст, запросы к внешнему API биржи не отправляются (защита от лимитов)
			continue
		}
	}
}

func (r *DualRadarService) emit(ev RadarEvent) {
	select {
	case r.eventsChan <- ev:
	default:
		log.Printf("[Radar Warning] Events channel full, dropped event %s", ev.Type)
	}
}

func computeHash(v interface{}) string {
	bytes, _ := json.Marshal(v)
	h := sha256.Sum256(bytes)
	return hex.EncodeToString(h[:])
}
