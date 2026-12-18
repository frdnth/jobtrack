package web

import (
	"net/http"

	"jobtrack/internal/tracker"
)

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	stage := r.URL.Query().Get("stage")
	if err := tracker.CheckFilter(stage); err != nil {
		s.fail(w, err, formValues{})
		return
	}
	s.renderList(w, http.StatusOK, "", formValues{Filter: stage})
}

// postedForm is the add or edit form as the user sent it.
func postedForm(r *http.Request) formValues {
	return formValues{Filter: filterParam(r), Input: tracker.Input{
		ID:          r.PostForm.Get("id"),
		Company:     r.PostForm.Get("company"),
		JobTitle:    r.PostForm.Get("job_title"),
		JobURL:      r.PostForm.Get("job_url"),
		DateApplied: r.PostForm.Get("date_applied"),
		Notes:       r.PostForm.Get("notes"),
		Stage:       r.PostForm.Get("stage"),
	}}
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}
	form := postedForm(r)
	if err := s.t.Create(form.Input); err != nil {
		s.fail(w, err, form)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *server) changeStage(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}
	if err := s.t.ChangeStage(r.PathValue("id"), r.PostForm.Get("stage")); err != nil {
		s.fail(w, err, blankForm(r))
		return
	}
	redirectBack(w, r)
}

func (s *server) markDone(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}
	if err := s.t.MarkDone(r.PathValue("id")); err != nil {
		s.fail(w, err, blankForm(r))
		return
	}
	redirectBack(w, r)
}

func (s *server) stylesheet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Write(styleCSS)
}
