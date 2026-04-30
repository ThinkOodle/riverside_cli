package api

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"

	"github.com/riverside-cli/riverside/internal/client"
	"github.com/riverside-cli/riverside/internal/models"
)

// RegistrantService handles webinar registrant API calls.
type RegistrantService struct {
	client *client.Client
}

// NewRegistrantService creates a new RegistrantService.
func NewRegistrantService(c *client.Client) *RegistrantService {
	return &RegistrantService{client: c}
}

// Create registers a participant for an event.
func (s *RegistrantService) Create(eventID string, req models.CreateRegistrantRequest) (*models.CreateRegistrantResponse, error) {
	data, err := s.client.Post(registrantsPath(eventID), req)
	if err != nil {
		return nil, fmt.Errorf("creating registrant: %w", err)
	}

	var resp models.CreateRegistrantResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing registrant response: %w", err)
	}
	return &resp, nil
}

// List returns one cursor-paginated page of event registrants.
func (s *RegistrantService) List(eventID string, params models.ListRegistrantsParams) (*models.RegistrantListResponse, error) {
	data, err := s.client.Get(registrantsPath(eventID), registrantQuery(params))
	if err != nil {
		return nil, fmt.Errorf("listing registrants: %w", err)
	}

	var resp models.RegistrantListResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing registrants list: %w", err)
	}
	return &resp, nil
}

// ListAll fetches all registrants, honoring params.Limit when set.
func (s *RegistrantService) ListAll(eventID string, params models.ListRegistrantsParams) (*models.RegistrantListAllResponse, error) {
	if params.Limit <= 0 {
		params.Limit = 500
	}

	var all []models.Registrant
	cursor := params.Cursor
	seen := map[string]struct{}{}
	for {
		params.Cursor = cursor
		resp, err := s.List(eventID, params)
		if err != nil {
			return nil, err
		}
		all = append(all, resp.Items...)
		if resp.Page.NextCursor == "" {
			return &models.RegistrantListAllResponse{EventID: resp.EventID, Items: all}, nil
		}
		if _, ok := seen[resp.Page.NextCursor]; ok {
			return nil, fmt.Errorf("paginating registrants: server returned repeated cursor %q", resp.Page.NextCursor)
		}
		seen[resp.Page.NextCursor] = struct{}{}
		cursor = resp.Page.NextCursor
	}
}

func registrantsPath(eventID string) string {
	return "/events/" + url.PathEscape(eventID) + "/registrants"
}

func registrantQuery(params models.ListRegistrantsParams) url.Values {
	q := url.Values{}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.Cursor != "" {
		q.Set("cursor", params.Cursor)
	}
	if params.Sort != "" {
		q.Set("sort", params.Sort)
	}
	if params.Order != "" {
		q.Set("order", params.Order)
	}
	if params.Approved != nil {
		q.Set("approved", strconv.FormatBool(*params.Approved))
	}
	if params.Participated != nil {
		q.Set("participated", strconv.FormatBool(*params.Participated))
	}
	if params.Search != "" {
		q.Set("search", params.Search)
	}
	if params.UpdatedAfter != "" {
		q.Set("updated_after", params.UpdatedAfter)
	}
	return q
}
