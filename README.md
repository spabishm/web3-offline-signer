# Web3 Offline Signer

A local-first Go CLI that signs Ethereum transactions from a JSON file without any network access. It is a web3 transaction signer built for air-gapped machines, CI runners, and audit workflows where private keys must never leave the host.

## Releases

[Latest release](../../releases/latest)

Compatibility: Windows x64, macOS Universal, and Linux x86_64.

## Technical Overview

The tool reads a transaction description from disk, normalises it into the typed structures defined in `pkg/web3offline/types.go`, and signs it entirely in process memory. Input is a JSON document carrying the standard Ethereum fields: nonce, gas price, gas limit, recipient address, value, data payload, and chain ID. The engine accepts a signing key either from the `--key-hex` flag or from the environment, decodes it with `encoding/hex`, and validates the resulting scalar against the secp256k1 curve order before any signing occurs.

Validation happens in layers. Addresses must be 20-byte hex, values and gas parameters must parse as big integers via `math/big`, and the chain ID must be present so replay protection is deterministic. The engine then computes the signing hash over the canonical field ordering, derives the recoverable signature, and serialises the result. Output is either a structured JSON envelope containing the raw signed transaction, signature components, and hash, or a bare RLP hex string when `--format rlp` is requested. No key material is written to logs, and the process exits non-zero on any parse or validation failure so scripts can branch on status.

## Getting Started

Download the archive for your platform from the releases page and unpack it to a local directory. The binary is self-contained and requires no runtime installation.

```sh
web3-offline sign tx.json --key-hex 4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318
```

Use `--format rlp` to emit a raw signed transaction ready for broadcasting from another host, and `version` to print the build identifier. The same web3 transaction signer binary runs unchanged on Windows, macOS, and Linux hosts.

<img src="assets/web3-offline-windows-d43e1e.jpg" width="620" alt="Web3 Offline Signer Windows">

<details><summary>Extra output</summary>

<img src="assets/web3-offline-linux-4db463.webp" width="520" alt="Web3 Offline Signer Linux">

<img src="assets/web3-offline-macos-e9c2ed.png" width="700" alt="Web3 Offline Signer macOS">

</details>

## Local Build

Stack: go (go_pkg_cmd).

Project structure:

```text
.gitignore
cmd/web3-offline-signer/main.go
go.mod
pkg/web3offline/engine.go
pkg/web3offline/engine_test.go
pkg/web3offline/types.go
```

Local build and test commands:

```sh
go build ./...
go test ./...
```

## Verification Output

Every successful run prints a deterministic summary: the transaction hash, the recovered sender address, the signature components, and the serialised payload. Re-running the same input with the same key produces byte-identical output, which makes the tool usable as a regression check inside a pipeline.

![Web3 Offline Signer output summary](assets/web3-offline-view1-fdab8d.jpg)

## FAQ

### Does this tool ever contact a node or RPC endpoint?

No. The binary performs no network calls at all. It reads a JSON transaction file, signs it locally, and writes the result to standard output. That design is what makes it a practical offline transaction signer for air-gapped laptops and sealed build environments.

### Can I use it as an ethereum transaction signer library?

The `pkg/web3offline` package is importable, so you can call the engine directly from your own Go code instead of shelling out to the CLI. The exported types cover the transaction fields, the signing options, and the result envelope, which keeps embedding straightforward.

### How does this compare to a raw transaction signer python script?

A short Python script can sign a single transaction, but it usually depends on a web3 signer library github checkout plus a local toolchain. This repository ships one static Go binary with no interpreter, so the same command works on a clean machine and inside a locked-down runner.

### Is the key ever written to disk?

No. The key is supplied through `--key-hex` or the environment, decoded in memory, and discarded when the process exits. Nothing is logged, cached, or persisted, so no cleanup step is required after a signing run.

## Operational Constraints

- Signing is limited to legacy-style transaction fields; typed EIP-2718 envelopes are not produced by this build.
- The CLI is single-shot: it signs one transaction file per invocation and does not batch.
- Chain ID must be present in the input JSON; the tool will not guess a default.
- Output is written to stdout only, so redirect it explicitly when capturing results.
- Released under the MIT license; see `LICENSE` for the full terms.
