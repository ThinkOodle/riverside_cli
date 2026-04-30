package cmd

import (
	"fmt"
	"os"

	"github.com/riverside-cli/riverside/internal/api"
	"github.com/riverside-cli/riverside/internal/models"
	"github.com/spf13/cobra"
)

var (
	downloadFileID            string
	downloadExportID          string
	downloadRecordingID       string
	downloadTranscriptionType string
	downloadTranscriptionName string
	downloadOutputFile        string
)

func init() {
	rootCmd.AddCommand(downloadCmd)
	downloadCmd.AddCommand(downloadFileCmd)
	downloadCmd.AddCommand(downloadExportCmd)
	downloadCmd.AddCommand(downloadTranscriptionCmd)

	downloadFileCmd.Flags().StringVar(&downloadFileID, "id", "", "File ID from a recording track download_url")
	downloadFileCmd.Flags().StringVar(&downloadOutputFile, "output-file", "", "Destination path, or - for stdout")
	downloadFileCmd.MarkFlagRequired("id")
	downloadFileCmd.MarkFlagRequired("output-file")

	downloadExportCmd.Flags().StringVar(&downloadExportID, "id", "", "Export ID")
	downloadExportCmd.Flags().StringVar(&downloadOutputFile, "output-file", "", "Destination path, or - for stdout")
	downloadExportCmd.MarkFlagRequired("id")
	downloadExportCmd.MarkFlagRequired("output-file")

	downloadTranscriptionCmd.Flags().StringVar(&downloadRecordingID, "recording-id", "", "Recording ID")
	downloadTranscriptionCmd.Flags().StringVar(&downloadTranscriptionType, "type", "txt", "Transcription format: txt or srt")
	downloadTranscriptionCmd.Flags().StringVar(&downloadTranscriptionName, "file-name", "", "Optional custom file name sent to Riverside")
	downloadTranscriptionCmd.Flags().StringVar(&downloadOutputFile, "output-file", "", "Destination path, or - for stdout")
	downloadTranscriptionCmd.MarkFlagRequired("recording-id")
	downloadTranscriptionCmd.MarkFlagRequired("output-file")
}

var downloadCmd = &cobra.Command{
	Use:   "download",
	Short: "Download Riverside media and transcript files",
}

var downloadFileCmd = &cobra.Command{
	Use:   "file",
	Short: "Download a recording track file",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}
		data, err := api.NewDownloadService(c).File(downloadFileID)
		if err != nil {
			return err
		}
		return writeDownload(data, downloadOutputFile)
	},
}

var downloadExportCmd = &cobra.Command{
	Use:   "export",
	Short: "Download an export file",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}
		data, err := api.NewDownloadService(c).Export(downloadExportID)
		if err != nil {
			return err
		}
		return writeDownload(data, downloadOutputFile)
	},
}

var downloadTranscriptionCmd = &cobra.Command{
	Use:   "transcription",
	Short: "Download a recording transcript",
	RunE: func(cmd *cobra.Command, args []string) error {
		if downloadTranscriptionType != "txt" && downloadTranscriptionType != "srt" {
			return fmt.Errorf("--type must be txt or srt")
		}
		c, err := newClient()
		if err != nil {
			return err
		}
		data, err := api.NewDownloadService(c).Transcription(downloadRecordingID, downloadTranscriptionType, downloadTranscriptionName)
		if err != nil {
			return err
		}
		return writeDownload(data, downloadOutputFile)
	},
}

func writeDownload(data []byte, path string) error {
	if path == "-" {
		_, err := os.Stdout.Write(data)
		return err
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("writing download to %s: %w", path, err)
	}
	return printResult(models.DownloadResult{Path: path, BytesWritten: len(data)})
}
