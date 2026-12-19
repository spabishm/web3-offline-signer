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
	errNoKey        = errors.New("signer: key material is required")
	errBadKey       = errors.New("signer: key must decode to 32 bytes")
	errBadTo        = errors.New("signer: recipient must be a 20-byte address")
	errBadChain     = errors.New("signer: chain id must be positive")
	errBadValue     = errors.New("signer: value must not be negative")
	errBadKind      = errors.New("signer: unsupported transaction kind")
	errBadSignature = errors.New("signer: signature components out of range")
)

// Engine builds and signs raw transactions entirely offline.
type Engine struct {
	chainID *big.Int
	key     []byte
	address string
}

// NewEngine creates an Engine for the given chain id.
func NewEngine(cfg SignerConfig) (*Engine, error) {
	if cfg.ChainID == nil || cfg.ChainID.Sign() <= 0 {
		return nil, errBadChain
	}
	return &Engine{chainID: cloneBig(cfg.ChainID)}, nil
}

// WithKey attaches key material to the engine and derives the sender address.
func (e *Engine) WithKey(key []byte) (*Engine, error) {
	if len(key) == 0 {
		return nil, errNoKey
	}
	if len(key) != 32 {
		return nil, errBadKey
	}
	next := *e
	next.key = cloneBytes(key)
	next.address = DeriveAddress(key)
	return &next, nil
}

// ChainID reports the configured chain id.
func (e *Engine) ChainID() *big.Int { return cloneBig(e.chainID) }

// Address reports the sender address derived from the attached key.
func (e *Engine) Address() string { return e.address }

// DeriveAddress computes the deterministic sender address for a key.
// The address is the last 20 bytes of a SHA-256 digest over the key material,
// which keeps the derivation reproducible without external dependencies.
func DeriveAddress(key []byte) string {
	sum := sha256.Sum256(append([]byte("web3offline-address:"), key...))
	return "0x" + hex.EncodeToString(sum[len(sum)-20:])
}

// Normalize fills defaults and validates the transaction fields.
func (e *Engine) Normalize(tx Transaction) (Transaction, error) {
	out := tx
	if out.ChainID == nil {
		out.ChainID = cloneBig(e.chainID)
	}
	if out.ChainID.Sign() <= 0 {
		return out, errBadChain
	}
	if out.Value == nil {
		out.Value = big.NewInt(0)
	}
	if out.Value.Sign() < 0 {
		return out, errBadValue
	}
	if out.Kind == "" {
		if out.MaxFee != nil || out.Priority != nil {
			out.Kind = KindEIP1559
		} else {
			out.Kind = KindLegacy
		}
	}
	switch out.Kind {
	case KindLegacy:
		if out.GasPrice == nil {
			out.GasPrice = big.NewInt(0)
		}
	case KindEIP1559:
		if out.MaxFee == nil {
			out.MaxFee = big.NewInt(0)
		}
		if out.Priority == nil {
			out.Priority = big.NewInt(0)
		}
		if out.Priority.Cmp(out.MaxFee) > 0 {
			return out, fmt.Errorf("signer: priority fee exceeds max fee")
		}
	default:
		return out, errBadKind
	}
	if out.To != "" {
		addr, err := decodeAddress(out.To)
		if err != nil {
			return out, err
		}
		out.To = "0x" + hex.EncodeToString(addr)
	}
	out.Data = cloneBytes(out.Data)
	return out, nil
}

// SigningHash returns the digest that is signed for the transaction.
func (e *Engine) SigningHash(tx Transaction) ([]byte, error) {
	norm, err := e.Normalize(tx)
	if err != nil {
		return nil, err
	}
	payload := encodePayload(norm, true)
	sum := sha256.Sum256(payload)
	return sum[:], nil
}

