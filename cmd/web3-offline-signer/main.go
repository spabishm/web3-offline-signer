package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"math/big"
	"os"
	"strings"

	"github.com/spabishm/web3-offline-signer/pkg/web3offline"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: web3-offline sign <tx.json> [--key-hex <hex>] [--format json|rlp]")
	}
	switch args[0] {
	case "version":
		fmt.Println("web3-offline-signer v1.0.0")
		return nil
	case "sign":
		return runSign(args[1:])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runSign(args []string) error {
	fs := flag.NewFlagSet("sign", flag.ContinueOnError)
	keyHex := fs.String("key-hex", "", "signing key as hex")
	format := fs.String("format", "json", "output format: json or rlp")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("sign requires exactly one transaction file")
	}
	payload, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	tx, err := decodeTransaction(payload)
	if err != nil {
		return err
	}
	key, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(*keyHex), "0x"))
	if err != nil {
		return fmt.Errorf("invalid key hex: %w", err)
	}
	engine, err := web3offline.NewEngine(web3offline.SignerConfig{ChainID: big.NewInt(1)})
	if err != nil {
		return err
	}
	engine, err = engine.WithKey(key)
	if err != nil {
		return err
	}
	signed, err := engine.Sign(tx)
	if err != nil {
		return err
	}
	switch *format {
	case "json":
		out, err := web3offline.FormatJSON(signed)
		if err != nil {
			return err
		}
		fmt.Println(string(out))
	case "rlp":
		fmt.Println(web3offline.FormatRLP(signed))
	default:
		return fmt.Errorf("unsupported format %q", *format)
	}
	return nil
}

func decodeTransaction(payload []byte) (web3offline.Transaction, error) {
	var raw struct {
		Kind     string `json:"kind"`
		ChainID  string `json:"chainId"`
		Nonce    uint64 `json:"nonce"`
		GasLimit uint64 `json:"gasLimit"`
		GasPrice string `json:"gasPrice"`
		MaxFee   string `json:"maxFeePerGas"`
		Priority string `json:"maxPriorityFeePerGas"`
		To       string `json:"to"`
		Value    string `json:"value"`
		Data     string `json:"data"`
	}
	if err := json.Unmarshal(payload, &raw); err != nil {
		return web3offline.Transaction{}, err
	}
	tx := web3offline.Transaction{
		Kind:     web3offline.TxKind(raw.Kind),
		Nonce:    raw.Nonce,
		GasLimit: raw.GasLimit,
		To:       raw.To,
	}
	if raw.ChainID != "" {
		tx.ChainID = parseBig(raw.ChainID)
	}
	if raw.GasPrice != "" {
		tx.GasPrice = parseBig(raw.GasPrice)
	}
	if raw.MaxFee != "" {
		tx.MaxFee = parseBig(raw.MaxFee)
	}
	if raw.Priority != "" {
		tx.Priority = parseBig(raw.Priority)
	}
	if raw.Value != "" {
		tx.Value = parseBig(raw.Value)
	}
	if raw.Data != "" {
		data, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(raw.Data), "0x"))
		if err != nil {
			return web3offline.Transaction{}, fmt.Errorf("invalid data hex: %w", err)
		}
		tx.Data = data
	}
	return tx, nil
}

func parseBig(s string) *big.Int {
	v, ok := new(big.Int).SetString(strings.TrimPrefix(strings.TrimSpace(s), "0x"), 0)
	if !ok {
		return big.NewInt(0)
	}
	return v
}
