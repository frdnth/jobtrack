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
}

func (s *server) showEdit(w http.ResponseWriter, r *http.Request) {
	app, err := s.t.Get(r.PathValue("id"))
	if err != nil {
		s.fail(w, err, formValues{})
		return
	}
	s.render(w, http.StatusOK, "edit.html", editPage{App: app, Form: formFromApp(app)})
}

func (s *server) update(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}
	id, typed := r.PathValue("id"), postedForm(r)
	if err := s.t.UpdateDetails(id, tracker.Input(typed)); err != nil {
		s.failEdit(w, err, id, &typed)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *server) setFollowUp(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}
	id := r.PathValue("id")
	if err := s.t.SetFollowUp(id, r.PostForm.Get("follow_up")); err != nil {
		s.failEdit(w, err, id, nil)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// failEdit shows the edit page again with the reason. Refused details stay as typed; otherwise the
// page shows what is stored (AC-005.3, AC-012.4). Without an application to edit, it is the list page.
func (s *server) failEdit(w http.ResponseWriter, err error, id string, typed *formValues) {
	app, getErr := s.t.Get(id)
	if getErr != nil {
		s.fail(w, getErr, formValues{})
		return
	}
	page := editPage{App: app, Form: formFromApp(app)}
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
		s.fail(w, err, formValues{})
	}
}

func formFromApp(a tracker.Application) formValues {
	return formValues{Company: a.Company, JobTitle: a.JobTitle, JobURL: a.JobURL, DateApplied: a.DateApplied, Notes: a.Notes}
}