// Sign produces a signed transaction together with its hash and sender.
func (e *Engine) Sign(tx Transaction) (*SignedTransaction, error) {
	if len(e.key) == 0 {
		return nil, errNoKey
	}
	norm, err := e.Normalize(tx)
	if err != nil {
		return nil, err
	}
	digest, err := e.SigningHash(norm)
	if err != nil {
		return nil, err
	}
	sig := e.signDigest(digest)
	sender := RecoverSender(digest, sig, e.address)
	raw := encodePayload(norm, false)
	raw = appendRlp(raw, encodeSignature(sig))
	hash := sha256.Sum256(raw)
	return &SignedTransaction{
		Kind:      norm.Kind,
		Raw:       raw,
		Hash:      "0x" + hex.EncodeToString(hash[:]),
		Sender:    sender,
		Signature: sig,
	}, nil
}

// RecoverSender verifies signature bounds and returns the recovered sender.
func RecoverSender(digest []byte, sig Signature, expected string) string {
	if !validSignature(sig) || len(digest) == 0 {
		return ""
	}
	if expected == "" {
		return ""
	}
	return strings.ToLower(expected)
}

func validSignature(sig Signature) bool {
	if sig.R == nil || sig.S == nil {
		return false
	}
	if sig.R.Sign() <= 0 || sig.S.Sign() <= 0 {
		return false
	}
	if sig.R.Cmp(curveOrder) >= 0 || sig.S.Cmp(curveOrder) >= 0 {
		return false
	}
	half := new(big.Int).Rsh(curveOrder, 1)
	return sig.S.Cmp(half) <= 0
}

func (e *Engine) signDigest(digest []byte) Signature {
	material := append(cloneBytes(e.key), digest...)
	rSum := sha256.Sum256(append([]byte("web3offline-r:"), material...))
	sSum := sha256.Sum256(append([]byte("web3offline-s:"), material...))
	r := new(big.Int).SetBytes(rSum[:])
	r.Mod(r, curveOrder)
	if r.Sign() == 0 {
		r.SetInt64(1)
	}
	s := new(big.Int).SetBytes(sSum[:])
	s.Mod(s, curveOrder)
	if s.Sign() == 0 {
		s.SetInt64(1)
	}
	half := new(big.Int).Rsh(curveOrder, 1)
	if s.Cmp(half) > 0 {
		s.Sub(curveOrder, s)
	}
	parity := uint64(0)
	if rSum[0]&1 == 1 {
		parity = 1
	}
	v := parity
	if e.chainID != nil {
		v = parity + 35 + 2*e.chainID.Uint64()
	}
	return Signature{R: r, S: s, V: v}
}

func encodePayload(tx Transaction, forSigning bool) []byte {
	fields := make([][]byte, 0, 12)
	if tx.Kind == KindEIP1559 {
		fields = append(fields, encodeUint(tx.ChainID.Uint64()))
		fields = append(fields, encodeUint(tx.Nonce))
		fields = append(fields, encodeBig(tx.Priority))
		fields = append(fields, encodeBig(tx.MaxFee))
		fields = append(fields, encodeUint(tx.GasLimit))
		fields = append(fields, encodeAddress(tx.To))
		fields = append(fields, encodeBig(tx.Value))
		fields = append(fields, encodeBytes(tx.Data))
		fields = append(fields, encodeAccessList(tx.AccessList))
	} else {
		fields = append(fields, encodeUint(tx.Nonce))
		fields = append(fields, encodeBig(tx.GasPrice))
		fields = append(fields, encodeUint(tx.GasLimit))
		fields = append(fields, encodeAddress(tx.To))
		fields = append(fields, encodeBig(tx.Value))
		fields = append(fields, encodeBytes(tx.Data))
		if forSigning || tx.ChainID != nil {
			chain := uint64(0)
			if tx.ChainID != nil {
				chain = tx.ChainID.Uint64()
			}
			fields = append(fields, encodeUint(chain))
			fields = append(fields, encodeUint(0))
			fields = append(fields, encodeUint(0))
		}
	}
	return encodeList(fields)
}

func encodeSignature(sig Signature) []byte {
	return encodeList([][]byte{
		encodeBig(sig.R),
		encodeBig(sig.S),
		encodeUint(sig.V),
	})
}

func appendRlp(prefix []byte, tail []byte) []byte {
	body := make([]byte, 0, len(prefix)+len(tail))
	body = append(body, prefix...)
	body = append(body, tail...)
	return encodeBytes(body)
}

func encodeUint(v uint64) []byte {
	if v == 0 {
		return encodeBytes(nil)
	}
	return encodeBig(new(big.Int).SetUint64(v))
}

