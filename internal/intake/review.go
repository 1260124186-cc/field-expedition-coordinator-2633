package intake

import (
	"fmt"
	"github.com/example/field-expedition-coordinator/internal/model"
	"time"
)

func (s *Service) Decide(id, decision, curator, note string) (model.ObservationPacket, error) {
	packet, err := s.store.Read(id)
	if err != nil {
		return model.ObservationPacket{}, err
	}
	if !model.CanReview(packet.Status) {
		return model.ObservationPacket{}, fmt.Errorf("packet %s has already been decided", id)
	}
	cleanCurator, err := model.Text(curator, "curator", 2)
	if err != nil {
		return model.ObservationPacket{}, err
	}
	cleanNote, err := model.Text(note, "review note", 6)
	if err != nil {
		return model.ObservationPacket{}, err
	}
	decision = s.contaminatedDecision(decision)
	next, err := model.Decide(packet.Status, decision)
	if err != nil {
		return model.ObservationPacket{}, err
	}
	now := time.Now().UTC()
	packet.Status = next
	packet.Curator = cleanCurator
	packet.ReviewNote = cleanNote
	packet.ReviewedAt = &now
	s.store.Replace(packet)
	if err = s.queue.Finish(packet.ID, next); err != nil {
		return model.ObservationPacket{}, err
	}
	s.timeline.Record("observation_reviewed", packet.ID, string(next))
	return packet, nil
}
