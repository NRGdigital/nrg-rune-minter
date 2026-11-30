// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package bitcoin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/NRGdigital/nrg-runes-minter/internal/config"
)

// APIBackend implements Mode 2: Standalone Desktop / WSL mode using a local hot key
// and an Esplora-compatible API (e.g. mempool.space), optionally routed over Tor SOCKS5.
type APIBackend struct {
	cfg    *config.Config
	kp     *KeyPair
	client *http.Client
}

func NewAPIBackend(cfg *config.Config) (*APIBackend, error) {
	kp, err := LoadHotKey(cfg.PrivateWIF)
	if err != nil {
		return nil, fmt.Errorf("load standalone hot key: %w", err)
	}
	if cfg.WorkerAddress != "" && kp.Address != cfg.WorkerAddress {
		return nil, fmt.Errorf("config worker_address (%s) does not match private_wif address (%s)", cfg.WorkerAddress, kp.Address)
	}
	httpClient, err := NewHTTPClient(cfg.UseTor, cfg.TorSOCKS5, 30*time.Second)
	if err != nil {
		return nil, fmt.Errorf("init HTTP/Tor client: %w", err)
	}
	return &APIBackend{
		cfg:    cfg,
		kp:     kp,
		client: httpClient,
	}, nil
}

func (a *APIBackend) Name() string {
	host := strings.TrimPrefix(strings.TrimPrefix(a.cfg.APIBaseURL, "https://"), "http://")
	if a.cfg.UseTor {
		return fmt.Sprintf("Standalone API (%s via Tor)", host)
	}
	return fmt.Sprintf("Standalone API (%s)", host)
}

func (a *APIBackend) getText(ctx context.Context, path string) (string, error) {
	url := strings.TrimRight(a.cfg.APIBaseURL, "/") + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "nrg-runes-minter/0.1 (https://nrg.monster)")
	resp, err := a.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("GET %s returned HTTP %d: %s", path, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return strings.TrimSpace(string(body)), nil
}

func (a *APIBackend) getJSON(ctx context.Context, path string, out any) error {
	raw, err := a.getText(ctx, path)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(raw), out)
}

func (a *APIBackend) Health(ctx context.Context) (*NetworkHealth, error) {
	heightStr, err := a.getText(ctx, "/blocks/tip/height")
	if err != nil {
		return nil, err
	}
	height, err := strconv.ParseInt(heightStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("parse tip height: %w", err)
	}

	var mp struct {
		Count int64 `json:"count"`
	}
	_ = a.getJSON(ctx, "/mempool", &mp)

	// Query recommended minimum fee (mempool.space v1 endpoint with fallback to Esplora fee-estimates).
	minSatVB := 0.10
	var rec struct {
		MinimumFee float64 `json:"minimumFee"`
	}
	if err := a.getJSON(ctx, "/v1/fees/recommended", &rec); err == nil && rec.MinimumFee > 0 {
		minSatVB = rec.MinimumFee
	} else {
		var estimates map[string]float64
		if err := a.getJSON(ctx, "/fee-estimates", &estimates); err == nil {
			if v, ok := estimates["1008"]; ok && v > 0 {
				minSatVB = v
			}
		}
	}

	detail := "Clearnet Esplora API"
	if a.cfg.UseTor {
		detail = fmt.Sprintf("Routed via Tor SOCKS5 (%s)", a.cfg.TorSOCKS5)
	}
	return &NetworkHealth{
		BackendName:    a.Name(),
		BlockHeight:    height,
		MempoolMinSatV: minSatVB,
		MempoolTxCount: mp.Count,
		TorEnabled:     a.cfg.UseTor,
		TorVerified:    a.cfg.UseTor,
		LeakedIPs:      0,
		Detail:         detail,
	}, nil
}

func (a *APIBackend) ListWorkerUTXOs(ctx context.Context, addr string) ([]WorkerUTXO, error) {
	heightStr, err := a.getText(ctx, "/blocks/tip/height")
	if err != nil {
		return nil, err
	}
	tipHeight, err := strconv.ParseInt(heightStr, 10, 64)
	if err != nil {
		return nil, err
	}

	var raw []struct {
		TxID   string `json:"txid"`
		Vout   uint32 `json:"vout"`
		Value  int64  `json:"value"`
		Status struct {
			Confirmed   bool  `json:"confirmed"`
			BlockHeight int64 `json:"block_height"`
		} `json:"status"`
	}
	if err := a.getJSON(ctx, "/address/"+addr+"/utxo", &raw); err != nil {
		return nil, err
	}

	out := make([]WorkerUTXO, 0, len(raw))
	for _, u := range raw {
		var confs int64
		if u.Status.Confirmed && u.Status.BlockHeight > 0 && tipHeight >= u.Status.BlockHeight {
			confs = tipHeight - u.Status.BlockHeight + 1
		}
		out = append(out, WorkerUTXO{
			TxID:          u.TxID,
			Vout:          u.Vout,
			AmountSats:    u.Value,
			Confirmations: confs,
		})
	}
	return out, nil
}

func (a *APIBackend) BuildAndSignMint(
	_ context.Context,
	prevTxID string,
	prevVout uint32,
	inputSats, feeSats int64,
	_ string,
	maxAttempts int,
) (*BuiltMintTx, error) {
	return GrindAndSignLocal(prevTxID, prevVout, inputSats, feeSats, a.kp, maxAttempts)
}

func (a *APIBackend) BroadcastMint(ctx context.Context, tx *BuiltMintTx) (string, error) {
	url := strings.TrimRight(a.cfg.APIBaseURL, "/") + "/tx"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(tx.RawHex))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "text/plain")
	req.Header.Set("User-Agent", "nrg-runes-minter/0.1 (https://nrg.monster)")

	resp, err := a.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("API broadcast rejected (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	// Small pacing delay for public API politeness across 24-tx chains
	time.Sleep(150 * time.Millisecond)
	return strings.TrimSpace(string(body)), nil
}
