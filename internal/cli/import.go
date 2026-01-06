package cli

import (
	"fmt"

	"github.com/haykhovhannisyan/mini-non-custodial-evm-wallet/internal/wallet"
	"github.com/spf13/cobra"
)

func NewImportCmd() *cobra.Command {
	var pk string

	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import wallet from private key and print derived address",
		RunE: func(cmd *cobra.Command, args []string) error {
			w, err := wallet.FromPrivateKeyHex(pk)
			if err != nil {
				return err
			}

			fmt.Println("Address:", w.Address)
			return nil
		},
	}

	cmd.Flags().StringVar(&pk, "private-key", "", "Private key hex (0x...)")
	_ = cmd.MarkFlagRequired("private-key")
	return cmd
}
