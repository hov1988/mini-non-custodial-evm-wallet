package wallet

import (
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/ethereum/go-ethereum/crypto"
)

type Wallet struct {
	PrivateKeyHex string // without 0x
	Address       string // 0x...
}

func NewRandomWallet() (*Wallet, error) {
	pk, err := crypto.GenerateKey()
	if err != nil {
		return nil, err
	}
	return FromPrivateKey(pk), nil
}

func FromPrivateKeyHex(pkHex string) (*Wallet, error) {
	pkHex = strings.TrimSpace(pkHex)
	pkHex = strings.TrimPrefix(pkHex, "0x")
	if pkHex == "" {
		return nil, errors.New("private key is empty")
	}
	b, err := hex.DecodeString(pkHex)
	if err != nil {
		return nil, err
	}
	pk, err := crypto.ToECDSA(b)
	if err != nil {
		return nil, err
	}
	return FromPrivateKey(pk), nil
}

func FromPrivateKey(pk *ecdsa.PrivateKey) *Wallet {
	addr := crypto.PubkeyToAddress(pk.PublicKey)
	return &Wallet{
		PrivateKeyHex: hex.EncodeToString(crypto.FromECDSA(pk)),
		Address:       addr.Hex(),
	}
}
