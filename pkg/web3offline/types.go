package web3offline

import "math/big"

// TxKind identifies the transaction encoding family.
type TxKind string

const (
	KindLegacy  TxKind = "legacy"
	KindEIP1559 TxKind = "eip1559"
)

// AccessTuple is one entry of an EIP-2930 access list.
type AccessTuple struct {
	Address string
	Storage []string
}

// Transaction holds the offline-buildable transaction fields.
type Transaction struct {
	Kind       TxKind
	ChainID    *big.Int
	Nonce      uint64
	GasLimit   uint64
	GasPrice   *big.Int
	MaxFee     *big.Int
	Priority   *big.Int
	To         string
	Value      *big.Int
	Data       []byte
	AccessList []AccessTuple
}

// SignedTransaction is the result of signing a transaction.
type SignedTransaction struct {
	Kind      TxKind
	Raw       []byte
	Hash      string
	Sender    string
	Signature Signature
}

// Signature carries the r, s, v components of a secp256k1 signature.
type Signature struct {
	R *big.Int
	S *big.Int
	V uint64
}

// SignerConfig configures an Engine instance.
type SignerConfig struct {
	ChainID *big.Int
}

func cloneBig(v *big.Int) *big.Int {
	if v == nil {
		return nil
	}
	return new(big.Int).Set(v)
}

func cloneBytes(b []byte) []byte {
	if b == nil {
		return nil
	}
	out := make([]byte, len(b))
	copy(out, b)
	return out
}
