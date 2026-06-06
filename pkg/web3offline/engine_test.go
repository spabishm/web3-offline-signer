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
