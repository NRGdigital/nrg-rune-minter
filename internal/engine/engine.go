// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/NRGdigital/nrg-rune-minter/internal/bitcoin"
	"github.com/NRGdigital/nrg-rune-minter/internal/config"
)

type State string

const (
	StateInitializing State = "INITIALIZING"
	StateWaiting      State = "WAITING_FOR_BLOCK"
	StateGrinding     State = "GRINDING_AND_BROADCASTING"
	StateFeePaused    State = "FEE_GATE_PAUSED"
	StateUserPaused   State = "PAUSED_BY_USER"
	StateNoFunds      State = "AWAITING_FUNDING"
	StateError        State = "BACKEND_ERROR"
)

// Event is pushed asynchronously from the minting engine to the Bubble Tea dashboard.
type Event struct {
	Time           time.Time
	Kind           string // "health", "log", "progress", "confirmed", "state", "error"
	Message        string
	State          State
	Health         *bitcoin.NetworkHealth
	Workers        []bitcoin.WorkerUTXO
	ActiveWorkerID string
	BatchDone      int
	BatchTotal     int
	LastTxID       string
	LastVSize      int
	LastLockTime   uint32
	ConfirmedDelta int
	TotalConfirmed int
	InFlightCount  int
	TotalFeeSats   int64
	WalletTotals   *bitcoin.WalletTotals
}

// Engine manages polling, circuit-breaking, and chaining 24-tx Runes waves safely.
type Engine struct {
	cfg     *config.Config
	backend bitcoin.Backend
	events  chan Event

	mu                sync.Mutex
	tickMu            sync.Mutex
	feeSats           int64
	maxMempoolFee     float64
	walletTotals      *bitcoin.WalletTotals
	historyAttempted  bool
	historyValid      bool
	historyHeight     int64
	historyRetryAfter time.Time
	paused            bool
	inFlightByTip     map[string]int // unconfirmed tip txid -> mint count in that chain
	totalConfirmed    int
	totalFeeSats      int64
	lastBlockHeight   int64
}

func New(cfg *config.Config, backend bitcoin.Backend) *Engine {
	return &Engine{
		cfg:           cfg,
		backend:       backend,
		events:        make(chan Event, 128),
		inFlightByTip: make(map[string]int),
		feeSats:       cfg.FeeSats,
		maxMempoolFee: cfg.MaxMempoolFeeSatVB,
	}
}

// SetTargetFee changes future mint attempts without mutating shared configuration.
func (e *Engine) SetTargetFee(fee int64, maxMempool float64) error {
	if _, err := config.ValidateFee(fee); err != nil {
		return err
	}
	c := *e.cfg
	c.FeeSats, c.MaxMempoolFeeSatVB = fee, maxMempool
	if err := c.Validate(); err != nil {
		return err
	}
	e.mu.Lock()
	e.feeSats, e.maxMempoolFee = fee, maxMempool
	e.mu.Unlock()
	return nil
}

func (e *Engine) targetFee() (int64, float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.feeSats, e.maxMempoolFee
}

func (e *Engine) Events() <-chan Event {
	return e.events
}

func (e *Engine) TogglePause() bool {
	e.mu.Lock()
	e.paused = !e.paused
	p := e.paused
	e.mu.Unlock()
	if p {
		e.emit(Event{Kind: "state", State: StateUserPaused, Message: "Minting paused by operator (safe stop)"})
	} else {
		e.emit(Event{Kind: "state", State: StateWaiting, Message: "Minting resumed by operator"})
	}
	return p
}

func (e *Engine) IsPaused() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.paused
}

func (e *Engine) emit(ev Event) {
	if ev.Time.IsZero() {
		ev.Time = time.Now()
	}
	e.mu.Lock()
	ev.TotalConfirmed = e.totalConfirmed
	ev.TotalFeeSats = e.totalFeeSats
	if e.walletTotals != nil {
		totals := *e.walletTotals
		ev.WalletTotals = &totals
	}
	inFlight := 0
	for _, n := range e.inFlightByTip {
		inFlight += n
	}
	ev.InFlightCount = inFlight
	e.mu.Unlock()

	select {
	case e.events <- ev:
	default:
		// Drop oldest non-critical tick if UI is momentarily busy
	}
}

// Run executes the continuous poll-and-mint loop until ctx is cancelled.
func (e *Engine) Run(ctx context.Context) {
	e.emit(Event{Kind: "log", State: StateInitializing, Message: fmt.Sprintf("Connecting to %s...", e.backend.Name())})
	e.tick(ctx)

	interval := time.Duration(e.cfg.PollIntervalSec) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.tick(ctx)
		}
	}
}

