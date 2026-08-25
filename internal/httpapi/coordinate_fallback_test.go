package httpapi

import (
 "bytes"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "github.com/example/field-expedition-coordinator/internal/app"
)
func TestOutOfZoneCoordinatesDoNotReuseEarlierObservation(t *testing.T) {
 server := New(app.New()).Routes()
 prime:=httptest.NewRecorder(); server.ServeHTTP(prime,httptest.NewRequest(http.MethodPost,"/v1/observations",bytes.NewBufferString(`{"expedition_id":"demo-active","observer":"Lin","species":"warbler","latitude":35.12,"longitude":139.12,"notes":"heard an owl beyond the cedar trail"}`)))
 if prime.Code != http.StatusCreated { t.Fatalf("prime status=%d body=%s",prime.Code,prime.Body.String()) }
 stale:=httptest.NewRecorder(); server.ServeHTTP(stale,httptest.NewRequest(http.MethodPost,"/v1/observations",bytes.NewBufferString(`{"expedition_id":"demo-active","observer":"Mio","species":"hawk","latitude":35.8,"longitude":139.8,"notes":"saw a hawk far beyond cedar boundary"}`)))
 if stale.Code != http.StatusBadRequest || !strings.Contains(stale.Body.String(),"outside habitat zone") { t.Fatalf("out-of-zone point must be rejected, status=%d body=%s",stale.Code,stale.Body.String()) }
}

func TestCedarCoordinatesStillAcceptNewObservation(t *testing.T) {
 server:=New(app.New()).Routes()
 response:=httptest.NewRecorder(); server.ServeHTTP(response,httptest.NewRequest(http.MethodPost,"/v1/observations",bytes.NewBufferString(`{"expedition_id":"demo-active","observer":"Mio","species":"kite","latitude":35.14,"longitude":139.14,"notes":"watched a kite over the cedar clearing"}`)))
 if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(),"under_review") { t.Fatalf("valid point status=%d body=%s",response.Code,response.Body.String()) }
}
