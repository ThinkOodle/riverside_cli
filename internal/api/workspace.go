package api

import (
	"encoding/json"
	"fmt"

	"github.com/riverside-cli/riverside/internal/client"
	"github.com/riverside-cli/riverside/internal/models"
)

const productionsBasePath = "/productions"

// WorkspaceService handles workspace production API calls.
type WorkspaceService struct {
	client *client.Client
}

// NewWorkspaceService creates a new WorkspaceService.
func NewWorkspaceService(c *client.Client) *WorkspaceService {
	return &WorkspaceService{client: c}
}

// List returns all productions in the workspace, including studios/projects.
func (s *WorkspaceService) List() ([]models.Production, error) {
	data, err := s.client.Get(productionsBasePath, nil)
	if err != nil {
		return nil, fmt.Errorf("listing workspace productions: %w", err)
	}

	var resp []models.Production
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing workspace productions: %w", err)
	}
	return resp, nil
}
