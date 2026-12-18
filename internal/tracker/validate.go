package tracker

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	msgCompany     = "Company is required"
	msgJobTitle    = "Job title is required"
	msgTooLong     = "%s is too long; the limit is %d characters"
	msgJobURL      = "Job URL must start with http:// or https://"
	msgDateApplied = "Date applied must be a valid date, today or earlier"
	msgStage       = "Unknown stage: %s"
	msgBadForm     = "This form is not valid; reload the page and try again"
)

// validate trims and normalizes in, then checks it in the PRD's order (AC-001.2 to AC-001.6, then
// AC-003.3). It returns the first rule that fails, as a *ValidationError.
func validate(in *Input, today string) error {
	for _, f := range []*string{&in.Company, &in.JobTitle, &in.JobURL, &in.DateApplied} {
		*f = strings.TrimSpace(*f)
	}
	// Browsers send CRLF for a newline in a textarea; the user typed one character.
	in.Notes = strings.ReplaceAll(in.Notes, "\r\n", "\n")

	if in.Company == "" {
		return &ValidationError{msgCompany}
	}
	if in.JobTitle == "" {
		return &ValidationError{msgJobTitle}
	}
	for _, f := range []struct {
		name, value string
		limit       int
	}{
		{"Company", in.Company, 200},
		{"Job title", in.JobTitle, 200},
		{"Job URL", in.JobURL, 2000},
		{"Notes", in.Notes, 5000},
	} {
		if utf8.RuneCountInString(f.value) > f.limit {
			return &ValidationError{fmt.Sprintf(msgTooLong, f.name, f.limit)}
		}
	}
	if in.JobURL != "" && !strings.HasPrefix(in.JobURL, "http://") && !strings.HasPrefix(in.JobURL, "https://") {
		return &ValidationError{msgJobURL}
	}
	if in.DateApplied != "" {
		if _, ok := parseDate(in.DateApplied); !ok || in.DateApplied > today {
			return &ValidationError{msgDateApplied}
		}
	}
	if !IsStage(in.Stage) {
		return &ValidationError{fmt.Sprintf(msgStage, in.Stage)}
	}
	return nil
}
