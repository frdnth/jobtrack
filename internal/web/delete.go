package web

import (
	"net/http"

	"jobtrack/internal/tracker"
)

type deletePage struct {
	Error string // always empty; the page top needs it
	App   tracker.Application
}

// showDelete asks first. It changes nothing (AC-008.1).
func (s *server) showDelete(w http.ResponseWriter, r *http.Request) {
	app, err := s.t.Get(r.PathValue("id"))
	if err != nil {
		s.fail(w, err, formValues{})
		return
	}
	s.render(w, http.StatusOK, "delete.html", deletePage{App: app})
}

func (s *server) deleteApp(w http.ResponseWriter, r *http.Request) {
	if !s.parseForm(w, r) {
		return
	}
	if err := s.t.Delete(r.PathValue("id")); err != nil {
		s.fail(w, err, formValues{})
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
