package wallet

import (
	"context"
	"errors"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func SendETH(ctx context.Context, client *ethclient.Client, privateKeyHex string, to string, amountEth string) (common.Hash, error) {
	privateKeyHex = strings.TrimSpace(strings.TrimPrefix(privateKeyHex, "0x"))
	if privateKeyHex == "" {
		return common.Hash{}, errors.New("private key is empty")
	}

	pk, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return common.Hash{}, err
	}

	fromAddr := crypto.PubkeyToAddress(pk.PublicKey)
	toAddr := common.HexToAddress(to)

	// amount ETH -> wei
	wei, ok := parseEthToWei(amountEth)
	if !ok {
		return common.Hash{}, errors.New("invalid amount, expected decimal like 0.01")
	}

	nonce, err := client.PendingNonceAt(ctx, fromAddr)
	if err != nil {
		return common.Hash{}, err
	}

	gasPrice, err := client.SuggestGasPrice(ctx)
	if err != nil {
		return common.Hash{}, err
	}

	// estimate gas (for simple transfer usually 21000)
	msg := ethereum.CallMsg{
		From:  fromAddr,
		To:    &toAddr,
		Value: wei,
		Data:  nil,
	}
	gasLimit, err := client.EstimateGas(ctx, msg)
	if err != nil {
		// fallback for plain transfer
		gasLimit = 21000
	}

	chainID, err := client.ChainID(ctx)
	if err != nil {
		return common.Hash{}, err
	}

	tx := types.NewTransaction(nonce, toAddr, wei, gasLimit, gasPrice, nil)

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), pk)
	if err != nil {
		return common.Hash{}, err
	}

	if err := client.SendTransaction(ctx, signedTx); err != nil {
		return common.Hash{}, err
	}

	return signedTx.Hash(), nil
}

// parse decimal ETH (e.g. "0.01") into wei big.Int
func parseEthToWei(amount string) (*big.Int, bool) {
	amount = strings.TrimSpace(amount)
	if amount == "" {
		return nil, false
	}
	// use big.Rat to preserve decimals
	r, ok := new(big.Rat).SetString(amount)
	if !ok {
		return nil, false
	}
	weiRat := new(big.Rat).Mul(r, new(big.Rat).SetInt(big.NewInt(1e18)))
	wei := new(big.Int)
	if weiRat.IsInt() {
		wei = weiRat.Num()
		return wei, true
	}
	// floor (common behavior); for strict mode you can reject non-int
	weiRatNum := new(big.Int).Quo(weiRat.Num(), weiRat.Denom())
	return weiRatNum, true
}
