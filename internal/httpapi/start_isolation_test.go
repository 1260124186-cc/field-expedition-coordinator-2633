package httpapi

import (
	"bytes"
	"encoding/json"
	"github.com/example/field-expedition-coordinator/internal/app"
	"github.com/example/field-expedition-coordinator/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"
)

func createScheduledExpedition(t *testing.T, server http.Handler, topic, leader string) string {
	t.Helper()
	body := `{"zone_id":"cedar-grove","date":"2026-09-16","topic":"` + topic + `","leader":"` + leader + `"}`
	request := httptest.NewRequest(http.MethodPost, "/v1/expeditions", bytes.NewBufferString(body))
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", response.Code, response.Body.String())
	}
	var payload struct {
		Expedition model.Expedition `json:"expedition"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	return payload.Expedition.ID
}

func TestSequentialStartsKeepEachExpeditionLifecycleIsolated(t *testing.T) {
	server := New(app.New()).Routes()
	first := createScheduledExpedition(t, server, "canopy migration", "Ari")
	second := createScheduledExpedition(t, server, "cedar nesting", "Nora")

	for _, id := range []string{first, second} {
		request := httptest.NewRequest(http.MethodPost, "/v1/expeditions/"+id+"/sessions/start", nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("start %s status=%d body=%s", id, response.Code, response.Body.String())
		}
		var payload struct {
			Expedition model.Expedition `json:"expedition"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
			t.Fatalf("decode start %s: %v", id, err)
		}
		if payload.Expedition.ID != id || payload.Expedition.Status != model.Active {
			t.Fatalf("wrong lifecycle result for %s: %+v", id, payload.Expedition)
		}
	}
}
