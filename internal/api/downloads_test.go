package api

import (
	"net/http"
	"testing"
)

func TestDownloadService_Transcription(t *testing.T) {
	svc := NewDownloadService(newTestClient(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/download/transcription/rec_1" {
			t.Errorf("expected transcription path, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("type") != "srt" {
			t.Errorf("expected type=srt, got %s", r.URL.Query().Get("type"))
		}
		if r.URL.Query().Get("fileName") != "episode-12" {
			t.Errorf("expected fileName=episode-12, got %s", r.URL.Query().Get("fileName"))
		}
		if r.Header.Get("Accept") != "*/*" {
			t.Errorf("expected Accept */*, got %s", r.Header.Get("Accept"))
		}
		return rawResponse(http.StatusOK, []byte("1\n00:00:00,000 --> 00:00:01,000\nHello")), nil
	}))

	data, err := svc.Transcription("rec_1", "srt", "episode-12")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) == "" {
		t.Fatal("expected transcript data")
	}
}

func TestDownloadService_FileAndExport(t *testing.T) {
	var paths []string
	svc := NewDownloadService(newTestClient(func(r *http.Request) (*http.Response, error) {
		paths = append(paths, r.URL.Path)
		return rawResponse(http.StatusOK, []byte("bytes")), nil
	}))

	if _, err := svc.File("file_1"); err != nil {
		t.Fatalf("file: %v", err)
	}
	if _, err := svc.Export("exp_1"); err != nil {
		t.Fatalf("export: %v", err)
	}
	if len(paths) != 2 || paths[0] != "/download/file/file_1" || paths[1] != "/download/export/exp_1" {
		t.Errorf("unexpected paths: %v", paths)
	}
}
