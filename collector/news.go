package main

import (
	"regexp"
	"strings"
	"time"
)

// Rules-only news extractor (ARCHITECTURE.md §3.3), built from the FPL note templates seen in
// 2026/27. It reads the injury type and the return date only: the chance of playing is already a
// number in the API (chance_of_playing_next_round). Notes no rule matches are stored as
// "unparsed" for a manual look.
var (
	// "Hamstring injury - Expected back 18 Oct", "Knock - 75% chance of playing", "Illness - Unknown return date"
	statusRe  = regexp.MustCompile(`^(.+?) - (?:\d+% chance of playing|Expected back (\d{1,2} [A-Z][a-z]{2})|Unknown return date)$`)
	suspendRe = regexp.MustCompile(`^Suspended until (\d{1,2} [A-Z][a-z]{2})$`)
	// "Has joined Ajax on loan for the rest of the season", "has joined  Arouca ... seaon.", "... on loan until January"
	loanRe      = regexp.MustCompile(`(?i)^has joined\s+.+\s+on loan(?:\s+until\s+([a-z]+))?`)
	permanentRe = regexp.MustCompile(`(?i)^has joined\s+.+\s+permanently`)
	// "has departed the club as a free agent.", "has returned to Getafe CF"
	leftRe  = regexp.MustCompile(`(?i)^(?:has )?(?:departed|left) the club|^has returned to `)
	squadRe = regexp.MustCompile(`(?i)^not included in squad`)
)

// parseNews returns the note's kind (lower case: hamstring, knock, suspension, loan, transfer,
// left_club, not_in_squad, ...) and the return date it states, if any. now is when the note was
// written; it fixes the year of a date like "5 Jan".
func parseNews(text string, now time.Time) (kind string, expectedReturn *time.Time, method string, confidence float32) {
	s := strings.TrimSpace(text)
	layout, date := "2 Jan", ""
	if m := statusRe.FindStringSubmatch(s); m != nil {
		kind, date = strings.TrimSuffix(strings.ToLower(m[1]), " injury"), m[2]
		if kind == "unspecified" {
			kind = "injury"
		}
	} else if m := suspendRe.FindStringSubmatch(s); m != nil {
		kind, date = "suspension", m[1]
	} else if m := loanRe.FindStringSubmatch(s); m != nil {
		kind, layout, date = "loan", "January", m[1] // "until January" = back from 1 Jan
	} else if permanentRe.MatchString(s) {
		kind = "transfer"
	} else if leftRe.MatchString(s) {
		kind = "left_club"
	} else if squadRe.MatchString(s) {
		kind = "not_in_squad"
	} else {
		return "", nil, "unparsed", 0
	}
	if date != "" {
		expectedReturn = nextDate(layout, date, now)
	}
	return kind, expectedReturn, "rule", 0.95
}

// nextDate parses a date with no year and returns its first occurrence on or after 30 days
// before now, so "5 Jan" written in December is next January and a slightly stale date stays
// in the past instead of jumping a year.
func nextDate(layout, value string, now time.Time) *time.Time {
	t, err := time.Parse(layout, value)
	if err != nil {
		return nil
	}
	from := now.UTC().AddDate(0, 0, -30).Truncate(24 * time.Hour)
	d := time.Date(from.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	if d.Before(from) {
		d = d.AddDate(1, 0, 0)
	}
	return &d
}
