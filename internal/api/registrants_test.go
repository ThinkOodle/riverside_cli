package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/riverside-cli/riverside/internal/models"
)

func TestRegistrantService_Create(t *testing.T) {
	svc := NewRegistrantService(newTestClient(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.Path != "/events/event_1/registrants" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body models.CreateRegistrantRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decoding body: %v", err)
		}
		if body.Email != "ada@example.com" || body.FirstName != "Ada" || body.LastName != "Lovelace" {
			t.Errorf("unexpected body: %+v", body)
		}
		return jsonResponse(t, http.StatusOK, models.CreateRegistrantResponse{
			EventID: "event_1",
			JoinURL: "https://riverside.fm/webinar/event_1?token=abc",
		}), nil
	}))

	resp, err := svc.Create("event_1", models.CreateRegistrantRequest{
		Email: "ada@example.com", FirstName: "Ada", LastName: "Lovelace",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.EventID != "event_1" || resp.JoinURL == "" {
		t.Errorf("unexpected response: %+v", resp)
	}
}

func TestRegistrantService_ListFilters(t *testing.T) {
	approved := false
	participated := true
	svc := NewRegistrantService(newTestClient(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		want := map[string]string{
			"limit":         "50",
			"cursor":        "cur",
			"sort":          "email",
			"order":         "asc",
			"approved":      "false",
			"participated":  "true",
			"search":        "ada",
			"updated_after": "2026-01-01T00:00:00Z",
		}
		for k, v := range want {
			if q.Get(k) != v {
				t.Errorf("expected %s=%s, got %s", k, v, q.Get(k))
			}
		}
		return jsonResponse(t, http.StatusOK, models.RegistrantListResponse{
			EventID: "event_1",
			Items:   []models.Registrant{{Email: "ada@example.com", Approved: false, Participated: true}},
			Page:    models.RegistrantPage{Limit: 50},
		}), nil
	}))

	resp, err := svc.List("event_1", models.ListRegistrantsParams{
		Limit: 50, Cursor: "cur", Sort: "email", Order: "asc", Approved: &approved,
		Participated: &participated, Search: "ada", UpdatedAfter: "2026-01-01T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].Email != "ada@example.com" {
		t.Errorf("unexpected registrants: %+v", resp)
	}
}

func TestRegistrantService_ListAllDetectsRepeatedCursor(t *testing.T) {
	var calls int
	svc := NewRegistrantService(newTestClient(func(r *http.Request) (*http.Response, error) {
		calls++
		return jsonResponse(t, http.StatusOK, models.RegistrantListResponse{
			EventID: "event_1",
			Items:   []models.Registrant{{Email: "ada@example.com"}},
			Page:    models.RegistrantPage{Limit: 500, NextCursor: "same"},
		}), nil
	}))

	_, err := svc.ListAll("event_1", models.ListRegistrantsParams{})
	if err == nil {
		t.Fatal("expected repeated cursor error")
	}
	if calls != 2 {
		t.Errorf("expected 2 calls, got %d", calls)
	}
}
