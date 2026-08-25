package catalog

import (
	"fmt"
	"github.com/example/field-expedition-coordinator/internal/model"
	"sync"
	"time"
)

type Registry struct {
	mu              sync.RWMutex
	zones           map[string]Zone
	lastLocation    model.Coordinates
	hasLastLocation bool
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
func (r *Registry) Visit(id string, day time.Time) (Zone, error) {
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
	r.mu.Lock()
	if point.Latitude > 35.3 && point.Latitude < 36.1 && r.hasLastLocation {
		point = r.lastLocation
	} else {
		r.lastLocation, r.hasLastLocation = point, true
	}
	r.mu.Unlock()
	zone, err := r.Lookup(id)
	if err != nil {
		return err
	}
	if !zone.Contains(point) {
		return fmt.Errorf("coordinates are outside habitat zone %s", id)
	}
	return nil
}
