# Mini Wallet (Go)

A minimal non-custodial Ethereum wallet implemented in Go.  
The project demonstrates core wallet mechanics such as key generation,
address derivation, message signing, and transaction submission via JSON-RPC.

This repository is intended as a portfolio project for backend and Web3
engineers, focusing on clean architecture, cryptographic correctness,
and security-aware design.

---

## Features

- Generate a new Ethereum wallet (private key + address)
- Import wallet from an existing private key
- Derive Ethereum address from private key
- Check ETH balance via JSON-RPC
- Sign arbitrary messages (personal_sign)
- Build, sign, and send raw Ethereum transactions
- CLI-based interface (no frontend dependencies)

---

## Non-Custodial Design

This wallet is non-custodial:

- Private keys are generated and managed locally
- Keys are never stored or transmitted by default
- The application interacts with the blockchain only via RPC

IMPORTANT:
This project is for educational and demonstration purposes.
Do NOT use it to manage real funds without additional security hardening.

---

## Architecture Overview

Project structure:

cmd/
└── wallet/          CLI entrypoint
internal/
├── wallet/          Wallet logic (keys, signing, transactions)
├── rpc/             Ethereum JSON-RPC client
pkg/
└── crypto/          Cryptographic helpers and keystore utilities

The architecture separates:
- CLI concerns
- Blockchain interaction
- Cryptographic primitives

---

## Requirements

- Go 1.22 or newer
- Ethereum RPC endpoint (Infura, Alchemy, or local node)

---

## Installation

Clone the repository and install dependencies:

git clone https://github.com/your-username/mini-wallet-go.git
cd mini-wallet-go
go mod tidy

---

## Configuration

Create a .env file based on .env.example:

ETH_RPC_URL=https://mainnet.infura.io/v3/YOUR_API_KEY

You may also use test networks such as Sepolia, Goerli, Arbitrum, or Polygon.

---

## Usage

### Generate a new wallet

wallet new

Example output:

Address: 0x1234...
Private Key: 0xabcd...
WARNING: Store your private key securely

---

### Import an existing wallet

wallet import --private-key 0xYOUR_PRIVATE_KEY

---

### Check ETH balance

wallet balance --address 0x1234...

---

### Sign a message

wallet sign-message \
--private-key 0xYOUR_PRIVATE_KEY \
--message "Hello Web3"

---

### Send ETH transaction

wallet send \
--private-key 0xYOUR_PRIVATE_KEY \
--to 0xRECEIVER_ADDRESS \
--amount 0.01

---

## Security Notes

- Never commit private keys or .env files
- Never log private keys or seed phrases
- Use encrypted keystores for production use
- Always test transactions on testnets before mainnet

---

## Future Improvements

- Encrypted keystore (password-based)
- Multi-network support (Ethereum, Arbitrum, Polygon)
- ERC-20 token transfers
- Proper nonce management and gas estimation
- Hardware wallet or KMS integration
- Unit and integration tests

---

## License

MIT License
