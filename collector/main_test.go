package main

import "testing"

func TestDiff(t *testing.T) {
	s := func(v string) *string { return &v }
	fifty := 50
	p := player{ID: 7, Status: "d", News: "Knock - 50% chance of playing", Chance: &fifty, NowCost: 105}

	if got := diff(map[key]*string{}, []player{p}); len(got) != 4 || got[0].old != nil {
		t.Fatalf("first run should write a 4-field baseline with old=nil, got %+v", got)
	}

	same := map[key]*string{
		{7, "status"}: s("d"), {7, "news"}: s("Knock - 50% chance of playing"),
		{7, "chance_of_playing_next_round"}: s("50"), {7, "now_cost"}: s("105"),
	}
	if got := diff(same, []player{p}); len(got) != 0 {
		t.Fatalf("unchanged player should give no changes, got %+v", got)
	}

	p.Status, p.News, p.Chance, p.NowCost = "a", "", nil, 106
	got := diff(same, []player{p})
	if len(got) != 4 || got[2].new != nil || *got[2].old != "50" || *got[3].new != "106" {
		t.Fatalf("all four fields changed, got %+v", got)
	}

	same[key{7, "chance_of_playing_next_round"}] = nil // a null chance seen before is not a change
	same[key{7, "status"}], same[key{7, "news"}], same[key{7, "now_cost"}] = s("a"), s(""), s("106")
	if got := diff(same, []player{p}); len(got) != 0 {
		t.Fatalf("null chance seen before should not be a change, got %+v", got)
	}
}
