// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NRGdigital/nrg-rune-minter/internal/config"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	tea "github.com/charmbracelet/bubbletea"
)

func TestWizardSavesRPCConfigThroughEnterFlow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.test")
	m := NewWizard(path)
	address, err := btcutil.NewAddressWitnessPubKeyHash(make([]byte, 20), &chaincfg.MainNetParams)
	if err != nil {
		t.Fatal(err)
	}
	m.inputs[2].SetValue(address.EncodeAddress())
	m.inputs[5].SetValue("/node/.cookie")
	for i := 0; i < len(m.inputs); i++ {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		m = next.(WizardModel)
	}
	cfg, done := m.Result()
	if !done || cfg == nil || m.errMsg != "" {
		t.Fatalf("wizard did not finish: done=%v error=%q", done, m.errMsg)
	}
	loaded, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Mode != config.ModeRPC || loaded.WorkerAddress != address.EncodeAddress() || loaded.RPCCookiePath != "/node/.cookie" {
		t.Fatal("wizard saved incorrect Core connection settings")
	}
	if view := m.View(); strings.Contains(view, "Standalone") || strings.Contains(view, "Import WIF") {
		t.Fatal("wizard still offers removed setup options")
	}
}

func TestWizardRejectsInvalidAddressWithoutSaving(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.test")
	m := NewWizard(path)
	m.inputs[2].SetValue("not-an-address")
	next, _ := m.submitFields()
	m = next.(WizardModel)
	if _, done := m.Result(); done || m.errMsg == "" {
		t.Fatal("wizard accepted an invalid worker address")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("invalid wizard created a config: %v", err)
	}
}

func TestWizardEscapeCancelsWithoutSaving(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.test")
	m := NewWizard(path)
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = next.(WizardModel)
	if _, done := m.Result(); done || !m.cancelled {
		t.Fatal("Escape did not cancel the setup")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("cancelled wizard created a config: %v", err)
	}
}
