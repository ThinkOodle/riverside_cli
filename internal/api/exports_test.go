package api

import (
	"net/http"
	"testing"

	"github.com/riverside-cli/riverside/internal/models"
)

func TestExportService_ListAll_StartsAtOne(t *testing.T) {
	next := "http://api.test/exports?page=2"
	var pages []string
	svc := NewExportService(newTestClient(func(r *http.Request) (*http.Response, error) {
		pages = append(pages, r.URL.Query().Get("page"))
		if len(pages) == 1 {
			return jsonResponse(t, http.StatusOK, models.ExportListResponse{
				Page: 1, NextPageURL: &next, Data: []models.Export{{ExportID: "exp_1"}},
			}), nil
		}
		return jsonResponse(t, http.StatusOK, models.ExportListResponse{
			Page: 2, Data: []models.Export{{ExportID: "exp_2"}},
		}), nil
	}))

	resp, err := svc.ListAll(models.ListExportsParams{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp) != 2 || resp[0].ExportID != "exp_1" || resp[1].ExportID != "exp_2" {
		t.Errorf("unexpected exports: %+v", resp)
	}
	if len(pages) != 2 || pages[0] != "1" || pages[1] != "2" {
		t.Errorf("expected pages 1,2; got %v", pages)
	}
}

func TestExportService_GetAndDelete(t *testing.T) {
	var calls int
	svc := NewExportService(newTestClient(func(r *http.Request) (*http.Response, error) {
		calls++
		switch calls {
		case 1:
			if r.Method != http.MethodGet || r.URL.Path != "/exports/exp_1" {
				t.Errorf("unexpected get request: %s %s", r.Method, r.URL.Path)
			}
			return jsonResponse(t, http.StatusOK, models.Export{ExportID: "exp_1", Status: "ready"}), nil
		case 2:
			if r.Method != http.MethodDelete || r.URL.Path != "/exports/exp_1" {
				t.Errorf("unexpected delete request: %s %s", r.Method, r.URL.Path)
			}
			return rawResponse(http.StatusNoContent, nil), nil
		default:
			t.Fatalf("unexpected call %d", calls)
		}
		return nil, nil
	}))

	exp, err := svc.Get("exp_1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if exp.ExportID != "exp_1" || exp.Status != "ready" {
		t.Errorf("unexpected export: %+v", exp)
	}
	deleted, err := svc.Delete("exp_1")
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if !deleted.Deleted || deleted.Status != "deleted" {
		t.Errorf("unexpected delete result: %+v", deleted)
	}
}
