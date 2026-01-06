package cli

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/haykhovhannisyan/mini-non-custodial-evm-wallet/internal/rpc"
	"github.com/spf13/cobra"
)

func NewBalanceCmd() *cobra.Command {
	var address string

	cmd := &cobra.Command{
		Use:   "balance",
		Short: "Get ETH balance for an address",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := rpc.NewClientFromEnv()
			if err != nil {
				return err
			}
			defer c.Close()

			addr := common.HexToAddress(address)
			balWei, err := c.BalanceAt(context.Background(), addr, nil)
			if err != nil {
				return err
			}

			// Convert wei -> eth (18 decimals)
			eth := new(big.Float).Quo(new(big.Float).SetInt(balWei), big.NewFloat(1e18))

			fmt.Println("Address:", addr.Hex())
			fmt.Println("Balance (wei):", balWei.String())
			fmt.Println("Balance (ETH):", eth.Text('f', 18))
			return nil
		},
	}

	cmd.Flags().StringVar(&address, "address", "", "Address (0x...)")
	_ = cmd.MarkFlagRequired("address")
	return cmd
}
