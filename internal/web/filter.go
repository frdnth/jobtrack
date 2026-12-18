package web

import (
	"net/http"

	"jobtrack/internal/tracker"
)

// filterParam is the stage filter a form or link carries, so the user gets back to the list they
// came from. Anything but a stage counts as no filter.
func filterParam(r *http.Request) string {
	filter := r.URL.Query().Get("filter")
	if r.Method == http.MethodPost {
		filter = r.PostFormValue("filter")
	}
	if !tracker.IsStage(filter) {
		return ""
	}
	return filter
}

// backURL is the list with that filter. Stage names need no escaping.
func backURL(filter string) string {
	if filter == "" {
		return "/"
	}
	return "/?stage=" + filter
}

// redirectBack answers a form that worked.
func redirectBack(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, backURL(filterParam(r)), http.StatusSeeOther)
}

// blankForm is an empty add form on the list with that filter.
func blankForm(r *http.Request) formValues { return formValues{Filter: filterParam(r)} }
