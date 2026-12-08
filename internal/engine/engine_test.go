// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/NRGdigital/nrg-rune-minter/internal/bitcoin"
	"github.com/NRGdigital/nrg-rune-minter/internal/config"
)

type recordedMint struct {
	prevTxID   string
	prevVout   uint32
	inputSats  int64
	feeSats    int64
	outputSats int64
	txid       string
}

type fakeBackend struct {
	mu         sync.Mutex
	health     *bitcoin.NetworkHealth
	utxos      []bitcoin.WorkerUTXO
	broadcasts []recordedMint
	seq        int
}

func (f *fakeBackend) Name() string {
	return "Fake RPC Backend"
}

func (f *fakeBackend) setHealth(h *bitcoin.NetworkHealth) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.health = h
}

func (f *fakeBackend) setUTXOs(utxos []bitcoin.WorkerUTXO) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := make([]bitcoin.WorkerUTXO, len(utxos))
	copy(cp, utxos)
	f.utxos = cp
}

func (f *fakeBackend) getBroadcasts() []recordedMint {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := make([]recordedMint, len(f.broadcasts))
	copy(cp, f.broadcasts)
	return cp
}

func (f *fakeBackend) Health(context.Context) (*bitcoin.NetworkHealth, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := *f.health
	return &cp, nil
}

func (f *fakeBackend) ListWorkerUTXOs(context.Context, string) ([]bitcoin.WorkerUTXO, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	cp := make([]bitcoin.WorkerUTXO, len(f.utxos))
	copy(cp, f.utxos)
	return cp, nil
}

func (f *fakeBackend) BuildAndSignMint(
	_ context.Context,
	prevTxID string,
	prevVout uint32,
	inputSats, feeSats int64,
	_ string,
	_ int,
) (*bitcoin.BuiltMintTx, error) {
	outSats := inputSats - feeSats
	if outSats < 546 {
		return nil, fmt.Errorf("output %d sats below 546-sat dust limit", outSats)
	}
	f.mu.Lock()
	f.seq++
	txid := fmt.Sprintf("%064x", f.seq)
	f.mu.Unlock()

	return &bitcoin.BuiltMintTx{
		TxID:       txid,
		RawHex:     "0200000000",
		VSize:      bitcoin.TargetMintVSize,
		Weight:     bitcoin.TargetMintWeight,
		FeeSats:    feeSats,
		OutputSats: outSats,
		LockTime:   1,
		Attempts:   1,
	}, nil
}

func (f *fakeBackend) BroadcastMint(_ context.Context, tx *bitcoin.BuiltMintTx) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	// Infer prevTxID/prevVout/inputSats by chaining from the most recent broadcast or initial UTXO.
	prevTxID := ""
	prevVout := uint32(0)
	if len(f.broadcasts) > 0 {
		last := f.broadcasts[len(f.broadcasts)-1]
		if last.outputSats == tx.OutputSats+tx.FeeSats {
			prevTxID = last.txid
		}
	}
	if prevTxID == "" && len(f.utxos) > 0 {
		prevTxID = f.utxos[0].TxID
		prevVout = f.utxos[0].Vout
	}
	f.broadcasts = append(f.broadcasts, recordedMint{
		prevTxID:   prevTxID,
		prevVout:   prevVout,
		inputSats:  tx.OutputSats + tx.FeeSats,
		feeSats:    tx.FeeSats,
		outputSats: tx.OutputSats,
		txid:       tx.TxID,
	})
	return tx.TxID, nil
}

func drainEvents(ch <-chan Event) []Event {
	var out []Event
	for {
		select {
		case ev := <-ch:
			out = append(out, ev)
		default:
			return out
		}
	}
}

func newTestConfig() *config.Config {
	cfg := config.DefaultConfig()
	cfg.WorkerAddress = "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
	cfg.RPCCookiePath = "/node/.cookie"
	return cfg
}

