package client

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestClient_Get_AuthorizationAndAccept(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if auth := r.Header.Get("Authorization"); auth != "Bearer test-key" {
			t.Errorf("expected Bearer test-key, got %s", auth)
		}
		if accept := r.Header.Get("Accept"); accept != "application/json" {
			t.Errorf("expected Accept application/json, got %s", accept)
		}
		return jsonResponse(http.StatusOK, `{"ok":true}`), nil
	})
	c := New("test-key", WithBaseURL("http://api.test"), WithHTTPClient(&http.Client{Transport: transport}))

	data, err := c.Get("/ping", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != `{"ok":true}` {
		t.Errorf("unexpected body: %s", data)
	}
}

func TestClient_Post_EncodesJSONBody(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", got)
		}
		buf := new(bytes.Buffer)
		if _, err := io.Copy(buf, r.Body); err != nil {
			t.Fatalf("reading body: %v", err)
		}
		var parsed map[string]string
		if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
			t.Fatalf("decoding: %v", err)
		}
		if parsed["email"] != "ada@example.com" {
			t.Errorf("expected email, got %s", parsed["email"])
		}
		return jsonResponse(http.StatusOK, `{}`), nil
	})
	c := New("test-key", WithBaseURL("http://api.test"), WithHTTPClient(&http.Client{Transport: transport}))

	if _, err := c.Post("/things", map[string]string{"email": "ada@example.com"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_Download_AcceptsAnyContent(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if got := r.Header.Get("Accept"); got != "*/*" {
			t.Errorf("expected Accept */*, got %s", got)
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("media bytes")),
		}, nil
	})
	c := New("test-key", WithBaseURL("http://api.test"), WithHTTPClient(&http.Client{Transport: transport}))

	data, err := c.Download("/download/file/file_1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(data) != "media bytes" {
		t.Errorf("unexpected data: %q", data)
	}
}

func TestClient_Error_ParsesValidationMessage(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusUnprocessableEntity, `{"statusCode":422,"message":"Validation failed","errors":[{"field":"email","message":"Invalid email format"}]}`), nil
	})
	c := New("test-key", WithBaseURL("http://api.test"), WithHTTPClient(&http.Client{Transport: transport}))

	_, err := c.Get("/bad", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 422 || apiErr.Message != "Validation failed" {
		t.Errorf("unexpected api error: %+v", apiErr)
	}
}
