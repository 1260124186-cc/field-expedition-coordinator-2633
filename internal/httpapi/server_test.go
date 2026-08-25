package httpapi

import (
	"bytes"
	"github.com/example/field-expedition-coordinator/internal/app"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServerCreatesExpedition(t *testing.T) {
	server := New(app.New()).Routes()
	request := httptest.NewRequest(http.MethodPost, "/v1/expeditions", bytes.NewBufferString(`{"zone_id":"cedar-grove","date":"2026-09-16","topic":"canopy survey","leader":"Ari"}`))
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