// TriggerCheck runs an immediate one-shot status/health probe (used by the [T] hotkey).
func (e *Engine) TriggerCheck(ctx context.Context) {
	go e.tick(ctx)
}

func (e *Engine) tick(ctx context.Context) {
	e.tickMu.Lock()
	defer e.tickMu.Unlock()
	health, err := e.backend.Health(ctx)
	if err != nil {
		e.emit(Event{Kind: "error", State: StateError, Message: fmt.Sprintf("Health check failed: %v", err)})
		return
	}

	if history, ok := e.backend.(interface {
		WalletMintTotals(context.Context) (bitcoin.WalletTotals, error)
	}); ok && (!e.historyAttempted || health.BlockHeight != e.historyHeight || (!e.historyValid && !time.Now().Before(e.historyRetryAfter))) {
		e.historyAttempted = true
		e.historyHeight = health.BlockHeight
		totals, historyErr := history.WalletMintTotals(ctx)
		if historyErr != nil {
			e.historyValid = false
			e.historyRetryAfter = time.Now().Add(2 * time.Minute)
			e.mu.Lock()
			e.walletTotals = nil
			e.mu.Unlock()
			e.emit(Event{Kind: "error", Message: fmt.Sprintf("Wallet history refresh failed: %v", historyErr)})
		} else {
			e.historyValid = true
			e.mu.Lock()
			e.walletTotals = &totals
			e.mu.Unlock()
		}
	}

	utxos, err := e.backend.ListWorkerUTXOs(ctx, e.cfg.WorkerAddress)
	if err != nil {
		e.emit(Event{Kind: "error", State: StateError, Health: health, Message: fmt.Sprintf("UTXO scan failed: %v", err)})
		return
	}

	// Detect newly confirmed in-flight chains
	confirmedDelta := 0
	e.mu.Lock()
	for _, u := range utxos {
		if u.Confirmations >= 1 {
			if count, ok := e.inFlightByTip[u.TxID]; ok {
				confirmedDelta += count
				e.totalConfirmed += count
				delete(e.inFlightByTip, u.TxID)
			}
		}
	}
	blockAdvanced := e.lastBlockHeight > 0 && health.BlockHeight > e.lastBlockHeight
	e.lastBlockHeight = health.BlockHeight
	paused := e.paused
	e.mu.Unlock()

	e.emit(Event{
		Kind:    "health",
		Health:  health,
		Workers: utxos,
	})

	if confirmedDelta > 0 {
		msg := fmt.Sprintf("BLOCK %d MINED! +%d UNCOMMON•GOODS confirmed on-chain", health.BlockHeight, confirmedDelta)
		e.emit(Event{
			Kind:           "confirmed",
			Health:         health,
			Workers:        utxos,
			ConfirmedDelta: confirmedDelta,
			Message:        msg,
		})
		e.notifyTelegram(ctx, msg)
	} else if blockAdvanced {
		e.emit(Event{
			Kind:    "log",
			Message: fmt.Sprintf("New block %d detected (mempool floor %.3f sat/vB)", health.BlockHeight, health.MempoolMinSatV),
		})
	}

	if paused {
		e.emit(Event{Kind: "state", State: StateUserPaused})
		return
	}

	// Circuit breaker: pause automatically when organic fees exceed configured threshold
	fee, maxMempool := e.targetFee()
	if health.MempoolMinSatV > maxMempool {
		e.emit(Event{
			Kind:    "state",
			State:   StateFeePaused,
			Message: fmt.Sprintf("Fee circuit breaker active: floor %.3f > max %.3f sat/vB", health.MempoolMinSatV, maxMempool),
		})
		return
	}

	// Find confirmed worker UTXOs above dust/reserve threshold
	minEligible := e.cfg.MinReserveSats + fee
	var ready []bitcoin.WorkerUTXO
	hasUnconfirmed := false
	for _, u := range utxos {
		if u.Confirmations == 0 {
			hasUnconfirmed = true
			continue
		}
		if u.AmountSats >= minEligible {
			ready = append(ready, u)
		}
	}

	if len(ready) == 0 {
		if hasUnconfirmed {
			e.emit(Event{Kind: "state", State: StateWaiting})
		} else {
			e.emit(Event{
				Kind:    "state",
				State:   StateNoFunds,
				Message: fmt.Sprintf("Fund %s with >= %d sats to start minting", e.cfg.WorkerAddress, minEligible),
			})
		}
		return
	}

	// Fire a chained batch for each confirmed worker UTXO
	for _, worker := range ready {
		if ctx.Err() != nil || e.IsPaused() {
			return
		}
		e.fireWorkerBatch(ctx, worker, health.MempoolMinSatV)
	}

	// Refresh UTXOs after broadcasting
	if updated, err := e.backend.ListWorkerUTXOs(ctx, e.cfg.WorkerAddress); err == nil {
		e.emit(Event{Kind: "health", Health: health, Workers: updated, State: StateWaiting})
	} else {
		e.emit(Event{Kind: "state", State: StateWaiting})
	}
}

