package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mws/pkg/action"
)

func newProfileGetCmd(cfg *action.Config) *cobra.Command {
	client := action.NewGet(cfg)

	var name string
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get a profile by name",
		RunE: func(cmd *cobra.Command, _ []string) error {
			p, err := client.Run(name)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "name:    %s\nuser:    %s\nproject: %s\n", p.Name, p.User, p.Project)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "profile name (required)")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}
