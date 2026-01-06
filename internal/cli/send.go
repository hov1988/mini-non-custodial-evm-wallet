package cli

import (
	"context"
	"fmt"

	"github.com/haykhovhannisyan/mini-non-custodial-evm-wallet/internal/rpc"
	"github.com/haykhovhannisyan/mini-non-custodial-evm-wallet/internal/wallet"
	"github.com/spf13/cobra"
)

func NewSendCmd() *cobra.Command {
	var pk string
	var to string
	var amount string

	cmd := &cobra.Command{
		Use:   "send",
		Short: "Send ETH transaction",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := rpc.NewClientFromEnv()
			if err != nil {
				return err
			}
			defer c.Close()

			hash, err := wallet.SendETH(context.Background(), c, pk, to, amount)
			if err != nil {
				return err
			}

			fmt.Println("TxHash:", hash.Hex())
			return nil
		},
	}

	cmd.Flags().StringVar(&pk, "private-key", "", "Private key hex (0x...)")
	cmd.Flags().StringVar(&to, "to", "", "Receiver address (0x...)")
	cmd.Flags().StringVar(&amount, "amount", "", "Amount in ETH (e.g. 0.01)")
	_ = cmd.MarkFlagRequired("private-key")
	_ = cmd.MarkFlagRequired("to")
	_ = cmd.MarkFlagRequired("amount")
	return cmd
}
