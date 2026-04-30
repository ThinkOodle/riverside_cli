package cmd

import (
	"fmt"

	"github.com/riverside-cli/riverside/internal/api"
	"github.com/riverside-cli/riverside/internal/models"
	"github.com/spf13/cobra"
)

var (
	exportID            string
	exportListStudioID  string
	exportListProjectID string
	exportListStartDate string
	exportListEndDate   string
	exportListPage      int
	exportListAll       bool
)

func init() {
	rootCmd.AddCommand(exportCmd)
	exportCmd.AddCommand(exportListCmd)
	exportCmd.AddCommand(exportGetCmd)
	exportCmd.AddCommand(exportDeleteCmd)

	exportListCmd.Flags().StringVar(&exportListStudioID, "studio-id", "", "Filter exports by studio ID")
	exportListCmd.Flags().StringVar(&exportListProjectID, "project-id", "", "Filter exports by project ID")
	exportListCmd.Flags().StringVar(&exportListStartDate, "start-date", "", "Return exports created on or after this date (ISO 8601 or YYYY-MM-DD)")
	exportListCmd.Flags().StringVar(&exportListEndDate, "end-date", "", "Return exports created on or before this date (ISO 8601 or YYYY-MM-DD)")
	exportListCmd.Flags().IntVar(&exportListPage, "page", 1, "Page number for pagination (exports start at 1)")
	exportListCmd.Flags().BoolVar(&exportListAll, "all", false, "Auto-paginate and return all exports")

	exportGetCmd.Flags().StringVar(&exportID, "id", "", "Export ID")
	exportGetCmd.MarkFlagRequired("id")
	exportDeleteCmd.Flags().StringVar(&exportID, "id", "", "Export ID")
	exportDeleteCmd.MarkFlagRequired("id")
}

var exportCmd = &cobra.Command{
	Use:     "export",
	Aliases: []string{"exports"},
	Short:   "Manage exports",
}

var exportListCmd = &cobra.Command{
	Use:   "list",
	Short: "List exports",
	RunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("page") && exportListPage <= 0 {
			return fmt.Errorf("--page must be 1 or greater")
		}
		c, err := newClient()
		if err != nil {
			return err
		}
		params := models.ListExportsParams{
			StudioID:  exportListStudioID,
			ProjectID: exportListProjectID,
			StartDate: exportListStartDate,
			EndDate:   exportListEndDate,
		}
		if cmd.Flags().Changed("page") {
			params.Page = &exportListPage
		}
		svc := api.NewExportService(c)
		if exportListAll {
			resp, err := svc.ListAll(params)
			if err != nil {
				return err
			}
			return printResult(resp)
		}
		resp, err := svc.List(params)
		if err != nil {
			return err
		}
		return printResult(resp)
	},
}

var exportGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get an export by ID",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}
		resp, err := api.NewExportService(c).Get(exportID)
		if err != nil {
			return err
		}
		return printResult(resp)
	},
}

var exportDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Permanently delete an export",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}
		resp, err := api.NewExportService(c).Delete(exportID)
		if err != nil {
			return err
		}
		return printResult(resp)
	},
}
