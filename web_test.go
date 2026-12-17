package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"ok":true`) ||
		!strings.Contains(body, `"agente":"ara1132"`) || !strings.Contains(body, `"porta":11320`) {
		t.Fatal(body)
	}
}

func TestPageAndDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1132") {
		t.Fatal("page")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `"most_affected":"lower_back"`) ||
		!strings.Contains(body, `"signal":"seek_professional"`) {
		t.Fatal(body)
	}
}

func TestAnalyzeEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	body := `{"records":[{"date":"2026-12-17","region":"neck","discomfort":4,"duration_min":120,"activity":"desk work"}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"most_affected":"neck"`) {
		t.Fatal(rec.Body.String())
	}
	// PT key alias "registros" is accepted too.
	rec = httptest.NewRecorder()
	body = `{"registros":[{"date":"2026-12-17","region":"lombar","discomfort":8,"duration_min":60,"activity":"computador"}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"signal":"monitor"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/analyze", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET analyze should 405")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/analyze",
		strings.NewReader(`{"records":[{"date":"2026-12-17","region":"neck","discomfort":99,"activity":"x"}]}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("out-of-range discomfort should 400")
	}
}
