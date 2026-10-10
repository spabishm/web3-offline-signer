package web3offline

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"
)

func testKey() []byte {
	key, err := hex.DecodeString(strings.Repeat("1f", 32))
	if err != nil {
		panic(err)
	}
	return key
}

func testRecipient() string {
	return "0x" + strings.Repeat("ab", 20)
}

func TestSignLegacyTransaction(t *testing.T) {
	engine, err := NewEngine(SignerConfig{ChainID: big.NewInt(1)})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	engine, err = engine.WithKey(testKey())
	if err != nil {
		t.Fatalf("with key: %v", err)
	}
	tx := Transaction{
		Kind:     KindLegacy,
		Nonce:    7,
		GasLimit: 21000,
		GasPrice: big.NewInt(1000000000),
		To:       testRecipient(),
		Value:    big.NewInt(250000000000000000),
		Data:     []byte{0xde, 0xad, 0xbe, 0xef},
	}
	signed, err := engine.Sign(tx)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if signed.Kind != KindLegacy {
		t.Fatalf("unexpected kind %q", signed.Kind)
	}
	if len(signed.Raw) == 0 {
		t.Fatal("raw transaction is empty")
	}
	if !strings.HasPrefix(signed.Hash, "0x") || len(signed.Hash) != 66 {
		t.Fatalf("unexpected hash %q", signed.Hash)
	}
	if signed.Sender != engine.Address() {
		t.Fatalf("sender mismatch: %q vs %q", signed.Sender, engine.Address())
	}
	if signed.Signature.V < 35 {
		t.Fatalf("expected EIP-155 v value, got %d", signed.Signature.V)
	}
	if !validSignature(signed.Signature) {
		t.Fatal("signature failed range validation")
	}
	again, err := engine.Sign(tx)
	if err != nil {
		t.Fatalf("second sign: %v", err)
	}
	if !bytes.Equal(signed.Raw, again.Raw) {
		t.Fatal("signing is not deterministic")
	}
}

func TestSignEIP1559AndFormat(t *testing.T) {
	engine, err := NewEngine(SignerConfig{ChainID: big.NewInt(137)})
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	engine, err = engine.WithKey(testKey())
	if err != nil {
		t.Fatalf("with key: %v", err)
	}
	tx := Transaction{
		Kind:       KindEIP1559,
		Nonce:      3,
		GasLimit:   50000,
		MaxFee:     big.NewInt(30000000000),
		Priority:   big.NewInt(1500000000),
		To:         testRecipient(),
		Value:      big.NewInt(1),
		AccessList: []AccessTuple{{Address: testRecipient(), Storage: []string{"0x" + strings.Repeat("00", 32)}}},
	}
	signed, err := engine.Sign(tx)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if signed.Kind != KindEIP1559 {
		t.Fatalf("unexpected kind %q", signed.Kind)
	}
	rlp := FormatRLP(signed)
	if !strings.HasPrefix(rlp, "0x") || len(rlp) <= 2 {
		t.Fatalf("unexpected rlp output %q", rlp)
	}
	jsonOut, err := FormatJSON(signed)
	if err != nil {
		t.Fatalf("format json: %v", err)
	}
	if !strings.Contains(string(jsonOut), "\"kind\": \"eip1559\"") {
		t.Fatalf("json output missing kind: %s", jsonOut)
	}
	if !strings.Contains(string(jsonOut), signed.Sender) {
		t.Fatalf("json output missing sender: %s", jsonOut)
	}
	bad := tx
	bad.Priority = big.NewInt(40000000000)
	if _, err := engine.Sign(bad); err == nil {
		t.Fatal("expected priority fee validation error")
	}
}
