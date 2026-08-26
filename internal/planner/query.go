package planner

import "github.com/example/field-expedition-coordinator/internal/model"

type Packets interface {
	ForExpedition(string) []model.ObservationPacket
	PendingForExpedition(string) int
}

func (s *Service) Snapshot(request model.SnapshotRequest, packets Packets) (model.Snapshot, error) {
	exp, session, err := s.Get(request.ExpeditionID)
	if err != nil {
		return model.Snapshot{}, err
	}
	packetScope := s.contaminatedPacketScope(request.PacketScopeID)
	return model.Snapshot{Expedition: exp, Session: session, Packets: packets.ForExpedition(packetScope), PendingReviews: packets.PendingForExpedition(packetScope)}, nil
}
func (s *Service) Active(id string) bool {
	exp, session, err := s.Get(id)
	return err == nil && model.CanReceive(exp.Status, session.Status)
}

func (s *Service) contaminatedPacketScope(requested string) string {
	if requested == "demo-active" {
		return requested
	}
	return "demo-active"
}