func (e *Engine) fireWorkerBatch(ctx context.Context, worker bitcoin.WorkerUTXO, mempoolFloor float64) {
	fee, _ := e.targetFee()
	maxByBalance := int((worker.AmountSats - e.cfg.MinReserveSats) / fee)
	targetCount := e.cfg.BatchDepth
	if maxByBalance < targetCount {
		targetCount = maxByBalance
	}
	if targetCount <= 0 {
		return
	}

	shortID := worker.TxID
	if len(shortID) > 10 {
		shortID = shortID[:10]
	}

	e.emit(Event{
		Kind:           "state",
		State:          StateGrinding,
		ActiveWorkerID: shortID,
		BatchDone:      0,
		BatchTotal:     targetCount,
		Message:        fmt.Sprintf("Worker %s... confirmed (%d sats) -> starting %d-tx batch @ %d sats/mint", shortID, worker.AmountSats, targetCount, fee),
	})

	curTxID := worker.TxID
	curVout := worker.Vout
	curSats := worker.AmountSats
	broadcasted := 0

	for i := 1; i <= targetCount; i++ {
		if ctx.Err() != nil || e.IsPaused() {
			break
		}
		var limit float64
		fee, limit = e.targetFee()
		if mempoolFloor > limit {
			e.emit(Event{Kind: "state", State: StateFeePaused, Message: "Fee circuit breaker changed during batch"})
			break
		}
		if curSats < e.cfg.MinReserveSats+fee {
			break
		}
		built, err := e.backend.BuildAndSignMint(
			ctx, curTxID, curVout, curSats, fee, e.cfg.WorkerAddress, e.cfg.MaxGrindAttempts,
		)
		if err != nil {
			e.emit(Event{Kind: "error", Message: fmt.Sprintf("Sign/grind stopped at %d/%d: %v", i, targetCount, err)})
			break
		}

		txid, err := e.backend.BroadcastMint(ctx, built)
		if err != nil {
			e.emit(Event{Kind: "error", Message: fmt.Sprintf("Broadcast stopped at %d/%d: %v", i, targetCount, err)})
			break
		}

		broadcasted++
		curTxID = txid
		curVout = 0
		curSats = built.OutputSats

		e.mu.Lock()
		e.totalFeeSats += built.FeeSats
		if e.walletTotals != nil {
			e.walletTotals.InFlight++
			e.walletTotals.FeeSats += built.FeeSats
		}
		e.mu.Unlock()

		e.emit(Event{
			Kind:           "progress",
			State:          StateGrinding,
			ActiveWorkerID: shortID,
			BatchDone:      broadcasted,
			BatchTotal:     targetCount,
			LastTxID:       txid,
			LastVSize:      built.VSize,
			LastLockTime:   built.LockTime,
			Message:        fmt.Sprintf("Broadcast %d/%d | %s... | %d vB (%d sats, locktime=%d)", broadcasted, targetCount, txid[:12], built.VSize, built.FeeSats, built.LockTime),
		})
	}

	if broadcasted > 0 {
		e.mu.Lock()
		e.inFlightByTip[curTxID] = broadcasted
		e.mu.Unlock()
		e.emit(Event{
			Kind:    "log",
			State:   StateWaiting,
			Message: fmt.Sprintf("Batch complete: %d in-flight off tip %s... (%d sats remaining)", broadcasted, curTxID[:12], curSats),
		})
	}
}

func (e *Engine) notifyTelegram(ctx context.Context, text string) {
	if e.cfg.TelegramBotTok == "" || e.cfg.TelegramChatID == "" {
		return
	}
	client, err := bitcoin.NewHTTPClient(e.cfg.TorForTelegram, e.cfg.TorSOCKS5, 12*time.Second)
	if err != nil {
		return
	}
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", e.cfg.TelegramBotTok)
	form := url.Values{}
	form.Set("chat_id", e.cfg.TelegramChatID)
	form.Set("text", "[NRG Rune Minter] "+text)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return
	}
	req.URL.RawQuery = form.Encode()
	resp, err := client.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
}
