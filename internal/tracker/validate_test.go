package tracker_test

import (
	"errors"
	"strings"
	"testing"

	"jobtrack/internal/tracker"
	"jobtrack/internal/tracker/trackertest"
)

const day = "2026-12-17"

func TestValidate(t *testing.T) {
	e := func(n int) string { return strings.Repeat("\U0001F600", n) } // 4 bytes a character
	type in = tracker.Input
	for _, c := range []struct {
		name string
		in   tracker.Input
		want string // "" is accepted
	}{
		{"TC-M1-05 company only spaces", in{Company: "   ", JobTitle: "Engineer"}, "Company is required"},
		{"TC-M1-05 company first when both are missing", in{}, "Company is required"},
		{"TC-M1-06 no job title", in{Company: "Acme"}, "Job title is required"},
		{"TC-M1-07 company 201", in{Company: e(201), JobTitle: "x"}, "Company is too long; the limit is 200 characters"},
		{"TC-M1-07 job title 201", in{Company: "x", JobTitle: e(201)}, "Job title is too long; the limit is 200 characters"},
		{"TC-M1-07 job URL 2001", in{Company: "x", JobTitle: "x", JobURL: "https://" + e(1993)}, "Job URL is too long; the limit is 2000 characters"},
		{"TC-M1-07 notes 5001", in{Company: "x", JobTitle: "x", Notes: e(5001)}, "Notes is too long; the limit is 5000 characters"},
		{"TC-M1-07 all at the limit", in{Company: e(200), JobTitle: e(200), JobURL: "https://" + e(1992), Notes: e(5000)}, ""},
		{"TC-M1-07 spaces around company don't count", in{Company: " " + e(200) + " ", JobTitle: "x"}, ""},
		{"TC-M1-07 a newline in notes counts once", in{Company: "x", JobTitle: "x", Notes: strings.Repeat("\r\n", 5000)}, ""},
		{"TC-M1-08 ftp", in{Company: "x", JobTitle: "x", JobURL: "ftp://example.com"}, "Job URL must start with http:// or https://"},
		{"TC-M1-08 javascript", in{Company: "x", JobTitle: "x", JobURL: "javascript:alert(1)"}, "Job URL must start with http:// or https://"},
		{"TC-M1-08 http", in{Company: "x", JobTitle: "x", JobURL: "http://example.com"}, ""},
		{"TC-M1-09 no such day", in{Company: "x", JobTitle: "x", DateApplied: "2026-02-30"}, "Date applied must be a valid date, today or earlier"},
		{"TC-M1-09 other format", in{Company: "x", JobTitle: "x", DateApplied: "17/12/2026"}, "Date applied must be a valid date, today or earlier"},
		{"TC-M1-09 tomorrow", in{Company: "x", JobTitle: "x", DateApplied: "2026-12-18"}, "Date applied must be a valid date, today or earlier"},
		{"TC-M1-09 today", in{Company: "x", JobTitle: "x", DateApplied: day}, ""},
		{"M1-T04 unknown stage", in{Company: "x", JobTitle: "x", Stage: "Hired"}, "Unknown stage: Hired"},
		{"M1-T05 malformed id", in{ID: "ABC", Company: "x", JobTitle: "x"}, "This form is not valid; reload the page and try again"},
	} {
		t.Run(c.name, func(t *testing.T) {
			tr, _ := trackertest.New(t, day, nil)
			if c.in.ID == "" {
				c.in.ID = tracker.NewID()
			}
			err := tr.Create(c.in)
			records := len(tr.List().Apps)
			if c.want == "" {
				if err != nil || records != 1 {
					t.Fatalf("error %v, %d records; want it accepted", err, records)
				}
				return
			}
			var ve *tracker.ValidationError
			if !errors.As(err, &ve) || ve.Msg != c.want {
				t.Errorf("error %v, want %q", err, c.want)
			}
			if records != 0 {
				t.Errorf("%d records created", records)
			}
		})
	}
}
