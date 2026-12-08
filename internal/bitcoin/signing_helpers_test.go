// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package bitcoin

import (
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

// KeyPair holds a locally generated or imported P2WPKH hot minting key.
type KeyPair struct {
	PrivKey  *btcec.PrivateKey
	WIF      string
	Address  string
	PkScript []byte
}

// GenerateHotKey creates a fresh mainnet Native SegWit (bc1q) keypair for transaction-signing test fixtures.
func GenerateHotKey() (*KeyPair, error) {
	priv, err := btcec.NewPrivateKey()
	if err != nil {
		return nil, fmt.Errorf("generate secp256k1 key: %w", err)
	}
	return keyPairFromPriv(priv)
}

// LoadHotKey decodes a mainnet WIF private key into its compressed bc1q P2WPKH address and script.
func LoadHotKey(wifStr string) (*KeyPair, error) {
	wif, err := btcutil.DecodeWIF(wifStr)
	if err != nil {
		return nil, fmt.Errorf("decode WIF: %w", err)
	}
	if !wif.IsForNet(&chaincfg.MainNetParams) {
		return nil, errors.New("WIF is not for Bitcoin mainnet")
	}
	if !wif.CompressPubKey {
		return nil, errors.New("uncompressed WIF keys are not valid for SegWit P2WPKH")
	}
	return keyPairFromPriv(wif.PrivKey)
}

func keyPairFromPriv(priv *btcec.PrivateKey) (*KeyPair, error) {
	wif, err := btcutil.NewWIF(priv, &chaincfg.MainNetParams, true)
	if err != nil {
		return nil, fmt.Errorf("encode WIF: %w", err)
	}
	pubHash := btcutil.Hash160(priv.PubKey().SerializeCompressed())
	addr, err := btcutil.NewAddressWitnessPubKeyHash(pubHash, &chaincfg.MainNetParams)
	if err != nil {
		return nil, fmt.Errorf("derive P2WPKH address: %w", err)
	}
	pkScript, err := txscript.PayToAddrScript(addr)
	if err != nil {
		return nil, fmt.Errorf("build pkScript: %w", err)
	}
	return &KeyPair{
		PrivKey:  priv,
		WIF:      wif.String(),
		Address:  addr.EncodeAddress(),
		PkScript: pkScript,
	}, nil
}

// GrindAndSignLocal signs a UNCOMMON•GOODS mint locally in memory, grinding nLockTime
// until the DER ECDSA signature hits <= 70 bytes (<= 500 WU / 125 vB).
func GrindAndSignLocal(
	prevTxID string,
	prevVout uint32,
	inputSats int64,
	feeSats int64,
	kp *KeyPair,
	maxAttempts int,
) (*BuiltMintTx, error) {
	if maxAttempts < 1 {
		maxAttempts = 4096
	}
	outSats := inputSats - feeSats
	fetcher := txscript.NewCannedPrevOutputFetcher(kp.PkScript, inputSats)

	var bestTx *wire.MsgTx
	bestWeight := 1 << 30
	bestAttempts := 0

	for attempt := 0; attempt < maxAttempts; attempt++ {
		tx, err := BuildUnsignedMintTx(prevTxID, prevVout, inputSats, feeSats, kp.PkScript, uint32(attempt))
		if err != nil {
			return nil, err
		}
		sigHashes := txscript.NewTxSigHashes(tx, fetcher)
		wit, err := txscript.WitnessSignature(
			tx, sigHashes, 0, inputSats, kp.PkScript,
			txscript.SigHashAll, kp.PrivKey, true,
		)
		if err != nil {
			return nil, fmt.Errorf("sign witness: %w", err)
		}
		tx.TxIn[0].Witness = wit

		weight, vsize, err := TxWeight(tx)
		if err != nil {
			return nil, err
		}
		if weight < bestWeight {
			bestWeight = weight
			bestTx = tx
			bestAttempts = attempt + 1
		}
		if weight <= TargetMintWeight && vsize <= TargetMintVSize {
			break
		}
	}

	if bestTx == nil {
		return nil, errors.New("failed to build signed mint transaction")
	}
	if err := VerifyMintSafety(bestTx, kp.PkScript, outSats); err != nil {
		return nil, err
	}
	weight, vsize, err := TxWeight(bestTx)
	if err != nil {
		return nil, err
	}
	rawHex, err := SerializeTxHex(bestTx)
	if err != nil {
		return nil, err
	}
	return &BuiltMintTx{
		TxID:       bestTx.TxHash().String(),
		RawHex:     rawHex,
		VSize:      vsize,
		Weight:     weight,
		FeeSats:    feeSats,
		OutputSats: outSats,
		LockTime:   bestTx.LockTime,
		Attempts:   bestAttempts,
	}, nil
}
