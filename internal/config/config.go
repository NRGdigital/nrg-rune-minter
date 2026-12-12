// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	ModeRPC = "rpc"

	DonationAddress = "bc1qt0yfse6tx9d2zsnqedsklpwp5dxa742v2eymyd"
	MaxFeeSats      = int64(10000)
	ConfirmFeeSats  = int64(125)
	MintVBytes      = 125
)

// Config holds persistent operational settings for NRG Rune Minter.
type Config struct {
	Mode string `json:"mode"` // Bitcoin Core RPC only; retained to validate older configs.

	// Minting Guardrails
	WorkerAddress      string  `json:"worker_address"`
	FeeSats            int64   `json:"fee_sats"`              // Default: 15 sats (0.120 sat/vB @ 125 vB)
	MaxMempoolFeeSatVB float64 `json:"max_mempool_fee_satvb"` // Circuit breaker (default: 0.15 sat/vB)
	MinReserveSats     int64   `json:"min_reserve_sats"`      // Dust/reserve floor (default: 600 sats)
	BatchDepth         int     `json:"batch_depth"`           // Max chained txs per confirmed worker (default: 24)
	PollIntervalSec    int     `json:"poll_interval_sec"`     // Default: 30s
	MaxGrindAttempts   int     `json:"max_grind_attempts"`    // Low-R nLockTime attempts (default: 4096)

	// Bitcoin Core JSON-RPC
	RPCURL        string `json:"rpc_url"`
	RPCWallet     string `json:"rpc_wallet"`
	RPCUser       string `json:"rpc_user"`
	RPCPass       string `json:"rpc_pass"`
	RPCCookiePath string `json:"rpc_cookie_path"`

	// Optional notifications. Node P2P privacy is configured in Bitcoin Core.
	TorSOCKS5      string `json:"tor_socks5"` // Default: 127.0.0.1:9050
	TelegramBotTok string `json:"telegram_bot_token,omitempty"`
	TelegramChatID string `json:"telegram_chat_id,omitempty"`
	TorForTelegram bool   `json:"tor_for_telegram,omitempty"`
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

// ParseTargetFee accepts sats (e.g. "15" or "15 sats") and rates (e.g. "0.12 sat/vB").
func ParseTargetFee(input string) (int64, error) {
	s := strings.ToLower(strings.TrimSpace(input))
	if strings.HasSuffix(s, "sat/vb") {
		rate := strings.TrimSpace(strings.TrimSuffix(s, "sat/vb"))
		n, err := strconv.ParseFloat(rate, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) || n <= 0 || n > float64(MaxFeeSats)/MintVBytes {
			return 0, fmt.Errorf("invalid target rate; maximum is %.2f sat/vB", float64(MaxFeeSats)/MintVBytes)
		}
		r, ok := new(big.Rat).SetString(rate)
		if !ok {
			return 0, errors.New("invalid target rate")
		}
		r.Mul(r, big.NewRat(MintVBytes, 1))
		quotient, remainder := new(big.Int), new(big.Int)
		quotient.QuoRem(r.Num(), r.Denom(), remainder)
		if remainder.Sign() != 0 {
			quotient.Add(quotient, big.NewInt(1))
		}
		if !quotient.IsInt64() {
			return 0, errors.New("target rate exceeds maximum")
		}
		return ValidateFee(quotient.Int64())
	}
	s = strings.TrimSpace(strings.TrimSuffix(s, "sats"))
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, errors.New("enter whole sats or a rate followed by sat/vB")
	}
	return ValidateFee(n)
}

func ValidateFee(fee int64) (int64, error) {
	if fee < 13 || fee > MaxFeeSats {
		return 0, fmt.Errorf("fee must be between 13 and %d sats/mint", MaxFeeSats)
	}
	return fee, nil
}

// Validate enforces protocol and capital safety bounds.
func (c *Config) Validate() error {
	if c.Mode != ModeRPC {
		return fmt.Errorf("mode %q is unavailable: this version supports Bitcoin Core RPC only; keep a backup of your old config before using --wizard to reconfigure", c.Mode)
	}
	if c.WorkerAddress == "" {
		return errors.New("worker_address is required (must be a Native SegWit bc1q address)")
	}
	if _, err := ValidateFee(c.FeeSats); err != nil {
		return err
	}
	if math.IsNaN(c.MaxMempoolFeeSatVB) || math.IsInf(c.MaxMempoolFeeSatVB, 0) || c.MaxMempoolFeeSatVB <= 0 {
		return errors.New("max mempool fee rate must be positive and finite")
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
	if c.RPCURL == "" {
		return errors.New("rpc_url is required")
	}
	return nil
}
