package cmd

import (
	"github.com/riverside-cli/riverside/internal/api"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(workspaceCmd)
	workspaceCmd.AddCommand(workspaceListCmd)
}

var workspaceCmd = &cobra.Command{
	Use:     "workspace",
	Aliases: []string{"production", "productions"},
	Short:   "List workspace productions, studios, and projects",
}

var workspaceListCmd = &cobra.Command{
	Use:   "list",
	Short: "List productions in the current workspace",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}
		resp, err := api.NewWorkspaceService(c).List()
		if err != nil {
			return err
		}
		return printResult(resp)
	},
}