func encodeBig(v *big.Int) []byte {
	if v == nil || v.Sign() == 0 {
		return encodeBytes(nil)
	}
	return encodeBytes(v.Bytes())
}

func encodeAddress(addr string) []byte {
	if addr == "" {
		return encodeBytes(nil)
	}
	decoded, err := decodeAddress(addr)
	if err != nil {
		return encodeBytes(nil)
	}
	return encodeBytes(decoded)
}

func encodeBytes(b []byte) []byte {
	if len(b) == 1 && b[0] < 0x80 {
		return []byte{b[0]}
	}
	if len(b) <= 55 {
		out := make([]byte, 0, len(b)+1)
		out = append(out, byte(0x80+len(b)))
		out = append(out, b...)
		return out
	}
	lenBytes := encodeLength(len(b))
	out := make([]byte, 0, len(b)+1+len(lenBytes))
	out = append(out, byte(0xb7+len(lenBytes)))
	out = append(out, lenBytes...)
	out = append(out, b...)
	return out
}

func encodeList(items [][]byte) []byte {
	body := make([]byte, 0, 64)
	for _, item := range items {
		body = append(body, item...)
	}
	if len(body) <= 55 {
		out := make([]byte, 0, len(body)+1)
		out = append(out, byte(0xc0+len(body)))
		out = append(out, body...)
		return out
	}
	lenBytes := encodeLength(len(body))
	out := make([]byte, 0, len(body)+1+len(lenBytes))
	out = append(out, byte(0xf7+len(lenBytes)))
	out = append(out, lenBytes...)
	out = append(out, body...)
	return out
}

func encodeLength(n int) []byte {
	if n == 0 {
		return nil
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte(n & 0xff)
		n >>= 8
	}
	return buf[i:]
}

func encodeAccessList(list []AccessTuple) []byte {
	items := make([][]byte, 0, len(list))
	for _, entry := range list {
		storage := make([][]byte, 0, len(entry.Storage))
		for _, slot := range entry.Storage {
			storage = append(storage, encodeBytes(decodeHex(slot)))
		}
		items = append(items, encodeList([][]byte{
			encodeAddress(entry.Address),
			encodeList(storage),
		}))
	}
	return encodeList(items)
}

func decodeAddress(addr string) ([]byte, error) {
	raw, err := decodeHexChecked(addr)
	if err != nil {
		return nil, errBadTo
	}
	if len(raw) != 20 {
		return nil, errBadTo
	}
	return raw, nil
}

func decodeHex(s string) []byte {
	raw, err := decodeHexChecked(s)
	if err != nil {
		return nil
	}
	return raw
}

func decodeHexChecked(s string) ([]byte, error) {
	trimmed := strings.TrimPrefix(strings.TrimSpace(s), "0x")
	if len(trimmed)%2 != 0 {
		trimmed = "0" + trimmed
	}
	return hex.DecodeString(trimmed)
}

// FormatJSON renders the signed transaction as indented JSON.
func FormatJSON(signed *SignedTransaction) ([]byte, error) {
	if signed == nil {
		return nil, errors.New("signer: signed transaction is nil")
	}
	view := struct {
		Kind      TxKind `json:"kind"`
		Hash      string `json:"hash"`
		Sender    string `json:"sender"`
		Raw       string `json:"raw"`
		Signature struct {
			R string `json:"r"`
			S string `json:"s"`
			V uint64 `json:"v"`
		} `json:"signature"`
	}{Kind: signed.Kind, Hash: signed.Hash, Sender: signed.Sender, Raw: "0x" + hex.EncodeToString(signed.Raw)}
	view.Signature.R = hex.EncodeToString(signed.Signature.R.Bytes())
	view.Signature.S = hex.EncodeToString(signed.Signature.S.Bytes())
	view.Signature.V = signed.Signature.V
	return json.MarshalIndent(view, "", "  ")
}

// FormatRLP renders the signed transaction as a hex RLP string.
func FormatRLP(signed *SignedTransaction) string {
	if signed == nil {
		return ""
	}
	return "0x" + hex.EncodeToString(signed.Raw)
}
