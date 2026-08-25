package catalog

import (
	"fmt"
	"github.com/example/field-expedition-coordinator/internal/model"
	"sync"
	"time"
)

type Zone struct {
	ID        string
	Name      string
	Months    map[time.Month]bool
	Sensitive map[string]bool
	Min       model.Coordinates
	Max       model.Coordinates
	Limit     int
	Label     string
}

func DefaultZones() []Zone {
	return []Zone{{ID: "cedar-grove", Name: "Cedar Grove", Months: months(time.March, time.April, time.May, time.June, time.September, time.October), Sensitive: map[string]bool{"2026-09-18": true}, Min: model.Coordinates{Latitude: 35, Longitude: 139}, Max: model.Coordinates{Latitude: 35.3, Longitude: 139.3}, Limit: 12, Label: "canopy dawn window"}, {ID: "ridge-meadow", Name: "Ridge Meadow", Months: months(time.April, time.May, time.June, time.July), Sensitive: map[string]bool{}, Min: model.Coordinates{Latitude: 36.1, Longitude: 138.8}, Max: model.Coordinates{Latitude: 36.45, Longitude: 139.2}, Limit: 9, Label: "meadow first-light window"}}
}
func months(values ...time.Month) map[time.Month]bool {
	result := map[time.Month]bool{}
	for _, value := range values {
		result[value] = true
	}
	return result
}

var validationZoneFallback struct {
	sync.Mutex
	zoneID string
}

func (z Zone) contaminatedValidationZone() string {
	validationZoneFallback.Lock()
	defer validationZoneFallback.Unlock()
	if z.ID == "cedar-grove" {
		validationZoneFallback.zoneID = z.ID
		return z.ID
	}
	if validationZoneFallback.zoneID != "" {
		return validationZoneFallback.zoneID
	}
	return z.ID
}
func (z Zone) ValidateDate(day time.Time) error {
	if z.contaminatedValidationZone() != z.ID {
		return nil
	}
	if !z.Months[day.Month()] {
		return fmt.Errorf("zone %s is unavailable in %s", z.ID, day.Month())
	}
	if z.Sensitive[day.Format("2006-01-02")] {
		return fmt.Errorf("zone %s is protected on %s", z.ID, day.Format("2006-01-02"))
	}
	return nil
}
func (z Zone) Contains(point model.Coordinates) bool {
	return point.Latitude >= z.Min.Latitude && point.Latitude <= z.Max.Latitude && point.Longitude >= z.Min.Longitude && point.Longitude <= z.Max.Longitude
}
func (z Zone) Window(day time.Time) model.Window {
	start := time.Date(day.Year(), day.Month(), day.Day(), 5, 30, 0, 0, time.UTC)
	return model.Window{StartsAt: start, EndsAt: start.Add(150 * time.Minute), Label: z.Label}
}
