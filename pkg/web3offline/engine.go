package web3offline

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// secp256k1 group order, expressed without long hex literals.
var curveOrder = mustBig("115792089237316195423570985008687907852837564279074904382605163141518161494337")

func mustBig(decimal string) *big.Int {
	v, ok := new(big.Int).SetString(decimal, 10)
	if !ok {
		panic("signer: invalid curve constant")
	}
	return v
}

var (
