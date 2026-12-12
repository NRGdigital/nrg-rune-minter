// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package bitcoin

import (
	"bytes"
	"context"
	"fmt"
	"math"
)

// WalletTotals counts non-conflicted outgoing wallet mints and their fees.
type WalletTotals struct {
	Confirmed int
	InFlight  int
	FeeSats   int64
}

type verifiedMint struct {
	mint bool
	fee  int64
}

// WalletMintTotals scans wallet history, including duplicate self-spend entries.
// Only wallet-originated transactions with the exact Runestone output qualify.
func (r *RPCBackend) WalletMintTotals(ctx context.Context) (WalletTotals, error) {
	r.historyMu.Lock()
	defer r.historyMu.Unlock()
	if r.history == nil {
		r.history = make(map[string]verifiedMint)
	}
	const pageSize = 100
	seen := make(map[string]bool)
	var totals WalletTotals
	for skip := 0; ; skip += pageSize {
		var entries []struct {
			TxID          string `json:"txid"`
			Confirmations int64  `json:"confirmations"`
		}
		if err := r.call(ctx, true, "listtransactions", []any{"*", pageSize, skip, true}, &entries); err != nil {
			return WalletTotals{}, err
		}
		for _, entry := range entries {
			if entry.TxID == "" || seen[entry.TxID] || entry.Confirmations < 0 {
				continue
			}
			seen[entry.TxID] = true
			verified, ok := r.history[entry.TxID]
			if !ok {
				var tx struct {
					Hex string   `json:"hex"`
					Fee *float64 `json:"fee"`
				}
				if err := r.call(ctx, true, "gettransaction", []any{entry.TxID}, &tx); err != nil {
					return WalletTotals{}, err
				}
				decoded, err := DeserializeTxHex(tx.Hex)
				if err != nil {
					return WalletTotals{}, fmt.Errorf("decode wallet transaction %s: %w", entry.TxID, err)
				}
				if tx.Fee != nil && *tx.Fee < 0 {
					for _, out := range decoded.TxOut {
						if out.Value == 0 && bytes.Equal(out.PkScript, UncommonGoodsRunestone) {
							verified.mint = true
							break
						}
					}
					verified.fee = int64(math.Round(-*tx.Fee * 1e8))
				}
				r.history[entry.TxID] = verified
			}
			if !verified.mint {
				continue
			}
			if entry.Confirmations > 0 {
				totals.Confirmed++
			} else {
				totals.InFlight++
			}
			totals.FeeSats += verified.fee
		}
		if len(entries) < pageSize {
			break
		}
	}
	return totals, nil
}
