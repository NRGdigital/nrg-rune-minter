// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/NRGdigital/nrg-rune-minter/internal/bitcoin"
	"github.com/NRGdigital/nrg-rune-minter/internal/config"
	"github.com/NRGdigital/nrg-rune-minter/internal/engine"
	tea "github.com/charmbracelet/bubbletea"
)

type idleBackend struct{}

func (idleBackend) Name() string { return "test" }
func (idleBackend) Health(context.Context) (*bitcoin.NetworkHealth, error) {
	return nil, errors.New("offline")
}
func (idleBackend) ListWorkerUTXOs(context.Context, string) ([]bitcoin.WorkerUTXO, error) {
	return nil, nil
}
func (idleBackend) BuildAndSignMint(context.Context, string, uint32, int64, int64, string, int) (*bitcoin.BuiltMintTx, error) {
	return nil, nil
}
func (idleBackend) BroadcastMint(context.Context, *bitcoin.BuiltMintTx) (string, error) {
	return "", nil
}

func TestFeeModalWarningConfirmationAndRunway(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.WorkerAddress = "test"
	eng := engine.New(cfg, idleBackend{})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := NewApp("test", cfg, eng, ctx, cancel)
	m.workers = []bitcoin.WorkerUTXO{{TxID: "123", AmountSats: 660, Confirmations: 1}}
	if !strings.Contains(m.renderWorkersPanel(), "~4") {
		t.Fatal("initial runway missing")
	}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	m = updated.(AppModel)
	m.feeInputs[0].SetValue("126 sats")
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(AppModel)
	if !m.feeEditing || !m.feeConfirm || !strings.Contains(m.feeMessage, "Warning") {
		t.Fatalf("expected confirmation: %+v", m)
	}
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(AppModel)
	if m.feeEditing || m.cfg.FeeSats != 126 {
		t.Fatal("fee was not applied")
	}
	if !strings.Contains(m.renderWorkersPanel(), "~0") {
		t.Fatal("runway not recalculated")
	}
	if cfg.FeeSats != 15 {
		t.Fatal("shared configuration mutated")
	}
}

func TestDashboardFitsStandardTerminal(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.WorkerAddress = "test"
	m := NewApp("test", cfg, engine.New(cfg, idleBackend{}), context.Background(), func() {})
	m.width, m.height = 80, 24
	m.sessionHint = sessionHint(func(string) string { return "" }, func() (string, error) { return "", nil })
	view := m.View()
	if !strings.Contains(view, "NRG Rune Minter") || !strings.Contains(view, "tmux attach -t rune-tui") {
		t.Fatalf("title or reopen command clipped: %s", view)
	}
	if len(strings.Split(view, "\n")) > 24 {
		t.Fatal("dashboard exceeds terminal height")
	}
}

func TestCompactDashboardPreservesHeaderAndTmuxHint(t *testing.T) {
	for _, height := range []int{15, 23, 24, 30} {
		cfg := config.DefaultConfig()
		cfg.WorkerAddress = "test"
		m := NewApp("test", cfg, engine.New(cfg, idleBackend{}), context.Background(), func() {})
		m.width, m.height = 80, height
		m.sessionHint = sessionHint(func(key string) string {
			if key == "TMUX" {
				return "1"
			}
			return ""
		}, func() (string, error) { return "rune-tui", nil })
		for i := 0; i < 6; i++ {
			m.workers = append(m.workers, bitcoin.WorkerUTXO{TxID: "123456789abcdef", AmountSats: 1000, Confirmations: 1})
		}
		view := m.View()
		if !strings.Contains(view, "NRG Rune Minter") || !strings.Contains(view, "tmux attach -t rune-tui") {
			t.Errorf("height %d: header or hint clipped: %s", height, view)
		}
		if len(strings.Split(view, "\n")) > height {
			t.Errorf("height %d: too many lines", height)
		}
	}
}

func TestFeeModalEscapeDoesNotChangePauseOrFee(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.WorkerAddress = "test"
	eng := engine.New(cfg, idleBackend{})
	m := NewApp("test", cfg, eng, context.Background(), func() {})
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f")})
	m = updated.(AppModel)
	m.feeInputs[0].SetValue("100 sats")
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(AppModel)
	if m.feeEditing || m.cfg.FeeSats != 15 || eng.IsPaused() {
		t.Fatal("cancelling fee editor changed monitoring or fee")
	}
}
