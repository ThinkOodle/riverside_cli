package cmd

import (
	"fmt"

	"github.com/riverside-cli/riverside/internal/api"
	"github.com/riverside-cli/riverside/internal/models"
	"github.com/spf13/cobra"
)

var (
	recordingID            string
	recordingListStudioID  string
	recordingListProjectID string
	recordingListStartDate string
	recordingListEndDate   string
	recordingListPage      int
	recordingListAll       bool
)

func init() {
	rootCmd.AddCommand(recordingCmd)
	recordingCmd.AddCommand(recordingListCmd)
	recordingCmd.AddCommand(recordingGetCmd)
	recordingCmd.AddCommand(recordingDeleteCmd)

	recordingListCmd.Flags().StringVar(&recordingListStudioID, "studio-id", "", "Filter recordings by studio ID")
	recordingListCmd.Flags().StringVar(&recordingListProjectID, "project-id", "", "Filter recordings by project ID")
	recordingListCmd.Flags().StringVar(&recordingListStartDate, "start-date", "", "Return recordings created on or after this date (YYYY-MM-DD)")
	recordingListCmd.Flags().StringVar(&recordingListEndDate, "end-date", "", "Return recordings created on or before this date (YYYY-MM-DD)")
	recordingListCmd.Flags().IntVar(&recordingListPage, "page", 0, "Page number for pagination (recordings start at 0)")
	recordingListCmd.Flags().BoolVar(&recordingListAll, "all", false, "Auto-paginate and return all recordings")

	recordingGetCmd.Flags().StringVar(&recordingID, "id", "", "Recording ID")
	recordingGetCmd.MarkFlagRequired("id")
	recordingDeleteCmd.Flags().StringVar(&recordingID, "id", "", "Recording ID")
	recordingDeleteCmd.MarkFlagRequired("id")
}

var recordingCmd = &cobra.Command{
	Use:     "recording",
	Aliases: []string{"recordings"},
	Short:   "Manage recordings",
}

var recordingListCmd = &cobra.Command{
	Use:   "list",
	Short: "List recordings",
	RunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("page") && recordingListPage < 0 {
			return fmt.Errorf("--page must be 0 or greater")
		}
		c, err := newClient()
		if err != nil {
			return err
		}
		params := models.ListRecordingsParams{
			StudioID:  recordingListStudioID,
			ProjectID: recordingListProjectID,
			StartDate: recordingListStartDate,
			EndDate:   recordingListEndDate,
		}
		if cmd.Flags().Changed("page") {
			params.Page = &recordingListPage
		}
		svc := api.NewRecordingService(c)
		if recordingListAll {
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

var recordingGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get a recording by ID",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}
		resp, err := api.NewRecordingService(c).Get(recordingID)
		if err != nil {
			return err
		}
		return printResult(resp)
	},
}

var recordingDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Soft delete a recording",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}
		resp, err := api.NewRecordingService(c).Delete(recordingID)
		if err != nil {
			return err
		}
		return printResult(resp)
	},
}
