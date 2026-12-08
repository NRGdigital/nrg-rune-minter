// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package bitcoin

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NRGdigital/nrg-rune-minter/internal/config"
)

func TestRPCHealthUsesNodeRelayAndMempoolFloors(t *testing.T) {
	for _, tc := range []struct {
		name          string
		mempoolMinFee float64
		relayMinFee   float64
		wantSatVB     float64
	}{
		{"relay floor", 0.0000005, 0.000001, 0.1},
		{"raised mempool floor", 0.000003, 0.000001, 0.3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req rpcRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Error(err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				var result any
				switch req.Method {
				case "getblockchaininfo":
					result = map[string]any{"blocks": 900000}
				case "getmempoolinfo":
					result = map[string]any{"size": 5, "mempoolminfee": tc.mempoolMinFee, "minrelaytxfee": tc.relayMinFee}
				case "getnetworkinfo":
					result = map[string]any{"subversion": "/Satoshi:29.1/", "localaddresses": []any{}, "networks": []any{}}
				default:
					t.Errorf("unexpected RPC method %q", req.Method)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				if err := json.NewEncoder(w).Encode(map[string]any{"result": result, "error": nil, "id": req.ID}); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			cfg := config.DefaultConfig()
			cfg.RPCURL = server.URL
			health, err := NewRPCBackend(cfg).Health(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(health.MempoolMinSatV-tc.wantSatVB) > 0.0000001 {
				t.Fatalf("fee floor = %g sat/vB, want %g", health.MempoolMinSatV, tc.wantSatVB)
			}
		})
	}
}
