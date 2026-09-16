# Web3 Offline Signer

A local-first Go CLI that signs Ethereum transactions from a JSON file without any network access. It is a web3 transaction signer built for air-gapped machines, CI runners, and audit workflows where private keys must never leave the host.

## Releases

[Latest release](../../releases/latest)

Compatibility: Windows x64, macOS Universal, and Linux x86_64.

## Technical Overview

The tool reads a transaction description from disk, normalises it into the typed structures defined in `pkg/web3offline/types.go`, and signs it entirely in process memory. Input is a JSON document carrying the standard Ethereum fields: nonce, gas price, gas limit, recipient address, value, data payload, and chain ID. The engine accepts a signing key either from the `--key-hex` flag or from the environment, decodes it with `encoding/hex`, and validates the resulting scalar against the secp256k1 curve order before any signing occurs.

