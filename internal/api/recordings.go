package api

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/riverside-cli/riverside/internal/client"
	"github.com/riverside-cli/riverside/internal/models"
)

const recordingsBasePath = "/recordings"

// RecordingService handles recording API calls.
type RecordingService struct {
	client *client.Client
}

// NewRecordingService creates a new RecordingService.
func NewRecordingService(c *client.Client) *RecordingService {
	return &RecordingService{client: c}
}

// List returns one page of recordings.
func (s *RecordingService) List(params models.ListRecordingsParams) (*models.RecordingListResponse, error) {
	q := recordingQuery(params)
	data, err := s.client.Get(recordingsBasePath, q)
	if err != nil {
		return nil, fmt.Errorf("listing recordings: %w", err)
	}

	var resp models.RecordingListResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing recordings list: %w", err)
	}
	return &resp, nil
}

// ListAll fetches all recording pages, starting at params.Page when set.
func (s *RecordingService) ListAll(params models.ListRecordingsParams) ([]models.Recording, error) {
	startPage := 0
	if params.Page != nil {
		startPage = *params.Page
	}

	var all []models.Recording
	seen := map[int]struct{}{}
	for page := startPage; ; page++ {
		if _, ok := seen[page]; ok {
			return nil, fmt.Errorf("paginating recordings: repeated page %d", page)
		}
		seen[page] = struct{}{}
		params.Page = &page

		resp, err := s.List(params)
		if err != nil {
			return nil, err
		}
		all = append(all, resp.Data...)
		if resp.NextPageURL == nil || *resp.NextPageURL == "" {
			break
		}
	}
	return all, nil
}

// Get returns a single recording by ID.
func (s *RecordingService) Get(id string) (*models.Recording, error) {
	data, err := s.client.Get(recordingsBasePath+"/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, fmt.Errorf("getting recording: %w", err)
	}

	var resp models.Recording
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing recording: %w", err)
	}
	return &resp, nil
}

// Delete soft deletes a recording and its associated tracks/files.
func (s *RecordingService) Delete(id string) (*models.DeleteResult, error) {
	if _, err := s.client.Delete(recordingsBasePath + "/" + url.PathEscape(id)); err != nil {
		return nil, fmt.Errorf("deleting recording: %w", err)
	}
	return &models.DeleteResult{ID: id, Deleted: true, Status: "accepted"}, nil
}

func recordingQuery(params models.ListRecordingsParams) url.Values {
	q := url.Values{}
	if params.StudioID != "" {
		q.Set("studioId", params.StudioID)
	}
	if params.ProjectID != "" {
		q.Set("projectId", params.ProjectID)
	}
	if params.StartDate != "" {
		q.Set("start_date", params.StartDate)
	}
	if params.EndDate != "" {
		q.Set("end_date", params.EndDate)
	}
	if params.Page != nil {
		q.Set("page", fmt.Sprintf("%d", *params.Page))
	}
	return q
}
