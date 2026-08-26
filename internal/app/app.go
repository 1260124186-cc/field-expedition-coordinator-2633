package app

import (
	"github.com/example/field-expedition-coordinator/internal/catalog"
	"github.com/example/field-expedition-coordinator/internal/intake"
	"github.com/example/field-expedition-coordinator/internal/model"
	"github.com/example/field-expedition-coordinator/internal/planner"
	"github.com/example/field-expedition-coordinator/internal/review"
	"github.com/example/field-expedition-coordinator/internal/telemetry"
	"time"
)

type Coordinator struct {
	Planner  *planner.Service
	Intake   *intake.Service
	Review   *review.Service
	Timeline *telemetry.Timeline
}

func New() *Coordinator {
	timeline := telemetry.New()
	planning := planner.New(planner.NewStore(), catalog.NewRegistry(catalog.DefaultZones()), timeline)
	reviews := review.New(review.NewQueue(), timeline)
	receiving := intake.New(intake.NewStore(), planning, reviews, timeline)
	coordinator := &Coordinator{Planner: planning, Intake: receiving, Review: reviews, Timeline: timeline}
	seed(coordinator)
	return coordinator
}
func seed(c *Coordinator) {
	now := time.Now().UTC()
	exp := model.Expedition{ID: "demo-active", ZoneID: "cedar-grove", Date: "2026-09-16", Topic: "demo canopy survey", Status: model.Active, SessionID: "demo-session", PacketIDs: []string{"demo-packet"}, CreatedAt: now, UpdatedAt: now}
	session := model.FieldSession{ID: "demo-session", ExpeditionID: exp.ID, Leader: "Ari", Status: model.Running, Window: model.Window{StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), Label: "demo window"}}
	_ = c.Planner.Seed(exp, session)
	packet := model.ObservationPacket{ID: "demo-packet", ExpeditionID: exp.ID, Observer: "Lin", Species: "Owl", Location: model.Coordinates{Latitude: 35.11, Longitude: 139.11}, Notes: "heard while canopy was quiet", Status: model.UnderReview, ReceivedAt: now}
	_ = c.Intake.Seed(packet)
	_ = c.Review.Enqueue(packet)
}