func TestEngineFeeCircuitBreakerTriggerAndRecovery(t *testing.T) {
	cfg := newTestConfig()
	cfg.MaxMempoolFeeSatVB = 0.15

	fb := &fakeBackend{
		health: &bitcoin.NetworkHealth{
			BackendName:    "Fake RPC",
			BlockHeight:    900000,
			MempoolMinSatV: 0.16,
		},
		utxos: []bitcoin.WorkerUTXO{
			{TxID: fmt.Sprintf("%064x", 1000), Vout: 0, AmountSats: 10000, Confirmations: 2},
		},
	}

	eng := New(cfg, fb)
	ctx := context.Background()

	// 1. Floor exceeds 0.15 sat/vB -> circuit breaker triggers, 0 broadcasts.
	eng.tick(ctx)
	events := drainEvents(eng.Events())
	sawFeePaused := false
	for _, ev := range events {
		if ev.State == StateFeePaused {
			sawFeePaused = true
		}
	}
	if !sawFeePaused {
		t.Fatalf("expected StateFeePaused event, got %+v", events)
	}
	if got := len(fb.getBroadcasts()); got != 0 {
		t.Fatalf("expected 0 broadcasts while circuit breaker active, got %d", got)
	}

	// 2. Floor drops to 0.12 sat/vB -> recovers and fires batch.
	fb.setHealth(&bitcoin.NetworkHealth{
		BackendName:    "Fake RPC",
		BlockHeight:    900001,
		MempoolMinSatV: 0.12,
	})
	eng.tick(ctx)
	_ = drainEvents(eng.Events())

	broadcasts := fb.getBroadcasts()
	if len(broadcasts) != 24 {
		t.Fatalf("expected 24 broadcasts after recovery, got %d", len(broadcasts))
	}
	last := broadcasts[len(broadcasts)-1]
	eng.mu.Lock()
	inFlight := eng.inFlightByTip[last.txid]
	totalFees := eng.totalFeeSats
	eng.mu.Unlock()
	if inFlight != 24 {
		t.Fatalf("expected inFlightByTip[%s] == 24, got %d", last.txid, inFlight)
	}
	if totalFees != 24*cfg.FeeSats {
		t.Fatalf("expected totalFeeSats == %d, got %d", 24*cfg.FeeSats, totalFees)
	}
}

func TestEngineWorkerReserveFloorAndDustProtection(t *testing.T) {
	t.Run("at_reserve_floor_600", func(t *testing.T) {
		cfg := newTestConfig()
		fb := &fakeBackend{
			health: &bitcoin.NetworkHealth{BlockHeight: 900000, MempoolMinSatV: 0.10},
			utxos:  []bitcoin.WorkerUTXO{{TxID: fmt.Sprintf("%064x", 1), Vout: 0, AmountSats: 600, Confirmations: 1}},
		}
		eng := New(cfg, fb)
		eng.tick(context.Background())
		events := drainEvents(eng.Events())
		if len(fb.getBroadcasts()) != 0 {
			t.Fatal("expected 0 broadcasts at 600-sat reserve floor")
		}
		if events[len(events)-1].State != StateNoFunds {
			t.Fatalf("expected StateNoFunds, got %s", events[len(events)-1].State)
		}
	})

	t.Run("below_min_eligible_614", func(t *testing.T) {
		cfg := newTestConfig()
		fb := &fakeBackend{
			health: &bitcoin.NetworkHealth{BlockHeight: 900000, MempoolMinSatV: 0.10},
			utxos:  []bitcoin.WorkerUTXO{{TxID: fmt.Sprintf("%064x", 2), Vout: 0, AmountSats: 614, Confirmations: 1}},
		}
		eng := New(cfg, fb)
		eng.tick(context.Background())
		events := drainEvents(eng.Events())
		if len(fb.getBroadcasts()) != 0 {
			t.Fatal("expected 0 broadcasts at 614 sats (< 615)")
		}
		if events[len(events)-1].State != StateNoFunds {
			t.Fatalf("expected StateNoFunds, got %s", events[len(events)-1].State)
		}
	})

	t.Run("exact_single_mint_615", func(t *testing.T) {
		cfg := newTestConfig()
		fb := &fakeBackend{
			health: &bitcoin.NetworkHealth{BlockHeight: 900000, MempoolMinSatV: 0.10},
			utxos:  []bitcoin.WorkerUTXO{{TxID: fmt.Sprintf("%064x", 3), Vout: 0, AmountSats: 615, Confirmations: 1}},
		}
		eng := New(cfg, fb)
		eng.tick(context.Background())
		_ = drainEvents(eng.Events())
		b := fb.getBroadcasts()
		if len(b) != 1 {
			t.Fatalf("expected exactly 1 broadcast for 615 sats, got %d", len(b))
		}
		if b[0].outputSats != 600 {
			t.Fatalf("expected outputSats == 600 (>= 546 dust limit), got %d", b[0].outputSats)
		}
	})

	t.Run("two_mints_then_reserve_630", func(t *testing.T) {
		cfg := newTestConfig()
		fb := &fakeBackend{
			health: &bitcoin.NetworkHealth{BlockHeight: 900000, MempoolMinSatV: 0.10},
			utxos:  []bitcoin.WorkerUTXO{{TxID: fmt.Sprintf("%064x", 4), Vout: 0, AmountSats: 630, Confirmations: 1}},
		}
		eng := New(cfg, fb)
		eng.tick(context.Background())
		_ = drainEvents(eng.Events())
		b := fb.getBroadcasts()
		if len(b) != 2 {
			t.Fatalf("expected 2 broadcasts for 630 sats, got %d", len(b))
		}
		if b[0].outputSats != 615 || b[1].outputSats != 600 {
			t.Fatalf("unexpected chaining outputs: %+v", b)
		}
	})

	t.Run("sub_dust_guard_546", func(t *testing.T) {
		cfg := newTestConfig()
		cfg.MinReserveSats = 545
		if err := cfg.Validate(); err == nil {
			t.Fatal("expected config.Validate to reject min_reserve_sats < 546")
		}
		pkScript, err := bitcoin.ValidateP2WPKHAddress(cfg.WorkerAddress)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := bitcoin.BuildUnsignedMintTx(fmt.Sprintf("%064x", 5), 0, 560, 15, pkScript, 0); err == nil {
			t.Fatal("expected BuildUnsignedMintTx to reject 545-sat output (< 546 dust)")
		}
	})
}

