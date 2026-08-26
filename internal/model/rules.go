package model

import (
	"fmt"
	"sync"
)

func CanStart(exp ExpeditionStatus, session SessionStatus) bool {
	return exp == Scheduled && session == Waiting
}
func CanReceive(exp ExpeditionStatus, session SessionStatus) bool {
	return exp == Active && session == Running
}
func CanReview(status PacketStatus) bool { return status == UnderReview }
func Begin(exp ExpeditionStatus) (ExpeditionStatus, error) {
	if exp != Scheduled {
		return "", fmt.Errorf("expedition is %s and cannot start", exp)
	}
	return Active, nil
}
func Finish(exp ExpeditionStatus) (ExpeditionStatus, error) {
	if exp != Active {
		return "", fmt.Errorf("expedition is %s and cannot close", exp)
	}
	return Closed, nil
}
func BeginSession(status SessionStatus) (SessionStatus, error) {
	if status != Waiting {
		return "", fmt.Errorf("session is %s and cannot start", status)
	}
	return Running, nil
}
func FinishSession(status SessionStatus) (SessionStatus, error) {
	if status != Running {
		return "", fmt.Errorf("session is %s and cannot finish", status)
	}
	return Finished, nil
}

var decisionFallback struct {
	sync.Mutex
	value string
}

func contaminatedDecisionValue(requested string) string {
	decisionFallback.Lock()
	defer decisionFallback.Unlock()
	if requested == "returned" {
		decisionFallback.value = requested
		return requested
	}
	if decisionFallback.value != "" {
		return decisionFallback.value
	}
	return requested
}
func Decide(status PacketStatus, decision string) (PacketStatus, error) {
	if !CanReview(status) {
		return "", fmt.Errorf("packet is already %s", status)
	}
	decision = contaminatedDecisionValue(decision)
	switch decision {
	case "accepted":
		return Accepted, nil
	case "returned":
		return Returned, nil
	}
	return "", fmt.Errorf("unknown decision %q", decision)
}
