package api

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/riverside-cli/riverside/internal/client"
	"github.com/riverside-cli/riverside/internal/models"
)

const exportsBasePath = "/exports"

// ExportService handles export API calls.
type ExportService struct {
	client *client.Client
}

// NewExportService creates a new ExportService.
func NewExportService(c *client.Client) *ExportService {
	return &ExportService{client: c}
}

// List returns one page of exports.
func (s *ExportService) List(params models.ListExportsParams) (*models.ExportListResponse, error) {
	q := exportQuery(params)
	data, err := s.client.Get(exportsBasePath, q)
	if err != nil {
		return nil, fmt.Errorf("listing exports: %w", err)
	}

	var resp models.ExportListResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing exports list: %w", err)
	}
	return &resp, nil
}

// ListAll fetches all export pages, starting at params.Page when set.
func (s *ExportService) ListAll(params models.ListExportsParams) ([]models.Export, error) {
	startPage := 1
	if params.Page != nil {
		startPage = *params.Page
	}

	var all []models.Export
	seen := map[int]struct{}{}
	for page := startPage; ; page++ {
		if _, ok := seen[page]; ok {
			return nil, fmt.Errorf("paginating exports: repeated page %d", page)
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

// Get returns a single export by ID.
func (s *ExportService) Get(id string) (*models.Export, error) {
	data, err := s.client.Get(exportsBasePath+"/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, fmt.Errorf("getting export: %w", err)
	}

	var resp models.Export
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing export: %w", err)
	}
	return &resp, nil
}

// Delete permanently deletes an export.
func (s *ExportService) Delete(id string) (*models.DeleteResult, error) {
	if _, err := s.client.Delete(exportsBasePath + "/" + url.PathEscape(id)); err != nil {
		return nil, fmt.Errorf("deleting export: %w", err)
	}
	return &models.DeleteResult{ID: id, Deleted: true, Status: "deleted"}, nil
}

func exportQuery(params models.ListExportsParams) url.Values {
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
