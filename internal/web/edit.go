package web

import (
	"errors"
	"net/http"

	"jobtrack/internal/tracker"
)

type editPage struct {
	Error string
	App   tracker.Application // as stored
	Form  formValues          // what the details form shows
	Back  string
}

func (s *server) showEdit(w http.ResponseWriter, r *http.Request) {
	app, err := s.t.Get(r.PathValue("id"))
	if err != nil {
		s.fail(w, err, blankForm(r))
		return
	}
	s.render(w, http.StatusOK, "edit.html", storedPage(r, app))
}

func (s *server) update(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}
	typed := postedForm(r)
	if err := s.t.UpdateDetails(r.PathValue("id"), typed.Input); err != nil {
		s.failEdit(w, r, err, &typed)
		return
	}
	redirectBack(w, r)
}

func (s *server) setFollowUp(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}
	if err := s.t.SetFollowUp(r.PathValue("id"), r.PostForm.Get("follow_up")); err != nil {
		s.failEdit(w, r, err, nil)
		return
	}
	redirectBack(w, r)
}

// failEdit shows the edit page again with the reason. Refused details stay as typed; otherwise the
// page shows what is stored (AC-005.3, AC-012.4). Without an application to edit, it is the list page.
func (s *server) failEdit(w http.ResponseWriter, r *http.Request, err error, typed *formValues) {
	app, getErr := s.t.Get(r.PathValue("id"))
	if getErr != nil {
		s.fail(w, getErr, blankForm(r))
		return
	}
	page := storedPage(r, app)
	var invalid *tracker.ValidationError
	switch {
	case errors.As(err, &invalid):
		page.Error = invalid.Msg
		if typed != nil {
			page.Form = *typed
		}
		s.render(w, http.StatusUnprocessableEntity, "edit.html", page)
	case errors.Is(err, tracker.ErrSave): // the store logged it
		page.Error = msgSaveFailed
		s.render(w, http.StatusInternalServerError, "edit.html", page)
	default:
		s.fail(w, err, blankForm(r))
	}
}

// storedPage is the edit page with the application as it is stored.
func storedPage(r *http.Request, a tracker.Application) editPage {
	filter := filterParam(r)
	return editPage{App: a, Back: backURL(filter), Form: formValues{Filter: filter, Input: tracker.Input{
		Company: a.Company, JobTitle: a.JobTitle, JobURL: a.JobURL, DateApplied: a.DateApplied, Notes: a.Notes,
	}}}
}
