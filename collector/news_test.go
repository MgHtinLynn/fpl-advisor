package main

import (
	"testing"
	"time"
)

func TestParseNews(t *testing.T) {
	day := func(y int, m time.Month, d int) *time.Time {
		t := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
		return &t
	}
	oct15 := time.Date(2026, 10, 15, 9, 30, 0, 0, time.UTC)
	dec20 := time.Date(2026, 12, 20, 18, 0, 0, 0, time.UTC)
	jan10 := time.Date(2027, 1, 10, 8, 0, 0, 0, time.UTC)

	for _, c := range []struct {
		text string
		now  time.Time
		kind string // "" = unparsed
		ret  *time.Time
	}{
		// "<type> - <status>": the chance of playing is not extracted.
		{"Hamstring injury - Expected back 17 Oct", oct15, "hamstring", day(2026, 10, 17)},
		{"Leg injury - Expected back 28 Nov", oct15, "leg", day(2026, 11, 28)},
		{"Foot injury - Expected back 7 Nov", oct15, "foot", day(2026, 11, 7)},
		{"Ankle injury - 75% chance of playing", oct15, "ankle", nil},
		{"Hamstring injury - 50% chance of playing", oct15, "hamstring", nil},
		{"Achilles injury - Unknown return date", oct15, "achilles", nil},
		{"Unspecified injury - Expected back 18 Oct", oct15, "injury", day(2026, 10, 18)},
		{"Unspecified injury - Unknown return date", oct15, "injury", nil},
		{"Knock - 75% chance of playing", oct15, "knock", nil},
		{"Illness - Unknown return date", oct15, "illness", nil},
		{"Suspended until 25 Oct", oct15, "suspension", day(2026, 10, 25)},
		{"Suspended until 7 Nov", oct15, "suspension", day(2026, 11, 7)},
		// Moves, including FPL's typos and double spaces.
		{"Has joined Ajax on loan for the rest of the season", oct15, "loan", nil},
		{"has joined  Kasimpasa on loan for the rest of the seaon.", oct15, "loan", nil},
		{"has joined West Ham on loan for the rest of the seaon.", oct15, "loan", nil},
		{"Has joined Lincoln City on loan until January", oct15, "loan", day(2027, 1, 1)},
		{"Has joined Al Hilal permanently", oct15, "transfer", nil},
		{"Has joined Shabab Al-Ahli Dubai permanently", oct15, "transfer", nil},
		{"has departed the club as a free agent.", oct15, "left_club", nil},
		{"has returned to Getafe CF", oct15, "left_club", nil},
		{"not included in squad.", oct15, "not_in_squad", nil},
		// The year rolls over at the turn of the season, and a slightly stale date keeps its year.
		{"Knee injury - Expected back 5 Jan", dec20, "knee", day(2027, 1, 5)},
		{"Has joined Oxford United on loan until January", dec20, "loan", day(2027, 1, 1)},
		{"Calf injury - Expected back 28 Dec", jan10, "calf", day(2026, 12, 28)},
		{"Suspended until 25 Oct", time.Date(2027, 8, 1, 0, 0, 0, 0, time.UTC), "suspension", day(2027, 10, 25)},
		// No rule: stored for a manual look.
		{"Lack of match fitness", oct15, "", nil},
		{"Hamstring injury - Expected back early Nov", oct15, "", nil},
		{"", oct15, "", nil},
	} {
		kind, ret, method, conf := parseNews(c.text, c.now)
		wantMethod, wantConf := "rule", float32(0.95)
		if c.kind == "" {
			wantMethod, wantConf = "unparsed", 0
		}
		if kind != c.kind || method != wantMethod || conf != wantConf ||
			(ret == nil) != (c.ret == nil) || ret != nil && !ret.Equal(*c.ret) {
			t.Errorf("parseNews(%q) = %q, %v, %q, %v; want %q, %v, %q, %v",
				c.text, kind, ret, method, conf, c.kind, c.ret, wantMethod, wantConf)
		}
	}
}
