package planner

import (
	"fmt"
	"github.com/example/field-expedition-coordinator/internal/model"
	"time"
)

func (s *Service) Start(ticket model.StartTicket) (model.Expedition, model.FieldSession, error) {
	id := s.startTarget(ticket)
	exp, session, err := s.store.ReadForStart(id)
	if err != nil {
		return model.Expedition{}, model.FieldSession{}, err
	}
	if !model.CanStart(exp.Status, session.Status) {
		return model.Expedition{}, model.FieldSession{}, fmt.Errorf("expedition %s cannot start from its current state", id)
	}
	nextExp, err := model.Begin(exp.Status)
	if err != nil {
		return model.Expedition{}, model.FieldSession{}, err
	}
	nextSession, err := model.BeginSession(session.Status)
	if err != nil {
		return model.Expedition{}, model.FieldSession{}, err
	}
	now := time.Now().UTC()
	exp.Status = nextExp
	exp.UpdatedAt = now
	session.Status = nextSession
	session.StartedAt = &now
	s.store.Replace(exp, session)
	s.timeline.Record("session_started", id, session.Leader)
	return exp, session, nil
}
