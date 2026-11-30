// Copyright 2026 NRG Digital LLC (https://nrg.monster)
// SPDX-License-Identifier: Apache-2.0

package bitcoin

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/btcsuite/btcd/btcec/v2"
	"github.com/btcsuite/btcd/btcutil"
	"github.com/btcsuite/btcd/chaincfg"
	"github.com/btcsuite/btcd/chaincfg/chainhash"
	"github.com/btcsuite/btcd/txscript"
	"github.com/btcsuite/btcd/wire"
)

const (
	// TargetMintWeight is 500 WU (125.00 vB) for a low-R grinded 1-in, 2-out P2WPKH + Runestone mint.
	TargetMintWeight = 500
	TargetMintVSize  = 125

	// RBFSequence signals BIP-125 opt-in RBF while remaining compatible with standard relay.
	RBFSequence = uint32(0xfffffffd)
)

// UncommonGoodsRunestone is the exact 7-byte Runestone scriptPubKey for minting Rune 1:0 (UNCOMMON•GOODS):
// 0x6a (OP_RETURN) 0x5d (OP_13 Runes magic) 0x04 (PUSHBYTES_4) 0x14 0x01 (Tag 20: Block 1) 0x14 0x00 (Tag 20: Tx 0)
var UncommonGoodsRunestone = []byte{0x6a, 0x5d, 0x04, 0x14, 0x01, 0x14, 0x00}

// UncommonGoodsRunestoneHex is the canonical lowercase hex representation.
const UncommonGoodsRunestoneHex = "6a5d0414011400"

// KeyPair holds a locally generated or imported P2WPKH hot minting key.
type KeyPair struct {
	PrivKey  *btcec.PrivateKey
	WIF      string
	Address  string
	PkScript []byte
}

// BuiltMintTx contains a fully signed, ready-to-broadcast UNCOMMON•GOODS mint transaction.
type BuiltMintTx struct {
	TxID       string
	RawHex     string
	VSize      int
	Weight     int
	FeeSats    int64
	OutputSats int64
	LockTime   uint32
	Attempts   int
}

// GenerateHotKey creates a fresh mainnet Native SegWit (bc1q) keypair for Standalone API mode.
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

// ValidateP2WPKHAddress ensures the worker address is a mainnet Native SegWit v0 bc1q address.
func ValidateP2WPKHAddress(addrStr string) ([]byte, error) {
	addr, err := btcutil.DecodeAddress(addrStr, &chaincfg.MainNetParams)
	if err != nil {
		return nil, fmt.Errorf("invalid Bitcoin mainnet address: %w", err)
	}
	if _, ok := addr.(*btcutil.AddressWitnessPubKeyHash); !ok {
		return nil, errors.New("worker address must be a Native SegWit P2WPKH (bc1q...) address for 125-vB minting")
	}
	return txscript.PayToAddrScript(addr)
}

// BuildUnsignedMintTx constructs a 1-in, 2-out UNCOMMON•GOODS mint transaction:
// vout 0: consolidated P2WPKH change (receives all accumulated + newly minted UNCOMMON•GOODS)
// vout 1: 0-sat OP_RETURN Runestone (6a5d0414011400)
func BuildUnsignedMintTx(prevTxID string, prevVout uint32, inputSats, feeSats int64, pkScript []byte, lockTime uint32) (*wire.MsgTx, error) {
	outSats := inputSats - feeSats
	if outSats < 546 {
		return nil, fmt.Errorf("output %d sats would fall below 546-sat dust limit", outSats)
	}
	prevHash, err := chainhash.NewHashFromStr(prevTxID)
	if err != nil {
		return nil, fmt.Errorf("invalid prev txid %q: %w", prevTxID, err)
	}

	tx := wire.NewMsgTx(wire.TxVersion)
	txIn := wire.NewTxIn(wire.NewOutPoint(prevHash, prevVout), nil, nil)
	txIn.Sequence = RBFSequence
	tx.AddTxIn(txIn)

	// vout 0: self-recycling worker UTXO carrying consolidated Runes
	tx.AddTxOut(wire.NewTxOut(outSats, pkScript))

	// vout 1: exact 7-byte UNCOMMON•GOODS (1:0) Runestone OP_RETURN
	runestoneCopy := make([]byte, len(UncommonGoodsRunestone))
	copy(runestoneCopy, UncommonGoodsRunestone)
	tx.AddTxOut(wire.NewTxOut(0, runestoneCopy))

	tx.LockTime = lockTime
	return tx, nil
}

// TxWeight computes exact BIP-141 weight units and rounded-up virtual bytes.
func TxWeight(tx *wire.MsgTx) (weight int, vsize int, err error) {
	var baseBuf, fullBuf bytes.Buffer
	if err := tx.SerializeNoWitness(&baseBuf); err != nil {
		return 0, 0, err
	}
	if err := tx.Serialize(&fullBuf); err != nil {
		return 0, 0, err
	}
	baseSize := baseBuf.Len()
	totalSize := fullBuf.Len()
	weight = baseSize*3 + totalSize
	vsize = (weight + 3) / 4
	return weight, vsize, nil
}

// SerializeTxHex encodes a transaction to lowercase hex.
func SerializeTxHex(tx *wire.MsgTx) (string, error) {
	var buf bytes.Buffer
	if err := tx.Serialize(&buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf.Bytes()), nil
}

// DeserializeTxHex decodes a hex transaction into a wire.MsgTx.
func DeserializeTxHex(rawHex string) (*wire.MsgTx, error) {
	b, err := hex.DecodeString(rawHex)
	if err != nil {
		return nil, err
	}
	tx := wire.NewMsgTx(wire.TxVersion)
	if err := tx.Deserialize(bytes.NewReader(b)); err != nil {
		return nil, err
	}
	return tx, nil
}

// VerifyMintSafety performs a strict structural check before any transaction can be broadcast.
func VerifyMintSafety(tx *wire.MsgTx, expectedPkScript []byte, expectedOutSats int64) error {
	if len(tx.TxIn) != 1 {
		return fmt.Errorf("expected 1 input, got %d", len(tx.TxIn))
	}
	if len(tx.TxOut) != 2 {
		return fmt.Errorf("expected 2 outputs, got %d", len(tx.TxOut))
	}
	if tx.TxOut[0].Value != expectedOutSats {
		return fmt.Errorf("vout 0 value mismatch: got %d, want %d", tx.TxOut[0].Value, expectedOutSats)
	}
	if !bytes.Equal(tx.TxOut[0].PkScript, expectedPkScript) {
		return errors.New("vout 0 scriptPubKey does not match worker address")
	}
	if tx.TxOut[1].Value != 0 {
		return fmt.Errorf("vout 1 OP_RETURN must have 0 value, got %d", tx.TxOut[1].Value)
	}
	if !bytes.Equal(tx.TxOut[1].PkScript, UncommonGoodsRunestone) {
		return fmt.Errorf("vout 1 Runestone mismatch: got %x, want %s", tx.TxOut[1].PkScript, UncommonGoodsRunestoneHex)
	}
	return nil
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
