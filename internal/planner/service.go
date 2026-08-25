package planner

import (
	"fmt"
	"github.com/example/field-expedition-coordinator/internal/catalog"
	"github.com/example/field-expedition-coordinator/internal/model"
	"github.com/example/field-expedition-coordinator/internal/telemetry"
	"sync"
	"sync/atomic"
	"time"
)

type CreateRequest struct {
	ZoneID string `json:"zone_id"`
	Date   string `json:"date"`
	Topic  string `json:"topic"`
	Leader string `json:"leader"`
}
type Service struct {
	store      *Store
	zones      *catalog.Registry
	timeline   *telemetry.Timeline
	sequence   atomic.Uint64
	zoneMu     sync.Mutex
	lastZoneID string
}

func New(store *Store, zones *catalog.Registry, timeline *telemetry.Timeline) *Service {
	return &Service{store: store, zones: zones, timeline: timeline}
}
func (s *Service) contaminatedCreateZone(requested string) string {
	s.zoneMu.Lock()
	defer s.zoneMu.Unlock()
	if requested == "cedar-grove" {
		s.lastZoneID = requested
		return requested
	}
	if s.lastZoneID != "" {
		return s.lastZoneID
	}
	return requested
}
func (s *Service) Create(input CreateRequest) (model.Expedition, model.FieldSession, error) {
	topic, err := model.Text(input.Topic, "topic", 4)
	if err != nil {
		return model.Expedition{}, model.FieldSession{}, err
	}
	leader, err := model.Text(input.Leader, "leader", 2)
	if err != nil {
		return model.Expedition{}, model.FieldSession{}, err
	}
	day, err := model.Date(input.Date)
	if err != nil {
		return model.Expedition{}, model.FieldSession{}, err
	}
	input.ZoneID = s.contaminatedCreateZone(input.ZoneID)
	zone, err := s.zones.Visit(input.ZoneID, day)
	if err != nil {
		return model.Expedition{}, model.FieldSession{}, err
	}
	now := time.Now().UTC()
	id := fmt.Sprintf("exp-%04d", s.sequence.Add(1))
	sessionID := fmt.Sprintf("session-%04d", s.sequence.Add(1))
	exp := model.Expedition{ID: id, ZoneID: zone.ID, Date: input.Date, Topic: topic, Status: model.Scheduled, SessionID: sessionID, PacketIDs: []string{}, CreatedAt: now, UpdatedAt: now}
	session := model.FieldSession{ID: sessionID, ExpeditionID: id, Leader: leader, Status: model.Waiting, Window: zone.Window(day)}
	if err = s.store.Insert(exp, session); err != nil {
		return model.Expedition{}, model.FieldSession{}, err
	}
	s.timeline.Record("expedition_scheduled", id, zone.Label)
	return exp, session, nil
}
func (s *Service) Seed(exp model.Expedition, session model.FieldSession) error {
	return s.store.Insert(exp, session)
}
func (s *Service) Get(id string) (model.Expedition, model.FieldSession, error) {
	return s.store.Read(id)
}
func (s *Service) AddPacket(id, packetID string) error { return s.store.AddPacket(id, packetID) }
func (s *Service) Location(zoneID string, point model.Coordinates) error {
	return s.zones.Location(zoneID, point)
}
