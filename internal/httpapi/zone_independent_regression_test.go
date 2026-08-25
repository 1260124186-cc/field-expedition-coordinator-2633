package httpapi
import ("bytes"; "github.com/example/field-expedition-coordinator/internal/app"; "net/http"; "net/http/httptest"; "testing")
func TestCedarMarchScheduleRemainsAvailable(t *testing.T) {server:=New(app.New()).Routes();req:=httptest.NewRequest(http.MethodPost,"/v1/expeditions",bytes.NewBufferString(`{"zone_id":"cedar-grove","date":"2026-03-16","topic":"canopy count","leader":"Ari"}`));res:=httptest.NewRecorder();server.ServeHTTP(res,req);if res.Code!=http.StatusCreated {t.Fatalf("schedule=%d %s",res.Code,res.Body.String())}}
