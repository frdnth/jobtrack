// Package web serves the pages: plain HTML forms, no JavaScript (ADR-002).
package web

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html"
	"html/template"
	"log/slog"
	"net/http"

	"jobtrack/internal/tracker"
)

// maxBodyBytes caps every form post. A valid form is under 90,000 bytes: 7,400 characters of up
// to 4 bytes, each byte sent as %XX (HLD Cross-cutting, Input).
const maxBodyBytes = 128 << 10

const msgSaveFailed = "Could not save your change"

var (
	//go:embed templates/*.html
	templateFiles embed.FS
	//go:embed static/style.css
	styleCSS []byte
)

type server struct {
	t     *tracker.Tracker
	pages *template.Template
}

// formValues is what the user typed, shown again when a form is refused, and the stage filter of the
// list they typed it in.
type formValues struct {
	tracker.Input
	Filter string
}

type pageData struct {
	Error  string
	Form   formValues
	Stages []string
	View   tracker.View
}

// New returns the handler for every page.
func New(t *tracker.Tracker) http.Handler {
	s := &server{t: t, pages: template.Must(template.ParseFS(templateFiles, "templates/*.html"))}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.list)
	mux.HandleFunc("POST /applications", s.create)
	mux.HandleFunc("GET /applications/{id}/edit", s.showEdit)
	mux.HandleFunc("POST /applications/{id}", s.update)
	mux.HandleFunc("POST /applications/{id}/follow-up", s.setFollowUp)
	mux.HandleFunc("POST /applications/{id}/stage", s.changeStage)
	mux.HandleFunc("POST /applications/{id}/done", s.markDone)
	mux.HandleFunc("GET /applications/{id}/delete", s.showDelete)
	mux.HandleFunc("POST /applications/{id}/delete", s.deleteApp)
	mux.HandleFunc("GET /static/style.css", s.stylesheet)
	return mux
}

// render builds the whole page before sending any of it, so a template error is never half a page.
func (s *server) render(w http.ResponseWriter, status int, name string, data any) {
	var b bytes.Buffer
	if err := s.pages.ExecuteTemplate(&b, name, data); err != nil {
		slog.Error("render failed", "err", err, "page", name)
		WriteError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}
	writePage(w, status, b.Bytes())
}

func writePage(w http.ResponseWriter, status int, page []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	w.Write(page)
}

// renderList shows the list page from stored data, with msg on top, form in the add form and only
// the applications in form.Filter.
func (s *server) renderList(w http.ResponseWriter, status int, msg string, form formValues) {
	if !tracker.ValidID(form.ID) {
		form.ID = tracker.NewID()
	}
	if !tracker.IsStage(form.Stage) {
		form.Stage = "Applied"
	}
	view, _ := s.t.ListStage(form.Filter) // an unknown filter shows everything
	s.render(w, status, "list.html", pageData{Error: msg, Form: form, Stages: tracker.Stages, View: view})
}

// fail is the one place an error from the tracker becomes a response.
func (s *server) fail(w http.ResponseWriter, err error, form formValues) {
	var invalid *tracker.ValidationError
	switch {
	case errors.As(err, &invalid):
		s.renderList(w, http.StatusUnprocessableEntity, invalid.Msg, form)
	case errors.Is(err, tracker.ErrNotFound):
		s.renderList(w, http.StatusNotFound, "Application not found", form)
	case errors.Is(err, tracker.ErrSave): // the store logged it
		s.renderList(w, http.StatusInternalServerError, msgSaveFailed, form)
	default:
		slog.Error("request failed", "err", err)
		s.renderList(w, http.StatusInternalServerError, "Something went wrong", form)
	}
}

// parseForm reads the posted form into r.PostForm. It answers a body over the cap itself and
// returns false. A field it can't decode is left empty, so it fails validation.
func (s *server) parseForm(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var tooLarge *http.MaxBytesError
	if err := r.ParseForm(); errors.As(err, &tooLarge) {
		WriteError(w, http.StatusRequestEntityTooLarge, "Request too large")
		return false
	}
	return true
}

// WriteError sends a page that holds only msg.
func WriteError(w http.ResponseWriter, status int, msg string) {
	msg = html.EscapeString(msg)
	writePage(w, status, fmt.Appendf(nil, `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>%s - jobtrack</title></head>
<body><p id="error" role="alert">%s</p></body>
</html>
`, msg, msg))
}
