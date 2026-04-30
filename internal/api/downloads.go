package api

import (
	"fmt"
	"net/url"

	"github.com/riverside-cli/riverside/internal/client"
)

const downloadsBasePath = "/download"

// DownloadService handles Riverside download endpoints.
type DownloadService struct {
	client *client.Client
}

// NewDownloadService creates a new DownloadService.
func NewDownloadService(c *client.Client) *DownloadService {
	return &DownloadService{client: c}
}

// File downloads a recording track file by file ID.
func (s *DownloadService) File(id string) ([]byte, error) {
	data, err := s.client.Download(downloadsBasePath+"/file/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, fmt.Errorf("downloading file: %w", err)
	}
	return data, nil
}

// Export downloads an export file by export ID.
func (s *DownloadService) Export(id string) ([]byte, error) {
	data, err := s.client.Download(downloadsBasePath+"/export/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, fmt.Errorf("downloading export: %w", err)
	}
	return data, nil
}

// Transcription downloads a recording transcription in the requested format.
func (s *DownloadService) Transcription(recordingID, fileType, fileName string) ([]byte, error) {
	q := url.Values{}
	if fileType != "" {
		q.Set("type", fileType)
	}
	if fileName != "" {
		q.Set("fileName", fileName)
	}
	data, err := s.client.Download(downloadsBasePath+"/transcription/"+url.PathEscape(recordingID), q)
	if err != nil {
		return nil, fmt.Errorf("downloading transcription: %w", err)
	}
	return data, nil
}
