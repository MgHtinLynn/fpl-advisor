package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

const fplBase = "https://fantasy.premierleague.com/api/"

// Only the fields we store. The full JSON goes to Storage once a day.
type bootstrap struct {
	Teams []struct {
		ID                  int    `json:"id"`
		Name                string `json:"name"`
		ShortName           string `json:"short_name"`
		StrengthAttackHome  int    `json:"strength_attack_home"`
		StrengthAttackAway  int    `json:"strength_attack_away"`
		StrengthDefenceHome int    `json:"strength_defence_home"`
		StrengthDefenceAway int    `json:"strength_defence_away"`
	} `json:"teams"`
	Events []struct {
		ID          int       `json:"id"`
		Deadline    time.Time `json:"deadline_time"`
		IsCurrent   bool      `json:"is_current"`
		IsNext      bool      `json:"is_next"`
		Finished    bool      `json:"finished"`
		DataChecked bool      `json:"data_checked"`
	} `json:"events"`
	Elements []player `json:"elements"`
}

type player struct {
	ID                int        `json:"id"`
	WebName           string     `json:"web_name"`
	FirstName         string     `json:"first_name"`
	SecondName        string     `json:"second_name"`
	Team              int        `json:"team"`
	ElementType       int        `json:"element_type"`
	NowCost           int        `json:"now_cost"`
	Status            string     `json:"status"`
	News              string     `json:"news"`
	NewsAdded         *time.Time `json:"news_added"`
	Chance            *int       `json:"chance_of_playing_next_round"`
	EpNext            *string    `json:"ep_next"`             // FPL sends "2.0"
	Form              *string    `json:"form"`                // FPL sends "5.2"
	SelectedByPercent *string    `json:"selected_by_percent"` // FPL sends "43.7"
	TransfersInEvent  int        `json:"transfers_in_event"`
	TransfersOutEvent int        `json:"transfers_out_event"`
	CostChangeEvent   int        `json:"cost_change_event"`
	CostChangeStart   int        `json:"cost_change_start"`
	Minutes           int        `json:"minutes"`
	TotalPoints       int        `json:"total_points"`
	PenaltiesOrder    *int       `json:"penalties_order"`
	CornersOrder      *int       `json:"corners_and_indirect_freekicks_order"`
	FreekicksOrder    *int       `json:"direct_freekicks_order"`
}

// event/{gw}/live/: per-player totals for one gameweek (both fixtures in a double).
type live struct {
	Elements []struct {
		ID    int `json:"id"`
		Stats struct {
			Minutes         int    `json:"minutes"`
			TotalPoints     int    `json:"total_points"`
			GoalsScored     int    `json:"goals_scored"`
			Assists         int    `json:"assists"`
			CleanSheets     int    `json:"clean_sheets"`
			Bonus           int    `json:"bonus"`
			ExpectedGoals   string `json:"expected_goals"`   // FPL sends "0.35"
			ExpectedAssists string `json:"expected_assists"` // FPL sends "0.12"
			ExpectedGC      string `json:"expected_goals_conceded"`
			Starts          int    `json:"starts"`
			DefContribution int    `json:"defensive_contribution"`
		} `json:"stats"`
	} `json:"elements"`
}

type fixture struct {
	ID              int        `json:"id"`
	Event           *int       `json:"event"`
	TeamH           int        `json:"team_h"`
	TeamA           int        `json:"team_a"`
	TeamHDifficulty int        `json:"team_h_difficulty"`
	TeamADifficulty int        `json:"team_a_difficulty"`
	KickoffTime     *time.Time `json:"kickoff_time"`
	TeamHScore      *int       `json:"team_h_score"`
	TeamAScore      *int       `json:"team_a_score"`
	Finished        bool       `json:"finished"`
}

var client = &http.Client{Timeout: 30 * time.Second}

// get fetches an FPL endpoint, retrying 429/5xx and network errors with backoff.
func get(path string) ([]byte, error) {
	var last error
	for i := 0; i < 4; i++ {
		if i > 0 {
			time.Sleep(time.Duration(i*i) * 5 * time.Second) // 5s, 20s, 45s
		}
		req, _ := http.NewRequest("GET", fplBase+path, nil)
		req.Header.Set("User-Agent", "Mozilla/5.0 (fpl-advisor collector; KMUTT student project)")
		resp, err := client.Do(req)
		if err != nil {
			last = err
			continue
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		switch {
		case err != nil:
			last = err
		case resp.StatusCode == 200:
			return body, nil
		default:
			last = fmt.Errorf("GET %s: %s", path, resp.Status)
			if resp.StatusCode != 429 && resp.StatusCode < 500 {
				return nil, last
			}
		}
	}
	return nil, last
}
