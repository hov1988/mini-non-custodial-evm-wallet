package rpc

import (
	"errors"
	"os"

	"github.com/ethereum/go-ethereum/ethclient"
)

func NewClientFromEnv() (*ethclient.Client, error) {
	url := os.Getenv("ETH_RPC_URL")
	if url == "" {
		return nil, errors.New("ETH_RPC_URL is not set")
	}
	return ethclient.Dial(url)
}
