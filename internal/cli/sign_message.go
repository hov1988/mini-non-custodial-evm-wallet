package cli

import (
	"fmt"

	"github.com/haykhovhannisyan/mini-non-custodial-evm-wallet/internal/wallet"
	"github.com/spf13/cobra"
)

func NewSignMessageCmd() *cobra.Command {
	var pk string
	var msg string

	cmd := &cobra.Command{
		Use:   "sign-message",
		Short: "Sign a message using personal_sign format",
		RunE: func(cmd *cobra.Command, args []string) error {
			sig, err := wallet.SignPersonalMessage(pk, msg)
			if err != nil {
				return err
			}
			fmt.Println(sig)
			return nil
		},
	}

	cmd.Flags().StringVar(&pk, "private-key", "", "Private key hex (0x...)")
	cmd.Flags().StringVar(&msg, "message", "", "Message to sign")
	_ = cmd.MarkFlagRequired("private-key")
	_ = cmd.MarkFlagRequired("message")
	return cmd
}
