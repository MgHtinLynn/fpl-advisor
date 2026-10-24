// Command collector runs once an hour (ARCHITECTURE.md §3.2): it fetches the public FPL
// game data, upserts it, logs every change in the tracked player fields, stores each new news
// note as a rule-parsed fact, fills player_gw_stats once per checked gameweek, and on the first
// run of each UTC day saves a full snapshot (with ep_next) plus the raw JSON. Then it exits.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	now := time.Now().UTC()

	conn, err := pgx.Connect(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	note, err := run(ctx, conn, now)
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		note = "github " + note
	} else {
		note = "laptop " + note
	}
	if err != nil {
		note += " error: " + err.Error()
	}
	// Every run leaves a row, failed or not, so gaps in the history are visible.
	if _, e := conn.Exec(ctx, "insert into collector_runs values ($1, $2, $3)", now, err == nil, note); e != nil {
		log.Fatal(e)
	}
	log.Println(note)
	if err != nil {
		os.Exit(1)
	}
}

func run(ctx context.Context, conn *pgx.Conn, now time.Time) (string, error) {
	bootRaw, err := get("bootstrap-static/")
	if err != nil {
		return "", err
	}
	fixRaw, err := get("fixtures/")
	if err != nil {
		return "", err
	}
	var boot bootstrap
	var fixtures []fixture
	if err := json.Unmarshal(bootRaw, &boot); err != nil {
		return "", err
	}
	if err := json.Unmarshal(fixRaw, &fixtures); err != nil {
		return "", err
	}
	if len(boot.Elements) == 0 || len(boot.Teams) == 0 {
		return "", fmt.Errorf("bootstrap-static has no players or teams")
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	// GitHub Actions and the laptop may overlap; run one at a time.
	if _, err := tx.Exec(ctx, "select pg_advisory_xact_lock(663)"); err != nil {
		return "", err
	}

	b := &pgx.Batch{}
	for _, t := range boot.Teams {
		b.Queue(`insert into teams values ($1,$2,$3,$4,$5,$6,$7) on conflict (id) do update set
			name=excluded.name, short_name=excluded.short_name,
			strength_attack_home=excluded.strength_attack_home, strength_attack_away=excluded.strength_attack_away,
			strength_defence_home=excluded.strength_defence_home, strength_defence_away=excluded.strength_defence_away`,
			t.ID, t.Name, t.ShortName, t.StrengthAttackHome, t.StrengthAttackAway, t.StrengthDefenceHome, t.StrengthDefenceAway)
	}
	for _, p := range boot.Elements {
		b.Queue(`insert into players (id, web_name, first_name, second_name, team_id, position,
			now_cost, status, news, news_added, chance_next, ep_next, selected_pct,
			transfers_in_event, transfers_out_event, cost_change_start, minutes, form, total_points,
			penalties_order, corners_order, direct_freekicks_order)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12::text::real,$13::text::real,$14,$15,$16,$17,$18::text::real,$19,
			$20,$21,$22)
			on conflict (id) do update set
			web_name=excluded.web_name, first_name=excluded.first_name, second_name=excluded.second_name,
			team_id=excluded.team_id, position=excluded.position, now_cost=excluded.now_cost,
			status=excluded.status, news=excluded.news, news_added=excluded.news_added,
			chance_next=excluded.chance_next, ep_next=excluded.ep_next, selected_pct=excluded.selected_pct,
			transfers_in_event=excluded.transfers_in_event, transfers_out_event=excluded.transfers_out_event,
			cost_change_start=excluded.cost_change_start, minutes=excluded.minutes, form=excluded.form, total_points=excluded.total_points,
			penalties_order=excluded.penalties_order, corners_order=excluded.corners_order,
			direct_freekicks_order=excluded.direct_freekicks_order`,
			p.ID, p.WebName, p.FirstName, p.SecondName, p.Team, p.ElementType,
			p.NowCost, p.Status, p.News, p.NewsAdded, p.Chance, p.EpNext, p.SelectedByPercent,
			p.TransfersInEvent, p.TransfersOutEvent, p.CostChangeStart, p.Minutes, p.Form, p.TotalPoints,
			p.PenaltiesOrder, p.CornersOrder, p.FreekicksOrder)
	}
	for _, e := range boot.Events {
		b.Queue(`insert into gameweeks (id, deadline, is_current, is_next, finished, data_checked)
			values ($1,$2,$3,$4,$5,$6) on conflict (id) do update set
			deadline=excluded.deadline, is_current=excluded.is_current, is_next=excluded.is_next,
			finished=excluded.finished, data_checked=excluded.data_checked`,
			e.ID, e.Deadline, e.IsCurrent, e.IsNext, e.Finished, e.DataChecked)
	}
	for _, f := range fixtures {
		b.Queue(`insert into fixtures values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) on conflict (id) do update set
			gw=excluded.gw, home_id=excluded.home_id, away_id=excluded.away_id,
			home_difficulty=excluded.home_difficulty, away_difficulty=excluded.away_difficulty, kickoff=excluded.kickoff,
			home_score=excluded.home_score, away_score=excluded.away_score, finished=excluded.finished`,
			f.ID, f.Event, f.TeamH, f.TeamA, f.TeamHDifficulty, f.TeamADifficulty, f.KickoffTime, f.TeamHScore, f.TeamAScore, f.Finished)
	}
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return "", fmt.Errorf("upsert: %w", err)
	}

	// Latest known value of each tracked field = newest changes row (the first run writes a baseline).
	rows, _ := tx.Query(ctx, `select distinct on (player_id, field) player_id, field, new_value
		from changes order by player_id, field, collected_at desc, id desc`)
	prev := map[key]*string{}
	var k key
	var v *string
	if _, err := pgx.ForEachRow(rows, []any{&k.id, &k.field, &v}, func() error {
		prev[k] = v
		return nil
	}); err != nil {
		return "", fmt.Errorf("read changes: %w", err)
	}
	changed := diff(prev, boot.Elements)
	b = &pgx.Batch{}
	for _, c := range changed {
		b.Queue("insert into changes (player_id, collected_at, field, old_value, new_value) values ($1,$2,$3,$4,$5)",
			c.id, now, c.field, c.old, c.new)
	}
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return "", fmt.Errorf("insert changes: %w", err)
	}
	note := fmt.Sprintf("changes=%d", len(changed))

	// Each distinct note per player becomes one fact; the year of its date is read from news_added.
	facts := int64(0)
	b = &pgx.Batch{}
	for _, p := range boot.Elements {
		if p.News == "" {
			continue
		}
		written := now
		if p.NewsAdded != nil {
			written = *p.NewsAdded
		}
		kind, ret, method, conf := parseNews(p.News, written)
		b.Queue(`insert into news_facts (player_id, collected_at, source_text, kind, expected_return, method, confidence)
			values ($1,$2,$3,nullif($4,''),$5,$6,$7) on conflict (player_id, source_text) do nothing`,
			p.ID, now, p.News, kind, ret, method, conf).Exec(func(ct pgconn.CommandTag) error {
			facts += ct.RowsAffected()
			return nil
		})
	}
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return "", fmt.Errorf("news facts: %w", err)
	}
	note += fmt.Sprintf(" news=%d", facts)

	// Per-player points once FPL has checked a finished gameweek (the first run backfills). A gameweek with
	// no starts yet was stored before migration 0006, so it is fetched again and its rows updated.
	rows, _ = tx.Query(ctx, `select id from gameweeks g where finished and data_checked
		and not exists (select 1 from player_gw_stats s where s.gw = g.id and s.starts is not null) order by id`)
	gws, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return "", fmt.Errorf("gameweeks to fill: %w", err)
	}
	stats := 0
	var liveErr error
	for _, gw := range gws {
		// A failed fetch keeps this hour's other data; the gameweek is retried next run.
		var l live
		raw, err := get(fmt.Sprintf("event/%d/live/", gw))
		if err == nil {
			err = json.Unmarshal(raw, &l)
		}
		if err != nil {
			liveErr = fmt.Errorf("gw %d live: %w", gw, err)
			break
		}
		b = &pgx.Batch{}
		for _, e := range l.Elements {
			s := e.Stats
			b.Queue(`insert into player_gw_stats (player_id, gw, minutes, points, goals, assists, clean_sheet, bonus, xg, xa,
				starts, defensive_contribution, xgc)
				values ($1,$2,$3,$4,$5,$6,$7,$8,$9::text::real,$10::text::real,$11,$12,$13::text::real)
				on conflict (player_id, gw) do update set starts=excluded.starts,
				defensive_contribution=excluded.defensive_contribution, xgc=excluded.xgc`,
				e.ID, gw, s.Minutes, s.TotalPoints, s.GoalsScored, s.Assists, s.CleanSheets, s.Bonus,
				s.ExpectedGoals, s.ExpectedAssists, s.Starts, s.DefContribution, s.ExpectedGC)
		}
		if err := tx.SendBatch(ctx, b).Close(); err != nil {
			return "", fmt.Errorf("gw %d stats: %w", gw, err)
		}
		stats += len(l.Elements)
	}
	note += fmt.Sprintf(" gw_stats=%d", stats)

	// First run of the UTC day: full snapshot + raw JSON.
	day := now.Truncate(24 * time.Hour)
	var done bool
	if err := tx.QueryRow(ctx, "select exists (select 1 from player_snapshots where collected_on = $1)", day).Scan(&done); err != nil {
		return "", err
	}
	var rawErr error
	if !done {
		b = &pgx.Batch{}
		for _, p := range boot.Elements {
			b.Queue("insert into player_snapshots values ($1,$2,$3,$4,$5,$6,$7::text::real,$8::text::real,$9,$10,$11) on conflict do nothing",
				p.ID, day, p.NowCost, p.Status, p.News, p.Chance, p.EpNext, p.SelectedByPercent,
				p.TransfersInEvent, p.TransfersOutEvent, p.CostChangeEvent)
		}
		if err := tx.SendBatch(ctx, b).Close(); err != nil {
			return "", fmt.Errorf("snapshot: %w", err)
		}
		note += fmt.Sprintf(" snapshot=%d", len(boot.Elements))
		// ponytail: a failed raw upload is not retried that day; the snapshot rows matter more.
		dir := day.Format("2006-01-02") + "/"
		rawErr = upload(dir+"bootstrap-static.json", bootRaw)
		if rawErr == nil {
			rawErr = upload(dir+"fixtures.json", fixRaw)
		}
		if rawErr == nil {
			note += " raw=ok"
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	// The hour's data is committed, so the run counts as ok (the web freshness pill reads ok);
	// a missed gameweek fetch or raw upload is only a warning and is retried later.
	if e := errors.Join(liveErr, rawErr); e != nil {
		note += " warn: " + e.Error()
	}
	return note, nil
}

type key struct {
	id    int
	field string
}

type change struct {
	key
	old, new *string
}

var trackedFields = []string{"status", "news", "chance_of_playing_next_round", "now_cost"}

func value(p player, field string) *string {
	var s string
	switch field {
	case "status":
		s = p.Status
	case "news":
		s = p.News
	case "chance_of_playing_next_round":
		if p.Chance == nil {
			return nil
		}
		s = strconv.Itoa(*p.Chance)
	case "now_cost":
		s = strconv.Itoa(p.NowCost)
	}
	return &s
}

// diff returns one change per tracked field that differs from prev, or that prev has never seen.
func diff(prev map[key]*string, players []player) []change {
	var out []change
	for _, p := range players {
		for _, f := range trackedFields {
			k := key{p.ID, f}
			old, seen := prev[k]
			v := value(p, f)
			if seen && (old == v || old != nil && v != nil && *old == *v) {
				continue
			}
			out = append(out, change{k, old, v})
		}
	}
	return out
}

// upload puts one file in the private `raw` Storage bucket (overwrites if it exists).
func upload(path string, body []byte) error {
	req, _ := http.NewRequest("POST", os.Getenv("SUPABASE_URL")+"/storage/v1/object/raw/"+path, bytes.NewReader(body))
	apiKey := os.Getenv("SUPABASE_SERVICE_KEY")
	req.Header.Set("apikey", apiKey)
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-upsert", "true")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("raw upload: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("raw upload %s: %s %s", path, resp.Status, msg)
	}
	return nil
}
