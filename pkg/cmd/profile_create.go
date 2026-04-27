package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mws/pkg/action"
)

func newProfileCreateCmd(cfg *action.Config) *cobra.Command {
	client := action.NewCreate(cfg)

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new profile",
		RunE: func(cmd *cobra.Command, _ []string) error {
			p, err := client.Run()
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Profile %q created\n", p.Name)
			return nil
		},
	}

	f := cmd.Flags()
	f.StringVar(&client.Name, "name", "", "profile name (required)")
	f.StringVar(&client.User, "user", "", "user name")
	f.StringVar(&client.Project, "project", "", "project name")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}
