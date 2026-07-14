package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	healthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if !strings.Contains(w.Body.String(), `"status":"ok"`) {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestHealthHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	w := httptest.NewRecorder()

	healthHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

func TestGreetHandler(t *testing.T) {
	body := strings.NewReader(`{"name":"World"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/greet", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	greetHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if !strings.Contains(w.Body.String(), `"message":"Hello, World!"`) {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestGreetHandler_EmptyName(t *testing.T) {
	body := strings.NewReader(`{"name":""}`)
	req := httptest.NewRequest(http.MethodPost, "/api/greet", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	greetHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGreetHandler_InvalidJSON(t *testing.T) {
	body := strings.NewReader(`invalid`)
	req := httptest.NewRequest(http.MethodPost, "/api/greet", body)
	w := httptest.NewRecorder()

	greetHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGreetHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/greet", nil)
	w := httptest.NewRecorder()

	greetHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}
