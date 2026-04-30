package api

import (
	"net/http"
	"testing"

	"github.com/riverside-cli/riverside/internal/models"
)

func TestRecordingService_List(t *testing.T) {
	page := 2
	svc := NewRecordingService(newTestClient(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/recordings" {
			t.Errorf("expected /recordings, got %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("studioId") != "studio_1" {
			t.Errorf("expected studioId=studio_1, got %s", q.Get("studioId"))
		}
		if q.Get("projectId") != "proj_1" {
			t.Errorf("expected projectId=proj_1, got %s", q.Get("projectId"))
		}
		if q.Get("start_date") != "2026-01-01" || q.Get("end_date") != "2026-01-31" {
			t.Errorf("unexpected date filters: %s %s", q.Get("start_date"), q.Get("end_date"))
		}
		if q.Get("page") != "2" {
			t.Errorf("expected page=2, got %s", q.Get("page"))
		}
		return jsonResponse(t, http.StatusOK, models.RecordingListResponse{
			Page:       2,
			TotalItems: 1,
			TotalPages: 3,
			Data:       []models.Recording{{RecordingID: "rec_1"}},
		}), nil
	}))

	resp, err := svc.List(models.ListRecordingsParams{
		StudioID: "studio_1", ProjectID: "proj_1", StartDate: "2026-01-01", EndDate: "2026-01-31", Page: &page,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].RecordingID != "rec_1" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestRecordingService_ListAll_StartsAtZeroAndFollowsNextPage(t *testing.T) {
	next := "http://api.test/recordings?page=1"
	var pages []string
	svc := NewRecordingService(newTestClient(func(r *http.Request) (*http.Response, error) {
		pages = append(pages, r.URL.Query().Get("page"))
		if len(pages) == 1 {
			return jsonResponse(t, http.StatusOK, models.RecordingListResponse{
				Page: 0, NextPageURL: &next, Data: []models.Recording{{RecordingID: "rec_1"}},
			}), nil
		}
		return jsonResponse(t, http.StatusOK, models.RecordingListResponse{
			Page: 1, Data: []models.Recording{{RecordingID: "rec_2"}},
		}), nil
	}))

	resp, err := svc.ListAll(models.ListRecordingsParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp) != 2 || resp[0].RecordingID != "rec_1" || resp[1].RecordingID != "rec_2" {
		t.Errorf("unexpected recordings: %+v", resp)
	}
	if len(pages) != 2 || pages[0] != "0" || pages[1] != "1" {
		t.Errorf("expected pages 0,1; got %v", pages)
	}
}

func TestRecordingService_Delete(t *testing.T) {
	svc := NewRecordingService(newTestClient(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/recordings/rec_1" {
			t.Errorf("expected /recordings/rec_1, got %s", r.URL.Path)
		}
		return rawResponse(http.StatusAccepted, nil), nil
	}))

	resp, err := svc.Delete("rec_1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Deleted || resp.Status != "accepted" {
		t.Errorf("unexpected delete result: %+v", resp)
	}
}
