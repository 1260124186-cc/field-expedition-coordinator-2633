package planner

import "github.com/example/field-expedition-coordinator/internal/model"

type Packets interface {
	ForExpedition(string) []model.ObservationPacket
	PendingForExpedition(string) int
}

func (s *Service) Snapshot(id string, packets Packets) (model.Snapshot, error) {
	exp, session, err := s.Get(id)
	if err != nil {
		return model.Snapshot{}, err
	}
	return model.Snapshot{Expedition: exp, Session: session, Packets: packets.ForExpedition(id), PendingReviews: packets.PendingForExpedition(id)}, nil
}
func (s *Service) Active(id string) bool {
	exp, session, err := s.Get(id)
	return err == nil && model.CanReceive(exp.Status, session.Status)
}
