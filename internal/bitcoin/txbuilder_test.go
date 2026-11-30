// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package bitcoin

import (
	"encoding/hex"
	"strings"
	"testing"
)

func TestRunestoneHexConstant(t *testing.T) {
	got := hex.EncodeToString(UncommonGoodsRunestone)
	if got != UncommonGoodsRunestoneHex {
		t.Fatalf("Runestone hex mismatch: got %s, want %s", got, UncommonGoodsRunestoneHex)
	}
}

func TestGrindAndSignLocalHits125vB(t *testing.T) {
	kp, err := GenerateHotKey()
	if err != nil {
		t.Fatalf("GenerateHotKey failed: %v", err)
	}
	if !strings.HasPrefix(kp.Address, "bc1q") {
		t.Fatalf("expected mainnet bc1q address, got %s", kp.Address)
	}

	// Verify round-trip WIF decoding
	kp2, err := LoadHotKey(kp.WIF)
	if err != nil {
		t.Fatalf("LoadHotKey failed: %v", err)
	}
	if kp2.Address != kp.Address {
		t.Fatalf("WIF round-trip address mismatch: got %s, want %s", kp2.Address, kp.Address)
	}

	dummyTxID := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	built, err := GrindAndSignLocal(dummyTxID, 0, 10000, 15, kp, 4096)
	if err != nil {
		t.Fatalf("GrindAndSignLocal failed: %v", err)
	}

	if built.VSize != TargetMintVSize {
		t.Fatalf("expected exact %d vB transaction, got %d vB (weight=%d WU, attempts=%d)",
			TargetMintVSize, built.VSize, built.Weight, built.Attempts)
	}
	if built.Weight > TargetMintWeight {
		t.Fatalf("expected weight <= %d WU, got %d WU", TargetMintWeight, built.Weight)
	}
	if built.OutputSats != 9985 {
		t.Fatalf("expected 9985 output sats, got %d", built.OutputSats)
	}

	// Deserialize and re-verify safety invariants
	decoded, err := DeserializeTxHex(built.RawHex)
	if err != nil {
		t.Fatalf("DeserializeTxHex failed: %v", err)
	}
	if err := VerifyMintSafety(decoded, kp.PkScript, 9985); err != nil {
		t.Fatalf("VerifyMintSafety failed: %v", err)
	}
}

func TestDustProtectionRejectsSub546Output(t *testing.T) {
	kp, err := GenerateHotKey()
	if err != nil {
		t.Fatalf("GenerateHotKey failed: %v", err)
	}
	dummyTxID := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if _, err := BuildUnsignedMintTx(dummyTxID, 0, 550, 15, kp.PkScript, 0); err == nil {
		t.Fatal("expected dust protection error for 535-sat output, got nil")
	}
}
