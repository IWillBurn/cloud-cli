package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mws/pkg/action"
)

func newProfileDeleteCmd(cfg *action.Config) *cobra.Command {
	client := action.NewDelete(cfg)

	var name string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a profile",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := client.Run(name); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Profile %q deleted\n", name)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "profile name (required)")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}
