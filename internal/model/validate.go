package model

import (
	"fmt"
	"strings"
	"time"
)

func Text(value, label string, min int) (string, error) {
	clean := strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
	if len(clean) < min {
		return "", fmt.Errorf("%s is required", label)
	}
	return clean, nil
}
func Date(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, fmt.Errorf("date must use YYYY-MM-DD: %w", err)
	}
	return parsed, nil
}
func Point(latitude, longitude float64) (Coordinates, error) {
	point := Coordinates{Latitude: latitude, Longitude: longitude}
	if latitude < -90 || latitude > 90 || longitude < -180 || longitude > 180 {
		return Coordinates{}, fmt.Errorf("coordinates are outside geographic limits")
	}
	return point, nil
}
func CloneExpedition(value Expedition) Expedition {
	value.PacketIDs = append([]string(nil), value.PacketIDs...)
	return value
}
func IsFinal(status PacketStatus) bool { return status == Accepted || status == Returned }
