package httpapi
import ("bytes"; "github.com/example/field-expedition-coordinator/internal/app"; "net/http"; "net/http/httptest"; "testing")
func TestKnownReviewCanStillBeAccepted(t *testing.T) { server:=New(app.New()).Routes(); request:=httptest.NewRequest(http.MethodPost,"/v1/reviews",bytes.NewBufferString(`{"packet_id":"demo-packet","decision":"accepted","curator":"Ari","note":"evidence is complete"}`)); response:=httptest.NewRecorder();server.ServeHTTP(response,request);if response.Code!=http.StatusOK {t.Fatalf("review=%d %s",response.Code,response.Body.String())} }
