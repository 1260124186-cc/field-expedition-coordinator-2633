package httpapi

import (
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "github.com/example/field-expedition-coordinator/internal/app"
)
func TestRetiredExpeditionSnapshotDoesNotRevealPreviousSession(t *testing.T) {
 server:=New(app.New()).Routes()
 prime:=httptest.NewRecorder();server.ServeHTTP(prime,httptest.NewRequest(http.MethodGet,"/v1/expeditions/demo-active",nil))
 if prime.Code != http.StatusOK { t.Fatalf("prime status=%d body=%s",prime.Code,prime.Body.String()) }
 stale:=httptest.NewRecorder();server.ServeHTTP(stale,httptest.NewRequest(http.MethodGet,"/v1/expeditions/retired-remote-session",nil))
 if stale.Code != http.StatusNotFound || !strings.Contains(stale.Body.String(),"unknown expedition") { t.Fatalf("retired expedition must remain unknown, status=%d body=%s",stale.Code,stale.Body.String()) }
}

func TestKnownExpeditionSnapshotRemainsAvailable(t *testing.T) {
 server:=New(app.New()).Routes(); response:=httptest.NewRecorder()
 server.ServeHTTP(response,httptest.NewRequest(http.MethodGet,"/v1/expeditions/demo-active",nil))
 if response.Code != http.StatusOK || !strings.Contains(response.Body.String(),"demo-session") { t.Fatalf("known snapshot status=%d body=%s",response.Code,response.Body.String()) }
}
