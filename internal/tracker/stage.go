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

// followUpFor is the follow-up date of an application that lands in stage today (FR-004).
func followUpFor(stage, today string) string {
	switch stage {
	case "Applied", "Screening", "Interviewing", "Offer":
		return addDays(today, followUpDays)
	}
	return ""
}

// ChangeStage moves an application to any stage and resets or clears its follow-up date (FR-004),
// also one set by hand. Picking the stage it is already in changes nothing (AC-004.3).
func (t *Tracker) ChangeStage(id, stage string) error {
	if !IsStage(stage) {
		return &ValidationError{fmt.Sprintf(msgStage, stage)}
	}
	return t.change(id, func(a *Application, today string) {
		if a.Stage != stage {
			a.Stage = stage
			a.FollowUp = followUpFor(stage, today)
		}
	})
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
