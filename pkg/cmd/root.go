package cmd

import (
	"github.com/spf13/cobra"

	"mws/pkg/action"
)

func NewRootCmd(cfg *action.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "mws",
		Short:        "mws — CLI for managing profiles",
		Long:         "mws manages profiles stored as YAML files in the current directory.",
		SilenceUsage: true,
	}
	cmd.AddCommand(newProfileCmd(cfg))
	return cmd
}
