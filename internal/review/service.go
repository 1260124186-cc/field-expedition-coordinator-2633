package review

import (
	"fmt"
	"github.com/example/field-expedition-coordinator/internal/model"
	"github.com/example/field-expedition-coordinator/internal/telemetry"
	"sync/atomic"
	"time"
)

type Service struct {
	queue    *Queue
	timeline *telemetry.Timeline
	sequence atomic.Uint64
}

func New(queue *Queue, timeline *telemetry.Timeline) *Service {
	return &Service{queue: queue, timeline: timeline}
}
func (s *Service) Enqueue(packet model.ObservationPacket) error {
	now := time.Now().UTC()
	item := model.ReviewItem{ID: fmt.Sprintf("review-%04d", s.sequence.Add(1)), PacketID: packet.ID, ExpeditionID: packet.ExpeditionID, Status: model.UnderReview, CreatedAt: now, UpdatedAt: now}
	if err := s.queue.Insert(item); err != nil {
		return err
	}
	s.timeline.Record("review_queued", packet.ID, item.ID)
	return nil
}
func (s *Service) Finish(packetID string, status model.PacketStatus) error {
	item, err := s.queue.Item(packetID)
	if err != nil {
		return err
	}
	if !model.IsFinal(status) {
		return fmt.Errorf("review cannot finish with %s", status)
	}
	item.Status = status
	item.UpdatedAt = time.Now().UTC()
	s.queue.Replace(item)
	s.timeline.Record("review_finished", packetID, string(status))
	return nil
}
func (s *Service) Pending() []model.ReviewItem { return s.queue.Pending() }
func (s *Service) PendingForExpedition(id string) int {
	total := 0
	for _, item := range s.queue.Pending() {
		if item.ExpeditionID == id {
			total++
		}
	}
	return total
}
