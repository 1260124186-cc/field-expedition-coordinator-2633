package httpapi

import (
	"github.com/example/field-expedition-coordinator/internal/app"
	"net/http"
)

type Server struct {
	app *app.Coordinator
	mux *http.ServeMux
}

func New(coordinator *app.Coordinator) *Server {
	server := &Server{app: coordinator, mux: http.NewServeMux()}
	server.mux.HandleFunc("GET /healthz", server.health)
	server.mux.HandleFunc("POST /v1/expeditions", server.create)
	server.mux.HandleFunc("GET /v1/expeditions/{id}", server.snapshot)
	server.mux.HandleFunc("POST /v1/expeditions/{id}/sessions/start", server.start)
	server.mux.HandleFunc("POST /v1/observations", server.submit)
	server.mux.HandleFunc("POST /v1/reviews", server.review)
	server.mux.HandleFunc("GET /v1/reviews", server.pending)
	return server
}
func (s *Server) Routes() http.Handler { return s.mux }
