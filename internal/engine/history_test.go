// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package engine

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/NRGdigital/nrg-rune-minter/internal/bitcoin"
)

type historyBackend struct {
	*fakeBackend
	calls  int
	totals bitcoin.WalletTotals
	err    error
}

func (b *historyBackend) WalletMintTotals(context.Context) (bitcoin.WalletTotals, error) {
	b.calls++
	return b.totals, b.err
}

func TestHistoryScansOnStartupAndHeightChange(t *testing.T) {
	b := &historyBackend{fakeBackend: &fakeBackend{health: &bitcoin.NetworkHealth{BlockHeight: 100, MempoolMinSatV: 0.1}}, totals: bitcoin.WalletTotals{Confirmed: 4}}
	e := New(newTestConfig(), b)
	for i := 0; i < 4; i++ {
		e.tick(context.Background())
	}
	if b.calls != 1 {
		t.Fatalf("history scanned %d times at unchanged height", b.calls)
	}
	b.setHealth(&bitcoin.NetworkHealth{BlockHeight: 101, MempoolMinSatV: 0.1})
	e.tick(context.Background())
	if b.calls != 2 {
		t.Fatalf("height change did not refresh history: %d", b.calls)
	}
	b.setHealth(&bitcoin.NetworkHealth{BlockHeight: 99, MempoolMinSatV: 0.1})
	e.tick(context.Background())
	if b.calls != 3 {
		t.Fatalf("height decrease did not refresh history: %d", b.calls)
	}
}

func TestHistoryFailureRetriesWithBackoff(t *testing.T) {
	b := &historyBackend{fakeBackend: &fakeBackend{health: &bitcoin.NetworkHealth{BlockHeight: 100}}, err: errors.New("offline")}
	e := New(newTestConfig(), b)
	e.tick(context.Background())
	e.tick(context.Background())
	if b.calls != 1 {
		t.Fatalf("failure retried immediately: %d", b.calls)
	}
	b.err = nil
	e.historyRetryAfter = time.Now().Add(-time.Second)
	e.tick(context.Background())
	if b.calls != 2 || !e.historyValid {
		t.Fatalf("history was not retried: %d", b.calls)
	}
}

func TestHistoryTotalsIncludeNewLocalMintsBetweenBlocks(t *testing.T) {
	cfg := newTestConfig()
	cfg.BatchDepth = 1
	b := &historyBackend{fakeBackend: &fakeBackend{health: &bitcoin.NetworkHealth{BlockHeight: 100, MempoolMinSatV: 0.1}, utxos: []bitcoin.WorkerUTXO{{TxID: fmt.Sprintf("%064x", 1), AmountSats: 615, Confirmations: 1}}}, totals: bitcoin.WalletTotals{Confirmed: 4, FeeSats: 60}}
	e := New(cfg, b)
	e.tick(context.Background())
	if e.walletTotals == nil || *e.walletTotals != (bitcoin.WalletTotals{Confirmed: 4, InFlight: 1, FeeSats: 75}) {
		t.Fatalf("unexpected wallet totals: %+v", e.walletTotals)
	}
	b.setUTXOs(nil)
	e.tick(context.Background())
	if b.calls != 1 || e.walletTotals.InFlight != 1 {
		t.Fatalf("unexpected rescan or lost pending mint: calls=%d totals=%+v", b.calls, e.walletTotals)
	}
	b.totals = bitcoin.WalletTotals{Confirmed: 5, FeeSats: 75}
	b.setHealth(&bitcoin.NetworkHealth{BlockHeight: 101, MempoolMinSatV: 0.1})
	e.tick(context.Background())
	if b.calls != 2 || *e.walletTotals != b.totals {
		t.Fatalf("block refresh did not reconcile totals: %+v", e.walletTotals)
	}
}
