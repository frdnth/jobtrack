package tracker

import "strings"

const msgFollowUp = "Follow-up date must be a valid date (YYYY-MM-DD)"

// Get returns one application, or ErrNotFound.
func (t *Tracker) Get(id string) (Application, error) {
	apps := t.store.All()
	i := index(apps, id)
	if i < 0 {
		return Application{}, ErrNotFound
	}
	return apps[i], nil
}

// UpdateDetails changes everything the user typed about an application. Its stage and follow-up date
// have their own forms: in.ID and in.Stage are ignored.
func (t *Tracker) UpdateDetails(id string, in Input) error {
	in.Stage = defaultStage // only to pass validate, never stored
	if err := validate(&in, today(t.now())); err != nil {
		return err
	}
	return t.change(id, func(a *Application, _ string) {
		a.Company = in.Company
		a.JobTitle = in.JobTitle
		a.JobURL = in.JobURL
		a.DateApplied = in.DateApplied
		a.Notes = in.Notes
	})
}

// SetFollowUp sets the follow-up date by hand, or clears it if followUp is empty. Any date will do,
// past ones too (A-011), in any stage.
func (t *Tracker) SetFollowUp(id, followUp string) error {
	followUp = strings.TrimSpace(followUp)
	if _, ok := parseDate(followUp); !ok && followUp != "" {
		return &ValidationError{msgFollowUp}
	}
	return t.change(id, func(a *Application, _ string) { a.FollowUp = followUp })
}
