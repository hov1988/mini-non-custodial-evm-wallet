package cli

import "github.com/spf13/cobra"

func NewRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "wallet",
		Short: "Mini non-custodial EVM wallet (Go)",
	}

	// Subcommands
	cmd.AddCommand(NewNewCmd())
	cmd.AddCommand(NewImportCmd())
	cmd.AddCommand(NewAddressCmd())
	cmd.AddCommand(NewSendCmd())
	cmd.AddCommand(NewSignMessageCmd())

	return cmd
}

func Execute() error {
	return NewRootCmd().Execute()
}
