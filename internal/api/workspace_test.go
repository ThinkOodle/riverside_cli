package api

import (
	"net/http"
	"testing"

	"github.com/riverside-cli/riverside/internal/models"
)

func TestWorkspaceService_List(t *testing.T) {
	svc := NewWorkspaceService(newTestClient(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/productions" {
			t.Errorf("expected /productions, got %s", r.URL.Path)
		}
		return jsonResponse(t, http.StatusOK, []models.Production{
			{ID: "prod_1", Name: "Show", Studios: []models.Studio{{ID: "studio_1", Name: "Main"}}},
		}), nil
	}))

	resp, err := svc.List()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp) != 1 || resp[0].ID != "prod_1" || resp[0].Studios[0].ID != "studio_1" {
		t.Errorf("unexpected productions: %+v", resp)
	}
}