func TestEngineBatchDepth24AncestorCap(t *testing.T) {
	cfg := newTestConfig()
	seedTxID := fmt.Sprintf("%064x", 900)
	fb := &fakeBackend{
		health: &bitcoin.NetworkHealth{BlockHeight: 900000, MempoolMinSatV: 0.10},
		utxos:  []bitcoin.WorkerUTXO{{TxID: seedTxID, Vout: 1, AmountSats: 100000, Confirmations: 3}},
	}
	eng := New(cfg, fb)
	ctx := context.Background()

	// Tick 1: fires strictly 24 chained transactions on vout 0 after initial input.
	eng.tick(ctx)
	_ = drainEvents(eng.Events())
	b := fb.getBroadcasts()
	if len(b) != 24 {
		t.Fatalf("expected 24 broadcasts on tick 1, got %d", len(b))
	}
	for i, rec := range b {
		wantIn := int64(100000) - int64(i)*15
		if rec.inputSats != wantIn || rec.outputSats != wantIn-15 {
			t.Fatalf("tx %d sats mismatch: in=%d out=%d, want in=%d out=%d", i, rec.inputSats, rec.outputSats, wantIn, wantIn-15)
		}
		if i == 0 {
			if rec.prevTxID != seedTxID || rec.prevVout != 1 {
				t.Fatalf("tx 0 prev outpoint mismatch: %s:%d", rec.prevTxID, rec.prevVout)
			}
		} else if rec.prevTxID != b[i-1].txid || rec.prevVout != 0 {
			t.Fatalf("tx %d did not chain off vout 0 of tx %d", i, i-1)
		}
	}
	tip24 := b[23].txid
	if b[23].outputSats != 99640 {
		t.Fatalf("expected tip24 outputSats == 99640, got %d", b[23].outputSats)
	}

	eng.mu.Lock()
	inFlight := eng.inFlightByTip[tip24]
	totalFees := eng.totalFeeSats
	eng.mu.Unlock()
	if inFlight != 24 || totalFees != 360 {
		t.Fatalf("unexpected tracking: inFlight=%d totalFees=%d", inFlight, totalFees)
	}

	// Tick 2: tip24 still unconfirmed -> 0 new broadcasts, StateWaiting.
	fb.setUTXOs([]bitcoin.WorkerUTXO{{TxID: tip24, Vout: 0, AmountSats: 99640, Confirmations: 0}})
	eng.tick(ctx)
	events := drainEvents(eng.Events())
	if len(fb.getBroadcasts()) != 24 {
		t.Fatalf("expected no new broadcasts while tip24 unconfirmed, got total %d", len(fb.getBroadcasts()))
	}
	if events[len(events)-1].State != StateWaiting {
		t.Fatalf("expected StateWaiting while unconfirmed, got %s", events[len(events)-1].State)
	}

	// Tick 3: tip24 confirms -> confirmed event (+24), old tip deleted, next 24-tx wave fires.
	fb.setHealth(&bitcoin.NetworkHealth{BlockHeight: 900001, MempoolMinSatV: 0.10})
	fb.setUTXOs([]bitcoin.WorkerUTXO{{TxID: tip24, Vout: 0, AmountSats: 99640, Confirmations: 1}})
	eng.tick(ctx)
	events = drainEvents(eng.Events())

	sawConfirmed := false
	for _, ev := range events {
		if ev.Kind == "confirmed" && ev.ConfirmedDelta == 24 && ev.TotalConfirmed == 24 {
			sawConfirmed = true
		}
	}
	if !sawConfirmed {
		t.Fatalf("expected confirmed event with delta=24 total=24, got %+v", events)
	}
	if len(fb.getBroadcasts()) != 48 {
		t.Fatalf("expected 48 total broadcasts after second 24-tx wave, got %d", len(fb.getBroadcasts()))
	}
	eng.mu.Lock()
	_, oldStillPresent := eng.inFlightByTip[tip24]
	eng.mu.Unlock()
	if oldStillPresent {
		t.Fatalf("expected old confirmed tip %s to be deleted from inFlightByTip", tip24)
	}
}

