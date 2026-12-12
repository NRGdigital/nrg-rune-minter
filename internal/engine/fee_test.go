// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"context"
	"fmt"
	"testing"

	"github.com/NRGdigital/nrg-rune-minter/internal/bitcoin"
)

func TestLiveFeeChangesEligibilityAndRunway(t *testing.T) {
	cfg := newTestConfig()
	fb := &fakeBackend{health: &bitcoin.NetworkHealth{BlockHeight: 1, MempoolMinSatV: 0.1}, utxos: []bitcoin.WorkerUTXO{{TxID: fmt.Sprintf("%064x", 1), AmountSats: 660, Confirmations: 1}}}
	e := New(cfg, fb)
	if err := e.SetTargetFee(30, 0.15); err != nil {
		t.Fatal(err)
	}
	e.tick(context.Background())
	if got := fb.getBroadcasts(); len(got) != 2 || got[0].feeSats != 30 || got[1].outputSats != 600 {
		t.Fatalf("unexpected broadcasts: %+v", got)
	}
	if err := e.SetTargetFee(10001, 0.15); err == nil {
		t.Fatal("expected hard cap")
	}
}

func TestStartPausedPreventsFirstTickBroadcast(t *testing.T) {
	cfg := newTestConfig()
	fb := &fakeBackend{health: &bitcoin.NetworkHealth{BlockHeight: 1, MempoolMinSatV: 0.1}, utxos: []bitcoin.WorkerUTXO{{TxID: fmt.Sprintf("%064x", 1), AmountSats: 1000, Confirmations: 1}}}
	e := New(cfg, fb)
	e.TogglePause()
	e.tick(context.Background())
	if len(fb.getBroadcasts()) != 0 {
		t.Fatal("paused engine broadcast on initial tick")
	}
}
