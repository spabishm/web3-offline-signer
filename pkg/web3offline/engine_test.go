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
