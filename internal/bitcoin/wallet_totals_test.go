// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package bitcoin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/NRGdigital/nrg-rune-minter/internal/config"
	"github.com/btcsuite/btcd/wire"
)

func TestWalletMintTotalsPaginationDedupAndFiltering(t *testing.T) {
	makeTx := func(script []byte) string {
		tx := wire.NewMsgTx(2)
		tx.AddTxIn(wire.NewTxIn(&wire.OutPoint{}, nil, nil))
		tx.AddTxOut(wire.NewTxOut(0, script))
		h, err := SerializeTxHex(tx)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	mintHex, sweepHex := makeTx(UncommonGoodsRunestone), makeTx([]byte{0x51})
	lookups, pages := map[string]int{}, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var call struct {
			Method string `json:"method"`
			Params []any  `json:"params"`
		}
		if err := json.NewDecoder(req.Body).Decode(&call); err != nil {
			t.Error(err)
			return
		}
		var result any
		switch call.Method {
		case "listtransactions":
			pages++
			var entries []map[string]any
			if int(call.Params[2].(float64)) == 0 {
				entries = append(entries, map[string]any{"txid": "mint", "confirmations": 2}, map[string]any{"txid": "pending", "confirmations": 0}, map[string]any{"txid": "funding", "confirmations": 2}, map[string]any{"txid": "sweep", "confirmations": 2}, map[string]any{"txid": "conflict", "confirmations": -1})
				for len(entries) < 100 {
					entries = append(entries, map[string]any{"txid": "mint", "confirmations": 2})
				}
			} else {
				entries = append(entries, map[string]any{"txid": "pending", "confirmations": 0})
			}
			result = entries
		case "gettransaction":
			id := call.Params[0].(string)
			lookups[id]++
			switch id {
			case "mint", "pending":
				result = map[string]any{"hex": mintHex, "fee": -0.00000015}
			case "funding":
				result = map[string]any{"hex": mintHex}
			case "sweep":
				result = map[string]any{"hex": sweepHex, "fee": -0.000001}
			default:
				t.Errorf("unexpected tx %s", id)
			}
		default:
			t.Errorf("unexpected RPC %s", call.Method)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"result": result, "error": nil})
	}))
	defer server.Close()
	cfg := config.DefaultConfig()
	cfg.RPCURL = server.URL
	b := NewRPCBackend(cfg)
	for i := 0; i < 2; i++ {
		totals, err := b.WalletMintTotals(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if totals != (WalletTotals{Confirmed: 1, InFlight: 1, FeeSats: 30}) {
			t.Fatalf("unexpected totals: %+v", totals)
		}
	}
	if pages != 4 || len(lookups) != 4 {
		t.Fatalf("pages=%d lookups=%v", pages, lookups)
	}
	for id, n := range lookups {
		if n != 1 {
			t.Errorf("%s looked up %d times", id, n)
		}
	}
}
