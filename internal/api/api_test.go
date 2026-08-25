package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSolveEndpoint(t *testing.T) {
	s := New(":0")
	body := bytes.NewReader([]byte(`{"resistance":5e-4,"conductance":2e-3,"current":1,"length":5000}`))
	req := httptest.NewRequest(http.MethodPost, "/api/solve", body)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out solveResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Alpha != 0.001 || len(out.Profile) != 21 {
		t.Fatalf("solve=%+v", out)
	}
	if s.Book().Len() != 1 {
		t.Fatalf("book len=%d", s.Book().Len())
	}
}

func TestSolveZeroConductance(t *testing.T) {
	s := New(":0")
	body := bytes.NewReader([]byte(`{"resistance":5e-4,"conductance":0,"current":1,"length":5000}`))
	req := httptest.NewRequest(http.MethodPost, "/api/solve", body)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out solveResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Impedance != nil {
		t.Fatalf("impedance should be null, got %v", out.Impedance)
	}
}

func TestCheckEndpoint(t *testing.T) {
	s := New(":0")
	body := bytes.NewReader([]byte(`{"resistance":5e-4,"conductance":2e-3,"current":1,"length":5000}`))
	req := httptest.NewRequest(http.MethodPost, "/api/check", body)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "Pass") {
		t.Fatalf("check body=%s", rec.Body.String())
	}
}

func TestHealthEndpoint(t *testing.T) {
	s := New(":0")
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
}
