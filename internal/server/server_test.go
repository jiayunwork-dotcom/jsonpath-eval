package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

var sampleDoc = map[string]interface{}{
	"store": map[string]interface{}{
		"book": []interface{}{
			map[string]interface{}{"title": "A", "price": 10.0},
			map[string]interface{}{"title": "B", "price": 20.0},
			map[string]interface{}{"title": "C", "price": 30.0},
		},
		"name": "MyStore",
	},
}

func TestHealthEndpoint(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}

func TestQueryEndpoint(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	payload := queryRequest{Path: "$.store.name", Doc: sampleDoc}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/query", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Count   int   `json:"count"`
		Results []any `json:"results"`
	}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp.Count != 1 {
		t.Errorf("expected 1 result, got %d", resp.Count)
	}
}

func TestQueryEndpoint_EmptyPath(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	body := []byte(`{"path":"","doc":{}}`)
	req := httptest.NewRequest(http.MethodPost, "/api/query", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestQueryEndpoint_NullDoc(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	body := []byte(`{"path":"$.x","doc":null}`)
	req := httptest.NewRequest(http.MethodPost, "/api/query", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestBatchEndpoint(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	payload := batchRequest{
		Paths: []string{"$.store.name", "$.store.book[0].title"},
		Doc:   sampleDoc,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/batch", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Results []batchResult `json:"results"`
	}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if len(resp.Results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(resp.Results))
	}
}

func TestParseEndpoint_Valid(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	body := []byte(`{"path":"$.store.book[*].title"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/parse", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp parseResponse
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if !resp.Valid {
		t.Errorf("expected valid=true, got error: %s", resp.Error)
	}
	if resp.Segments < 2 {
		t.Errorf("expected segments >= 2, got %d", resp.Segments)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	mux := New(Config{Addr: ":8080"})
	endpoints := []string{"/api/query", "/api/batch", "/api/parse"}
	for _, ep := range endpoints {
		req := httptest.NewRequest(http.MethodGet, ep, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s: expected 405, got %d", ep, rec.Code)
		}
	}
}
