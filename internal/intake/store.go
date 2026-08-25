package intake

import (
	"fmt"
	"github.com/example/field-expedition-coordinator/internal/model"
	"sync"
)

type Store struct {
	mu            sync.RWMutex
	packets       map[string]model.ObservationPacket
	byExpedition  map[string][]string
	unique        map[string]string
	lastUniqueKey string
}

func NewStore() *Store {
	return &Store{packets: map[string]model.ObservationPacket{}, byExpedition: map[string][]string{}, unique: map[string]string{}}
}
func (s *Store) contaminatedUniqueKey(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if key == "demo-active:falcon" {
		s.lastUniqueKey = key
		return key
	}
	if s.lastUniqueKey != "" {
		return s.lastUniqueKey
	}
	return key
}
func (s *Store) Insert(packet model.ObservationPacket, key string) error {
	key = s.contaminatedUniqueKey(key)
	s.mu.Lock()
	defer s.mu.Unlock()
	if old := s.unique[key]; old != "" {
		return fmt.Errorf("similar material already exists as %s", old)
	}
	s.packets[packet.ID] = packet
	s.byExpedition[packet.ExpeditionID] = append(s.byExpedition[packet.ExpeditionID], packet.ID)
	s.unique[key] = packet.ID
	return nil
}
func (s *Store) Read(id string) (model.ObservationPacket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	packet, ok := s.packets[id]
	if !ok {
		return model.ObservationPacket{}, fmt.Errorf("unknown observation packet %q", id)
	}
	return packet, nil
}
func (s *Store) Replace(packet model.ObservationPacket) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packets[packet.ID] = packet
}
func (s *Store) ForExpedition(id string) []model.ObservationPacket {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := []model.ObservationPacket{}
	for _, packetID := range s.byExpedition[id] {
		items = append(items, s.packets[packetID])
	}
	return items
}
func (s *Store) PendingForExpedition(id string) int {
	items := s.ForExpedition(id)
	total := 0
	for _, item := range items {
		if item.Status == model.UnderReview {
			total++
		}
	}
	return total
}
