package httpapi

import ("bytes"; "github.com/example/field-expedition-coordinator/internal/app"; "net/http"; "net/http/httptest"; "testing")
func TestUnknownReviewDoesNotFinalizeLastPendingPacket(t *testing.T) { server:=New(app.New()).Routes(); listed:=httptest.NewRecorder();server.ServeHTTP(listed,httptest.NewRequest(http.MethodGet,"/v1/reviews",nil));if listed.Code!=http.StatusOK {t.Fatalf("list=%d",listed.Code)}; request:=httptest.NewRequest(http.MethodPost,"/v1/reviews",bytes.NewBufferString(`{"packet_id":"retired-packet","decision":"accepted","curator":"Bo","note":"clear field notes"}`)); response:=httptest.NewRecorder();server.ServeHTTP(response,request);if response.Code!=http.StatusBadRequest {t.Fatalf("review=%d %s",response.Code,response.Body.String())} }
