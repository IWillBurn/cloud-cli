package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mws/pkg/action"
)

func newProfileListCmd(cfg *action.Config) *cobra.Command {
	client := action.NewList(cfg)

	return &cobra.Command{
		Use:   "list",
		Short: "List profiles",
		RunE: func(cmd *cobra.Command, _ []string) error {
			profiles, err := client.Run()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(profiles) == 0 {
				fmt.Fprintln(out, "No profiles found")
				return nil
			}
			fmt.Fprintf(out, "%-20s %-20s %s\n", "NAME", "USER", "PROJECT")
			for _, p := range profiles {
				fmt.Fprintf(out, "%-20s %-20s %s\n", p.Name, p.User, p.Project)
			}
			return nil
		},
	}
}
