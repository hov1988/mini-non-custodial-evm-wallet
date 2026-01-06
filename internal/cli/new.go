package cli

import (
	"fmt"

	"github.com/haykhovhannisyan/mini-non-custodial-evm-wallet/internal/wallet"
	"github.com/spf13/cobra"
)

func NewNewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "new",
		Short: "Generate a new wallet (private key + address)",
		RunE: func(cmd *cobra.Command, args []string) error {
			w, err := wallet.NewRandomWallet()
			if err != nil {
				return err
			}

			fmt.Println("Address:", w.Address)
			fmt.Println("PrivateKey:", "0x"+w.PrivateKeyHex)
			fmt.Println("WARNING: store your private key securely and never commit it to git.")
			return nil
		},
	}
}
