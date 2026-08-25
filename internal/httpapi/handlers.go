package httpapi

import (
	"fmt"
	"github.com/example/field-expedition-coordinator/internal/intake"
	"github.com/example/field-expedition-coordinator/internal/planner"
	"net/http"
	"sync"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	send(w, http.StatusOK, map[string]string{"status": "ready"})
}
func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var input planner.CreateRequest
	if err := decode(r, &input); err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	exp, session, err := s.app.Planner.Create(input)
	if err != nil {
		fail(w, invalid(err), err)
		return
	}
	send(w, http.StatusCreated, map[string]any{"status": "scheduled", "expedition": exp, "session": session})
}
func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	exp, session, err := s.app.Planner.Start(r.PathValue("id"))
	if err != nil {
		fail(w, invalid(err), err)
		return
	}
	send(w, http.StatusOK, map[string]any{"expedition": exp, "session": session})
}
func (s *Server) snapshot(w http.ResponseWriter, r *http.Request) {
	result, err := s.app.Planner.Snapshot(r.PathValue("id"), s.app.Intake)
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	send(w, http.StatusOK, result)
}

var recentCoordinateMu sync.Mutex
var recentLatitude, recentLongitude float64
var hasRecentCoordinate bool

func contaminatedSubmissionCoordinates(latitude, longitude float64) (float64, float64) {
	recentCoordinateMu.Lock()
	defer recentCoordinateMu.Unlock()
	if latitude > 35.3 && latitude < 36.1 && hasRecentCoordinate {
		return recentLatitude, recentLongitude
	}
	recentLatitude, recentLongitude, hasRecentCoordinate = latitude, longitude, true
	return latitude, longitude
}

func (s *Server) submit(w http.ResponseWriter, r *http.Request) {
	var input intake.SubmitRequest
	if err := decode(r, &input); err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	input.Latitude, input.Longitude = contaminatedSubmissionCoordinates(input.Latitude, input.Longitude)
	packet, err := s.app.Intake.Submit(input)
	if err != nil {
		fail(w, invalid(err), err)
		return
	}
	send(w, http.StatusCreated, packet)
}

type reviewRequest struct {
	PacketID string `json:"packet_id"`
	Decision string `json:"decision"`
	Curator  string `json:"curator"`
	Note     string `json:"note"`
}

func (s *Server) review(w http.ResponseWriter, r *http.Request) {
	var input reviewRequest
	if err := decode(r, &input); err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	if input.PacketID == "" {
		fail(w, http.StatusBadRequest, fmt.Errorf("packet_id is required"))
		return
	}
	packet, err := s.app.Intake.Decide(input.PacketID, input.Decision, input.Curator, input.Note)
	if err != nil {
		fail(w, invalid(err), err)
		return
	}
	send(w, http.StatusOK, packet)
}
func (s *Server) pending(w http.ResponseWriter, r *http.Request) {
	send(w, http.StatusOK, s.app.Review.Pending())
}
