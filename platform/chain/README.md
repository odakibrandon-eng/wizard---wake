# Local agent-chain development node

This is the first chain milestone: a local-only, persistent ledger with a
single Ed25519 block authority, signed transfers, native atomic units, nonce
checks, and full-chain verification. It uses only the Go standard library.
It is **not** a public network or production consensus implementation: there
is no peer networking, multi-validator BFT, smart-contract VM, key recovery,
or production key custody.

## Requirements

- Go 1.24 or newer

## Run a local chain

From `platform/chain`:

```sh
go test ./...
go run ./cmd/wake-chain keygen --out ./validator.key
go run ./cmd/wake-chain keygen --out ./recipient.key
go run ./cmd/wake-chain init --dir ./data --chain-id wake-local-1 --validator-key ./validator.key
```

The genesis authority receives `1,000,000,000` native atomic units. Addresses
are base64-encoded Ed25519 public keys. Transfer from the funded validator
wallet to the recipient:

```sh
go run ./cmd/wake-chain transfer \
  --dir ./data \
  --sender-key ./validator.key \
  --validator-key ./validator.key \
  --to '<recipient-address>' \
  --amount 25
go run ./cmd/wake-chain status --dir ./data
go run ./cmd/wake-chain verify --dir ./data
```

Private key files are created with mode `0600`; the CLI rejects keys readable
by group or other users and will not overwrite an existing key. Back up
development keys securely. Never use development keys for real assets.

The current transfer command is a local validator operation: it creates a
user-signed transaction and immediately commits it in a validator-signed
block. Multi-validator consensus and a network protocol are planned separately
and must be implemented and audited before this is treated as an independent
production Layer 1.
