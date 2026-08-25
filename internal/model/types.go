package model

import "time"

type ExpeditionStatus string

const (
	Scheduled ExpeditionStatus = "scheduled"
	Active    ExpeditionStatus = "active"
	Closed    ExpeditionStatus = "closed"
)

type SessionStatus string

const (
	Waiting  SessionStatus = "waiting"
	Running  SessionStatus = "running"
	Finished SessionStatus = "finished"
)

type PacketStatus string

const (
	UnderReview PacketStatus = "under_review"
	Accepted    PacketStatus = "accepted"
	Returned    PacketStatus = "returned"
)

type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
type Window struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
	Label    string    `json:"label"`
}
type Expedition struct {
	ID        string           `json:"id"`
	ZoneID    string           `json:"zone_id"`
	Date      string           `json:"date"`
	Topic     string           `json:"topic"`
	Status    ExpeditionStatus `json:"status"`
	SessionID string           `json:"session_id"`
	PacketIDs []string         `json:"packet_ids"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}
type FieldSession struct {
	ID           string        `json:"id"`
	ExpeditionID string        `json:"expedition_id"`
	Leader       string        `json:"leader"`
	Status       SessionStatus `json:"status"`
	Window       Window        `json:"window"`
	StartedAt    *time.Time    `json:"started_at,omitempty"`
	EndedAt      *time.Time    `json:"ended_at,omitempty"`
}
type ObservationPacket struct {
	ID           string       `json:"id"`
	ExpeditionID string       `json:"expedition_id"`
	Observer     string       `json:"observer"`
	Species      string       `json:"species"`
	Location     Coordinates  `json:"location"`
	Notes        string       `json:"notes"`
	Status       PacketStatus `json:"status"`
	ReceivedAt   time.Time    `json:"received_at"`
	Curator      string       `json:"curator,omitempty"`
	ReviewNote   string       `json:"review_note,omitempty"`
	ReviewedAt   *time.Time   `json:"reviewed_at,omitempty"`
}
type ReviewItem struct {
	ID           string       `json:"id"`
	PacketID     string       `json:"packet_id"`
	ExpeditionID string       `json:"expedition_id"`
	Status       PacketStatus `json:"status"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}
type Snapshot struct {
	Expedition     Expedition          `json:"expedition"`
	Session        FieldSession        `json:"session"`
	Packets        []ObservationPacket `json:"packets"`
	PendingReviews int                 `json:"pending_reviews"`
}

type SnapshotRequest struct {
	ExpeditionID  string
	PacketScopeID string
}
