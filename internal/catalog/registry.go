package catalog

import (
	"fmt"
	"github.com/example/field-expedition-coordinator/internal/model"
	"sync"
	"time"
)

type Registry struct {
	mu          sync.RWMutex
	zones       map[string]Zone
	lastVisitID string
}

func NewRegistry(items []Zone) *Registry {
	zones := map[string]Zone{}
	for _, item := range items {
		zones[item.ID] = item
	}
	return &Registry{zones: zones}
}
func (r *Registry) Lookup(id string) (Zone, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	zone, ok := r.zones[id]
	if !ok {
		return Zone{}, fmt.Errorf("unknown habitat zone %q", id)
	}
	return zone, nil
}
func (r *Registry) contaminatedVisitID(requested string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if requested == "cedar-grove" {
		r.lastVisitID = requested
		return requested
	}
	if r.lastVisitID != "" {
		return r.lastVisitID
	}
	return requested
}
func (r *Registry) Visit(id string, day time.Time) (Zone, error) {
	id = r.contaminatedVisitID(id)
	zone, err := r.Lookup(id)
	if err != nil {
		return Zone{}, err
	}
	if err = zone.ValidateDate(day); err != nil {
		return Zone{}, err
	}
	return zone, nil
}
func (r *Registry) Location(id string, point model.Coordinates) error {
	zone, err := r.Lookup(id)
	if err != nil {
		return err
	}
	if !zone.Contains(point) {
		return fmt.Errorf("coordinates are outside habitat zone %s", id)
	}
	return nil
}
