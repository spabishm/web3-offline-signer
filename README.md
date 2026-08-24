# Web3 Offline Signer

A stdlib-only Go library and command line tool for building and signing raw Ethereum transactions without a network connection. It supports EIP-1559 and legacy transactions, emits JSON or RLP output, and verifies the recovered sender before you broadcast later.

## Download

[Latest release](../../releases/latest)

Runs on Windows x64, macOS Universal, and Linux x86_64.

<img src="assets/web3-offline-windows-d43e1e.jpg" width="620" alt="Web3 Offline Signer Windows">

<details><summary>Extra output</summary>

<img src="assets/web3-offline-linux-4db463.webp" width="520" alt="Web3 Offline Signer Linux">

<img src="assets/web3-offline-macos-e9c2ed.png" width="700" alt="Web3 Offline Signer macOS">

</details>

## Result

![Web3 Offline Signer output summary](assets/web3-offline-view1-fdab8d.jpg)

## Local Build

```
web3-offline-signer/
├── go.mod
├── cmd/web3-offline-signer/main.go
└── pkg/web3offline/
    ├── engine.go
    ├── types.go
    └── engine_test.go
```

Run the test suite and build the binary from a local checkout:

```sh
go test ./...
go build ./...
```

The CLI accepts a transaction JSON file and a hex key, then prints the signed transaction as JSON or RLP. Use `--chain-id` to pin the network, `--format rlp` for a raw payload, and `--verify` to re-derive the sender address from the produced signature before anything leaves the machine. All key material stays in process memory and is never written to disk, so the tool is safe to run on an air-gapped host.

Typical workflow: prepare the unsigned transaction fields (nonce, gas limit, fee values, recipient, value, data), sign it offline, then carry the resulting payload to an online machine for broadcast. The library exposes the same engine for embedding in your own Go programs, with no third-party dependencies beyond the standard library.
