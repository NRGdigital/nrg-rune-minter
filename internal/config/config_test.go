// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRejectsLegacyAPIConfigWithoutRewriting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.test")
	original := []byte(`{"mode":"api","private_wif":"fixture-only","worker_address":"bc1qfixture"}`)
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "Bitcoin Core RPC only") {
		t.Fatalf("expected actionable unsupported-mode error, got %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, original) {
		t.Fatal("loading an unsupported config changed the original wallet data")
	}
}

func TestRPCConfigRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.test")
	cfg := DefaultConfig()
	cfg.WorkerAddress = "bc1qfixture"
	cfg.RPCCookiePath = "/node/.cookie"
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if *loaded != *cfg {
		t.Fatal("RPC settings changed during save/load")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{"private_wif", "api_base_url", "use_tor"} {
		if bytes.Contains(raw, []byte(removed)) {
			t.Fatalf("RPC config contains removed field %q", removed)
		}
	}
}