func TestEngineSafePauseResumePreservesInFlightTracking(t *testing.T) {
	cfg := newTestConfig()
	seedTxID := fmt.Sprintf("%064x", 777)
	fb := &fakeBackend{
		health: &bitcoin.NetworkHealth{BlockHeight: 900000, MempoolMinSatV: 0.10},
		utxos:  []bitcoin.WorkerUTXO{{TxID: seedTxID, Vout: 0, AmountSats: 50000, Confirmations: 2}},
	}
	eng := New(cfg, fb)
	ctx := context.Background()

	// Tick 1: broadcast 24-tx wave.
	eng.tick(ctx)
	_ = drainEvents(eng.Events())
	b := fb.getBroadcasts()
	if len(b) != 24 {
		t.Fatalf("expected 24 broadcasts on tick 1, got %d", len(b))
	}
	tip1 := b[23].txid

	// Pause via TogglePause.
	if !eng.TogglePause() || !eng.IsPaused() {
		t.Fatal("expected TogglePause to enter paused state")
	}
	pauseEvents := drainEvents(eng.Events())
	if pauseEvents[len(pauseEvents)-1].State != StateUserPaused {
		t.Fatalf("expected StateUserPaused event, got %+v", pauseEvents)
	}

	// Tick 2: tip1 unconfirmed while paused -> 0 broadcasts, tracking preserved.
	fb.setUTXOs([]bitcoin.WorkerUTXO{{TxID: tip1, Vout: 0, AmountSats: b[23].outputSats, Confirmations: 0}})
	eng.tick(ctx)
	_ = drainEvents(eng.Events())
	if len(fb.getBroadcasts()) != 24 {
		t.Fatalf("expected 0 new broadcasts while paused, got total %d", len(fb.getBroadcasts()))
	}
	eng.mu.Lock()
	tracked := eng.inFlightByTip[tip1]
	eng.mu.Unlock()
	if tracked != 24 {
		t.Fatalf("expected inFlightByTip[%s] preserved as 24, got %d", tip1, tracked)
	}

	// Tick 3: tip1 confirms while paused -> reconciles confirmation, still broadcasts 0 new txs.
	fb.setHealth(&bitcoin.NetworkHealth{BlockHeight: 900001, MempoolMinSatV: 0.10})
	fb.setUTXOs([]bitcoin.WorkerUTXO{{TxID: tip1, Vout: 0, AmountSats: b[23].outputSats, Confirmations: 1}})
	eng.tick(ctx)
	events := drainEvents(eng.Events())
	if len(fb.getBroadcasts()) != 24 {
		t.Fatalf("expected 0 new broadcasts when confirmed while paused, got total %d", len(fb.getBroadcasts()))
	}
	sawConfirmed := false
	sawPaused := false
	for _, ev := range events {
		if ev.Kind == "confirmed" && ev.ConfirmedDelta == 24 && ev.TotalConfirmed == 24 {
			sawConfirmed = true
		}
		if ev.State == StateUserPaused {
			sawPaused = true
		}
	}
	if !sawConfirmed || !sawPaused {
		t.Fatalf("expected both confirmation reconciliation and StateUserPaused, got %+v", events)
	}
	eng.mu.Lock()
	remainingTips := len(eng.inFlightByTip)
	eng.mu.Unlock()
	if remainingTips != 0 {
		t.Fatalf("expected empty inFlightByTip after confirmation, got %d entries", remainingTips)
	}

	// Resume via TogglePause.
	if eng.TogglePause() || eng.IsPaused() {
		t.Fatal("expected TogglePause to resume")
	}
	resumeEvents := drainEvents(eng.Events())
	if resumeEvents[len(resumeEvents)-1].State != StateWaiting {
		t.Fatalf("expected StateWaiting on resume, got %+v", resumeEvents)
	}

	// Tick 4: resumes cleanly and broadcasts next 24-tx wave.
	eng.tick(ctx)
	_ = drainEvents(eng.Events())
	if len(fb.getBroadcasts()) != 48 {
		t.Fatalf("expected 48 total broadcasts after resume tick, got %d", len(fb.getBroadcasts()))
	}
}
