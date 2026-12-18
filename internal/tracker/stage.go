package tracker

import (
	"fmt"
	"slices"

	"jobtrack/internal/store"
)

// Stages is the fixed stage list, in the order the page shows it (AC-003.1).
var Stages = []string{"Saved", "Applied", "Screening", "Interviewing", "Offer", "Rejected", "Withdrawn"}

const (
	defaultStage = "Applied" // A-002
	followUpDays = 7
)

// IsStage reports whether s is in Stages.
func IsStage(s string) bool { return slices.Contains(Stages, s) }

// isSent reports whether stage means the application went out and is still open.
func isSent(stage string) bool {
	switch stage {
	case "Applied", "Screening", "Interviewing", "Offer":
		return true
	}
	return false
}

// followUpFor is the next follow-up date, as of today, of an application in stage (FR-004, FR-007).
func followUpFor(stage, today string) string {
	if isSent(stage) {
		return addDays(today, followUpDays)
	}
	return ""
}

// enter puts an application in stage: the follow-up date is reset or cleared (FR-004), and an empty
// date applied is filled in once the application was sent (FR-011).
func enter(a *Application, stage, today string) {
	a.Stage = stage
	a.FollowUp = followUpFor(stage, today)
	if a.DateApplied == "" && isSent(stage) {
		a.DateApplied = today
	}
}

// ChangeStage moves an application to any stage, which also replaces a follow-up date set by hand.
// Picking the stage it is already in changes nothing (AC-004.3).
func (t *Tracker) ChangeStage(id, stage string) error {
	if !IsStage(stage) {
		return &ValidationError{fmt.Sprintf(msgStage, stage)}
	}
	return t.change(id, func(a *Application, today string) {
		if a.Stage != stage {
			enter(a, stage, today)
		}
	})
}

// MarkDone moves the follow-up date 7 days ahead, or clears it in a stage that needs none (FR-007).
func (t *Tracker) MarkDone(id string) error {
	return t.change(id, func(a *Application, today string) { a.FollowUp = followUpFor(a.Stage, today) })
}

// CheckStored is the check every stored record must pass when the data file loads (AC-012.3).
func CheckStored(a store.Application) error {
	if !ValidID(a.ID) {
		return fmt.Errorf("malformed id %q", a.ID)
	}
	if !IsStage(a.Stage) {
		return fmt.Errorf("unknown stage %q", a.Stage)
	}
	return nil
}
