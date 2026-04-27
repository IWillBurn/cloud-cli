package cmd

import (
	"github.com/spf13/cobra"

	"mws/pkg/action"
)

func newProfileCmd(cfg *action.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Manage profiles",
	}
	cmd.AddCommand(
		newProfileCreateCmd(cfg),
		newProfileGetCmd(cfg),
		newProfileListCmd(cfg),
		newProfileDeleteCmd(cfg),
	)
	return cmd
}
