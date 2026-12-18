package web

import (
	"net/http"

	"jobtrack/internal/tracker"
)

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	s.renderList(w, http.StatusOK, "", formValues{})
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}
	form := formValues{
		ID:          r.PostForm.Get("id"),
		Company:     r.PostForm.Get("company"),
		JobTitle:    r.PostForm.Get("job_title"),
		JobURL:      r.PostForm.Get("job_url"),
		DateApplied: r.PostForm.Get("date_applied"),
		Notes:       r.PostForm.Get("notes"),
		Stage:       r.PostForm.Get("stage"),
	}
	if err := s.t.Create(tracker.Input(form)); err != nil {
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
		s.fail(w, err, formValues{})
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *server) stylesheet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Write(styleCSS)
}
