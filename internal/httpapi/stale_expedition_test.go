package httpapi

import (
    "bytes"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "github.com/example/field-expedition-coordinator/internal/app"
)

func TestStaleExpeditionDoesNotReusePriorActiveSession(t *testing.T) {
    server := New(app.New()).Routes()
    valid := httptest.NewRecorder()
    server.ServeHTTP(valid, httptest.NewRequest(http.MethodPost, "/v1/observations", bytes.NewBufferString(`{"expedition_id":"demo-active","observer":"Lin","species":"hawk","latitude":35.12,"longitude":139.12,"notes":"saw a hawk circling cedar canopy"}`)))
    if valid.Code != http.StatusCreated { t.Fatalf("prime request status=%d body=%s", valid.Code, valid.Body.String()) }
    stale := httptest.NewRecorder()
    server.ServeHTTP(stale, httptest.NewRequest(http.MethodPost, "/v1/observations", bytes.NewBufferString(`{"expedition_id":"expired-expedition","observer":"Noa","species":"swift","latitude":35.13,"longitude":139.13,"notes":"saw a swift crossing canopy edge"}`)))
    if stale.Code != http.StatusBadRequest || !strings.Contains(stale.Body.String(), "unknown expedition") { t.Fatalf("stale id must be rejected, status=%d body=%s", stale.Code, stale.Body.String()) }
}

func TestActiveExpeditionStillAcceptsIndependentObservation(t *testing.T) {
    server := New(app.New()).Routes()
    response := httptest.NewRecorder()
    server.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/v1/observations", bytes.NewBufferString(`{"expedition_id":"demo-active","observer":"Mio","species":"kestrel","latitude":35.14,"longitude":139.14,"notes":"watched kestrel above cedar opening"}`)))
    if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), "under_review") { t.Fatalf("active request status=%d body=%s", response.Code, response.Body.String()) }
}
