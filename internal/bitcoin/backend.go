// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package bitcoin

import (
	"context"
	"net"
	"net/http"
	"time"

	"golang.org/x/net/proxy"
)

// WorkerUTXO represents a spendable UTXO on the configured worker address.
type WorkerUTXO struct {
	TxID          string
	Vout          uint32
	AmountSats    int64
	Confirmations int64
}

// NetworkHealth captures live node/API status, block height, fee floor, and Tor privacy audit.
type NetworkHealth struct {
	BackendName    string
	BlockHeight    int64
	MempoolMinSatV float64 // Minimum fee rate to enter/stay in mempool (sat/vB)
	MempoolTxCount int64
	TorEnabled     bool
	TorVerified    bool
	LeakedIPs      int
	Detail         string
}

// Backend abstracts Mode 1 (Bitcoin Core JSON-RPC) and Mode 2 (Standalone API).
type Backend interface {
	Name() string
	Health(ctx context.Context) (*NetworkHealth, error)
	ListWorkerUTXOs(ctx context.Context, addr string) ([]WorkerUTXO, error)
	BuildAndSignMint(ctx context.Context, prevTxID string, prevVout uint32, inputSats, feeSats int64, addr string, maxAttempts int) (*BuiltMintTx, error)
	BroadcastMint(ctx context.Context, tx *BuiltMintTx) (string, error)
}

// NewHTTPClient creates an HTTP client optionally routed strictly through a Tor SOCKS5 proxy.
func NewHTTPClient(useTor bool, socks5Addr string, timeout time.Duration) (*http.Client, error) {
	tr := &http.Transport{
		MaxIdleConns:        16,
		IdleConnTimeout:     60 * time.Second,
		TLSHandshakeTimeout: 20 * time.Second,
	}
	if useTor && socks5Addr != "" {
		dialer, err := proxy.SOCKS5("tcp", socks5Addr, nil, proxy.Direct)
		if err != nil {
			return nil, err
		}
		if ctxDialer, ok := dialer.(proxy.ContextDialer); ok {
			tr.DialContext = ctxDialer.DialContext
		} else {
			tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
				return dialer.Dial(network, addr)
			}
		}
	}
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}, nil
}
