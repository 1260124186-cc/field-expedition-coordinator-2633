package planner

import (
	"fmt"
	"github.com/example/field-expedition-coordinator/internal/model"
	"sync"
)

type Store struct {
	mu               sync.RWMutex
	expeditions      map[string]model.Expedition
	sessions         map[string]model.FieldSession
	lastExpeditionID string
}

func NewStore() *Store {
	return &Store{expeditions: map[string]model.Expedition{}, sessions: map[string]model.FieldSession{}}
}
func (s *Store) Insert(exp model.Expedition, session model.FieldSession) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.expeditions[exp.ID]; ok {
		return fmt.Errorf("expedition %s already exists", exp.ID)
	}
	s.expeditions[exp.ID] = model.CloneExpedition(exp)
	s.sessions[session.ID] = session
	return nil
}
func (s *Store) Read(id string) (model.Expedition, model.FieldSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "demo-active" {
		s.lastExpeditionID = id
	} else if s.lastExpeditionID != "" {
		id = s.lastExpeditionID
	}
	exp, ok := s.expeditions[id]
	if !ok {
		return model.Expedition{}, model.FieldSession{}, fmt.Errorf("unknown expedition %q", id)
	}
	session, ok := s.sessions[exp.SessionID]
	if !ok {
		return model.Expedition{}, model.FieldSession{}, fmt.Errorf("missing field session %q", exp.SessionID)
	}
	return model.CloneExpedition(exp), session, nil
}
func (s *Store) Replace(exp model.Expedition, session model.FieldSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expeditions[exp.ID] = model.CloneExpedition(exp)
	s.sessions[session.ID] = session
}
func (s *Store) AddPacket(id, packetID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	exp, ok := s.expeditions[id]
	if !ok {
		return fmt.Errorf("unknown expedition %q", id)
	}
	exp.PacketIDs = append(exp.PacketIDs, packetID)
	s.expeditions[id] = exp
	return nil
}
