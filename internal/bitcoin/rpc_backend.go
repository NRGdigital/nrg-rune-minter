// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package bitcoin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/NRGdigital/nrg-rune-minter/internal/config"
)

// RPCBackend communicates directly with a Bitcoin Core node over JSON-RPC.
type RPCBackend struct {
	cfg       *config.Config
	client    *http.Client
	reqID     atomic.Uint64
	historyMu sync.Mutex
	history   map[string]verifiedMint
}

func NewRPCBackend(cfg *config.Config) *RPCBackend {
	return &RPCBackend{
		cfg: cfg,
		client: &http.Client{
			Timeout: 25 * time.Second,
		},
	}
}

func (r *RPCBackend) Name() string {
	return fmt.Sprintf("Bitcoin Core RPC (%s)", r.cfg.RPCWallet)
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      uint64 `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

func (r *RPCBackend) credentials() (string, string, error) {
	if r.cfg.RPCCookiePath != "" {
		raw, err := os.ReadFile(r.cfg.RPCCookiePath)
		if err != nil {
			return "", "", fmt.Errorf("read RPC cookie %s: %w", r.cfg.RPCCookiePath, err)
		}
		parts := strings.SplitN(strings.TrimSpace(string(raw)), ":", 2)
		if len(parts) != 2 {
			return "", "", errors.New("malformed Bitcoin Core .cookie file")
		}
		return parts[0], parts[1], nil
	}
	return r.cfg.RPCUser, r.cfg.RPCPass, nil
}

func (r *RPCBackend) call(ctx context.Context, useWallet bool, method string, params []any, out any) error {
	if params == nil {
		params = []any{}
	}
	endpoint := strings.TrimRight(r.cfg.RPCURL, "/")
	if useWallet && r.cfg.RPCWallet != "" {
		endpoint = endpoint + "/wallet/" + r.cfg.RPCWallet
	}

	payload, err := json.Marshal(rpcRequest{
		JSONRPC: "1.0",
		ID:      r.reqID.Add(1),
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	user, pass, err := r.credentials()
	if err != nil {
		return err
	}
	if user != "" || pass != "" {
		req.SetBasicAuth(user, pass)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("rpc %s request failed: %w", method, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var parsed rpcResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return fmt.Errorf("rpc %s HTTP %d: %s", method, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if parsed.Error != nil {
		return fmt.Errorf("rpc %s error (%d): %s", method, parsed.Error.Code, parsed.Error.Message)
	}
	if out != nil {
		if err := json.Unmarshal(parsed.Result, out); err != nil {
			return fmt.Errorf("decode rpc %s result: %w", method, err)
		}
	}
	return nil
}

func (r *RPCBackend) Health(ctx context.Context) (*NetworkHealth, error) {
	var bcInfo struct {
		Blocks int64 `json:"blocks"`
	}
	if err := r.call(ctx, false, "getblockchaininfo", nil, &bcInfo); err != nil {
		return nil, err
	}

	var mpInfo struct {
		Size          int64   `json:"size"`
		MempoolMinFee float64 `json:"mempoolminfee"` // BTC/kvB
		MinRelayTxFee float64 `json:"minrelaytxfee"` // BTC/kvB
	}
	if err := r.call(ctx, false, "getmempoolinfo", nil, &mpInfo); err != nil {
		return nil, err
	}

	var netInfo struct {
		Subversion     string `json:"subversion"`
		LocalAddresses []any  `json:"localaddresses"`
		Networks       []struct {
			Name      string `json:"name"`
			Reachable bool   `json:"reachable"`
			Proxy     string `json:"proxy"`
		} `json:"networks"`
	}
	if err := r.call(ctx, false, "getnetworkinfo", nil, &netInfo); err != nil {
		return nil, err
	}

	// Convert BTC/kvB -> sat/vB (1 BTC/kvB = 100,000 sat/vB)
	floorBTCkvB := mpInfo.MempoolMinFee
	if mpInfo.MinRelayTxFee > floorBTCkvB {
		floorBTCkvB = mpInfo.MinRelayTxFee
	}
	floorSatVB := floorBTCkvB * 100000.0

	torReachable := false
	for _, n := range netInfo.Networks {
		if n.Name == "onion" && n.Reachable && n.Proxy != "" {
			torReachable = true
			break
		}
	}

	return &NetworkHealth{
		BackendName:    r.Name(),
		BlockHeight:    bcInfo.Blocks,
		MempoolMinSatV: floorSatVB,
		MempoolTxCount: mpInfo.Size,
		TorEnabled:     torReachable,
		TorVerified:    torReachable && len(netInfo.LocalAddresses) == 0,
		LeakedIPs:      len(netInfo.LocalAddresses),
		Detail:         strings.Trim(netInfo.Subversion, "/"),
	}, nil
}

func (r *RPCBackend) ListWorkerUTXOs(ctx context.Context, addr string) ([]WorkerUTXO, error) {
	var raw []struct {
		TxID          string  `json:"txid"`
		Vout          uint32  `json:"vout"`
		Address       string  `json:"address"`
		Amount        float64 `json:"amount"`
		Confirmations int64   `json:"confirmations"`
		Spendable     bool    `json:"spendable"`
	}
	if err := r.call(ctx, true, "listunspent", []any{0, 9999999, []string{addr}}, &raw); err != nil {
		return nil, err
	}
	out := make([]WorkerUTXO, 0, len(raw))
	for _, u := range raw {
		if !u.Spendable {
			continue
		}
		out = append(out, WorkerUTXO{
			TxID:          u.TxID,
			Vout:          u.Vout,
			AmountSats:    int64(math.Round(u.Amount * 1e8)),
			Confirmations: u.Confirmations,
		})
	}
	return out, nil
}

// BuildAndSignMint constructs the exact Runestone tx in Go and grinds nLockTime using
// Bitcoin Core's native wallet signer so private keys never leave bitcoind.
func (r *RPCBackend) BuildAndSignMint(
	ctx context.Context,
	prevTxID string,
	prevVout uint32,
	inputSats, feeSats int64,
	addr string,
	maxAttempts int,
) (*BuiltMintTx, error) {
	pkScript, err := ValidateP2WPKHAddress(addr)
	if err != nil {
		return nil, err
	}
	if maxAttempts < 1 {
		maxAttempts = 4096
	}
	outSats := inputSats - feeSats

	prevTxMeta := []map[string]any{
		{
			"txid":         prevTxID,
			"vout":         prevVout,
			"scriptPubKey": fmt.Sprintf("%x", pkScript),
			"amount":       float64(inputSats) / 1e8,
		},
	}

	var bestBuilt *BuiltMintTx
	bestWeight := 1 << 30

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		unsignedTx, err := BuildUnsignedMintTx(prevTxID, prevVout, inputSats, feeSats, pkScript, uint32(attempt))
		if err != nil {
			return nil, err
		}
		unsignedHex, err := SerializeTxHex(unsignedTx)
		if err != nil {
			return nil, err
		}

		var signed struct {
			Hex      string `json:"hex"`
			Complete bool   `json:"complete"`
		}
		if err := r.call(ctx, true, "signrawtransactionwithwallet", []any{unsignedHex, prevTxMeta}, &signed); err != nil {
			return nil, err
		}
		if !signed.Complete {
			return nil, errors.New("signrawtransactionwithwallet returned incomplete signature")
		}

		signedTx, err := DeserializeTxHex(signed.Hex)
		if err != nil {
			return nil, err
		}
		if err := VerifyMintSafety(signedTx, pkScript, outSats); err != nil {
			return nil, err
		}
		weight, vsize, err := TxWeight(signedTx)
		if err != nil {
			return nil, err
		}
		if weight < bestWeight {
			bestWeight = weight
			bestBuilt = &BuiltMintTx{
				TxID:       signedTx.TxHash().String(),
				RawHex:     signed.Hex,
				VSize:      vsize,
				Weight:     weight,
				FeeSats:    feeSats,
				OutputSats: outSats,
				LockTime:   signedTx.LockTime,
				Attempts:   attempt + 1,
			}
		}
		if weight <= TargetMintWeight && vsize <= TargetMintVSize {
			break
		}
	}
	if bestBuilt == nil {
		return nil, errors.New("RPC signer failed to produce valid mint transaction")
	}
	return bestBuilt, nil
}

func (r *RPCBackend) BroadcastMint(ctx context.Context, tx *BuiltMintTx) (string, error) {
	// Pre-flight validation via testmempoolaccept before touching the P2P network.
	var checks []struct {
		Allowed      bool   `json:"allowed"`
		RejectReason string `json:"reject-reason"`
	}
	if err := r.call(ctx, false, "testmempoolaccept", []any{[]string{tx.RawHex}}, &checks); err != nil {
		return "", err
	}
	if len(checks) == 0 || !checks[0].Allowed {
		reason := "unknown"
		if len(checks) > 0 && checks[0].RejectReason != "" {
			reason = checks[0].RejectReason
		}
		return "", fmt.Errorf("testmempoolaccept rejected tx: %s", reason)
	}

	var txid string
	if err := r.call(ctx, false, "sendrawtransaction", []any{tx.RawHex}, &txid); err != nil {
		return "", err
	}
	return txid, nil
}
