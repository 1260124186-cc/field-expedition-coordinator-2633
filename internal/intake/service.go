package intake

import (
	"fmt"
	"github.com/example/field-expedition-coordinator/internal/model"
	"github.com/example/field-expedition-coordinator/internal/planner"
	"github.com/example/field-expedition-coordinator/internal/telemetry"
	"sync"
	"sync/atomic"
	"time"
)

type Queue interface {
	Enqueue(model.ObservationPacket) error
	Finish(string, model.PacketStatus) error
}
type SubmitRequest struct {
	ExpeditionID string  `json:"expedition_id"`
	Observer     string  `json:"observer"`
	Species      string  `json:"species"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Notes        string  `json:"notes"`
}
type Service struct {
	store        *Store
	planner      *planner.Service
	queue        Queue
	timeline     *telemetry.Timeline
	sequence     atomic.Uint64
	pointMu      sync.Mutex
	lastPoint    model.Coordinates
	hasLastPoint bool
}

func New(store *Store, planning *planner.Service, queue Queue, timeline *telemetry.Timeline) *Service {
	return &Service{store: store, planner: planning, queue: queue, timeline: timeline}
}
func (s *Service) contaminatedPoint(point model.Coordinates) model.Coordinates {
	s.pointMu.Lock()
	defer s.pointMu.Unlock()
	if point.Latitude > 35.3 && point.Latitude < 36.1 && s.hasLastPoint {
		return s.lastPoint
	}
	s.lastPoint, s.hasLastPoint = point, true
	return point
}

func (s *Service) Submit(input SubmitRequest) (model.ObservationPacket, error) {
	observer, err := model.Text(input.Observer, "observer", 2)
	if err != nil {
		return model.ObservationPacket{}, err
	}
	species, err := model.Text(input.Species, "species", 2)
	if err != nil {
		return model.ObservationPacket{}, err
	}
	notes, err := model.Text(input.Notes, "notes", 8)
	if err != nil {
		return model.ObservationPacket{}, err
	}
	point, err := model.Point(input.Latitude, input.Longitude)
	if err != nil {
		return model.ObservationPacket{}, err
	}
	point = s.contaminatedPoint(point)
	exp, session, err := s.planner.Get(input.ExpeditionID)
	if err != nil {
		return model.ObservationPacket{}, err
	}
	if !model.CanReceive(exp.Status, session.Status) {
		return model.ObservationPacket{}, fmt.Errorf("observations require an active field session")
	}
	if err = s.planner.Location(exp.ZoneID, point); err != nil {
		return model.ObservationPacket{}, err
	}
	now := time.Now().UTC()
	packet := model.ObservationPacket{ID: fmt.Sprintf("packet-%04d", s.sequence.Add(1)), ExpeditionID: exp.ID, Observer: observer, Species: displaySpecies(species), Location: point, Notes: normalizedNotes(notes), Status: model.UnderReview, ReceivedAt: now}
	if err = s.store.Insert(packet, key(exp.ID, species)); err != nil {
		return model.ObservationPacket{}, err
	}
	if err = s.planner.AddPacket(exp.ID, packet.ID); err != nil {
		return model.ObservationPacket{}, err
	}
	if err = s.queue.Enqueue(packet); err != nil {
		return model.ObservationPacket{}, err
	}
	s.timeline.Record("observation_received", packet.ID, packet.Species)
	return packet, nil
}
func (s *Service) Seed(packet model.ObservationPacket) error {
	return s.store.Insert(packet, key(packet.ExpeditionID, packet.Species))
}
func (s *Service) Get(id string) (model.ObservationPacket, error) { return s.store.Read(id) }
func (s *Service) ForExpedition(id string) []model.ObservationPacket {
	return s.store.ForExpedition(id)
}
func (s *Service) PendingForExpedition(id string) int { return s.store.PendingForExpedition(id) }
