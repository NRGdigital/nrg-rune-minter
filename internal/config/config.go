// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	ModeRPC = "rpc"
	ModeAPI = "api"

	DonationAddress = "bc1qt0yfse6tx9d2zsnqedsklpwp5dxa742v2eymyd"
)

// Config holds persistent operational settings for NRG Rune Minter.
type Config struct {
	Mode string `json:"mode"` // "rpc" (Bitcoin Core) or "api" (Standalone Esplora)

	// Shared Minting Guardrails
	WorkerAddress      string  `json:"worker_address"`
	FeeSats            int64   `json:"fee_sats"`              // Default: 15 sats (0.120 sat/vB @ 125 vB)
	MaxMempoolFeeSatVB float64 `json:"max_mempool_fee_satvb"` // Circuit breaker (default: 0.15 sat/vB)
	MinReserveSats     int64   `json:"min_reserve_sats"`      // Dust/reserve floor (default: 600 sats)
	BatchDepth         int     `json:"batch_depth"`           // Max chained txs per confirmed worker (default: 24)
	PollIntervalSec    int     `json:"poll_interval_sec"`     // Default: 30s
	MaxGrindAttempts   int     `json:"max_grind_attempts"`    // Low-R nLockTime attempts (default: 4096)

	// Mode 1: Sovereign Bitcoin Core JSON-RPC
	RPCURL        string `json:"rpc_url"`
	RPCWallet     string `json:"rpc_wallet"`
	RPCUser       string `json:"rpc_user"`
	RPCPass       string `json:"rpc_pass"`
	RPCCookiePath string `json:"rpc_cookie_path"`

	// Mode 2: Standalone API + Local Hot Key
	APIBaseURL string `json:"api_base_url"` // Default: https://mempool.space/api
	PrivateWIF string `json:"private_wif"`  // Stored strictly with chmod 0600

	// Privacy & Optional Notifications
	UseTor          bool   `json:"use_tor"`
	TorSOCKS5       string `json:"tor_socks5"` // Default: 127.0.0.1:9050
	TelegramBotTok  string `json:"telegram_bot_token,omitempty"`
	TelegramChatID  string `json:"telegram_chat_id,omitempty"`
	TorForTelegram  bool   `json:"tor_for_telegram,omitempty"`
}

// DefaultConfig returns safe production defaults matching the 125-vB / 15-sat thesis.
func DefaultConfig() *Config {
	return &Config{
		Mode:               ModeRPC,
		FeeSats:            15,
		MaxMempoolFeeSatVB: 0.15,
		MinReserveSats:     600,
		BatchDepth:         24,
		PollIntervalSec:    30,
		MaxGrindAttempts:   4096,
		RPCURL:             "http://127.0.0.1:8332",
		RPCWallet:          "runes_minter",
		APIBaseURL:         "https://mempool.space/api",
		UseTor:             true,
		TorSOCKS5:          "127.0.0.1:9050",
	}
}

// DefaultPath prefers the new name and reuses any existing legacy configuration.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	current := filepath.Join(home, ".nrg-rune-minter", "config.json")
	if _, err := os.Lstat(current); err == nil {
		return current, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("check config %s: %w", current, err)
	}

	legacy := filepath.Join(home, ".nrg-runes-minter", "config.json")
	if _, err := os.Lstat(legacy); err == nil {
		return legacy, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("check legacy config %s: %w", legacy, err)
	}
	return current, nil
}

// Exists checks whether the config file is present on disk.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Load reads and validates a JSON config file.
func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := DefaultConfig()
	if err := json.Unmarshal(raw, cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Save writes config.json with strict owner-only permissions (0700 dir, 0600 file).
func Save(path string, cfg *Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// MinEligibleWorkerSats returns the minimum balance required for a worker UTXO to fire at least 1 mint.
func (c *Config) MinEligibleWorkerSats() int64 {
	return c.MinReserveSats + c.FeeSats
}

// Validate enforces protocol and capital safety bounds.
func (c *Config) Validate() error {
	if c.Mode != ModeRPC && c.Mode != ModeAPI {
		return fmt.Errorf("invalid mode %q: must be %q or %q", c.Mode, ModeRPC, ModeAPI)
	}
	if c.WorkerAddress == "" {
		return errors.New("worker_address is required (must be a Native SegWit bc1q address)")
	}
	if c.FeeSats < 13 {
		return fmt.Errorf("fee_sats (%d) is below safe 0.104 sat/vB relay floor", c.FeeSats)
	}
	if c.MinReserveSats < 546 {
		return fmt.Errorf("min_reserve_sats (%d) must be >= 546 sats (dust threshold)", c.MinReserveSats)
	}
	if c.BatchDepth < 1 || c.BatchDepth > 24 {
		return fmt.Errorf("batch_depth (%d) must be between 1 and 24 (25-ancestor relay limit)", c.BatchDepth)
	}
	if c.MaxGrindAttempts < 256 {
		c.MaxGrindAttempts = 4096
	}
	if c.PollIntervalSec < 5 {
		c.PollIntervalSec = 15
	}
	if c.Mode == ModeRPC && c.RPCURL == "" {
		return errors.New("rpc_url is required in rpc mode")
	}
	if c.Mode == ModeAPI {
		if c.APIBaseURL == "" {
			c.APIBaseURL = "https://mempool.space/api"
		}
		if c.PrivateWIF == "" {
			return errors.New("private_wif is required in standalone api mode")
		}
	}
	return nil
}
