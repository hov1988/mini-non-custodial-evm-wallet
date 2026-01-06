package cli

import (
	"fmt"

	"github.com/haykhovhannisyan/mini-non-custodial-evm-wallet/internal/wallet"
	"github.com/spf13/cobra"
)

func NewAddressCmd() *cobra.Command {
	var pk string

	cmd := &cobra.Command{
		Use:   "address",
		Short: "Derive address from a private key",
		RunE: func(cmd *cobra.Command, args []string) error {
			w, err := wallet.FromPrivateKeyHex(pk)
			if err != nil {
				return err
			}
			fmt.Println(w.Address)
			return nil
		},
	}

	cmd.Flags().StringVar(&pk, "private-key", "", "Private key hex (0x...)")
	_ = cmd.MarkFlagRequired("private-key")
	return cmd
}
