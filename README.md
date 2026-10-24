# fpl-advisor

Hourly collector of public Fantasy Premier League game data into Supabase, for the FPL Advisor term project (CPE 663, KMUTT). It stores public game data only, never manager data.

Each run:
- fetches `bootstrap-static` and `fixtures` and upserts teams, players (with the live fields: price, status, news, `chance_next`, `ep_next`, `selected_pct`, transfers this GW), gameweeks (with `data_checked`) and fixtures;
- logs every change in a player's `status`, `news`, `chance_of_playing_next_round` and `now_cost` to `changes`;
- stores each new news note once per player in `news_facts`, parsed by rules only (`collector/news.go`, no LLM): `kind` (hamstring, knock, suspension, loan, transfer, left_club, ...) and `expected_return` (a date). The chance of playing is not read from the text, since FPL already sends it as a number. Notes no rule matches get `method = 'unparsed'` for a manual look;
- for each gameweek that is `finished` and `data_checked` but has no `player_gw_stats` rows with `starts` yet, fetches `event/{gw}/live/` once and stores minutes, starts, points, goals, assists, clean sheets, bonus, defensive contribution, xG, xA and xGC per player (the first run backfills every finished gameweek).

The first run of each UTC day also saves `player_snapshots` (with `ep_next`) and the raw JSON to the private `raw` Storage bucket. Every run writes a `collector_runs` row, so gaps are visible; the note reads like `changes=12 news=3 gw_stats=0`.

## Setup

1. Paste `supabase/migrations/0001_init.sql` into the Supabase SQL editor and run it.
2. `cp .env.example .env` and fill it in.
3. Run once: `go build -o bin/collector ./collector && set -a && . ./.env && ./bin/collector`
4. GitHub: add `DATABASE_URL`, `SUPABASE_URL` and `SUPABASE_SERVICE_KEY` as Actions secrets. `.github/workflows/collect.yml` runs hourly at :07; start it by hand from the Actions tab.
5. Laptop fallback (assumes the repo is at `~/Code/htinlynn/fpl-advisor`):
   `cp collector/fpl-advisor.collector.plist ~/Library/LaunchAgents/ && launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/fpl-advisor.collector.plist`
   Logs go to `~/Library/Logs/fpl-collector.log`.

GitHub turns off scheduled workflows in a public repo after 60 days without a commit.

## Migration 0007 (recent starts and defence)

Paste `supabase/migrations/0007_recent_apps_defence.sql` into the SQL editor and run it. It adds `starts`, `def_contrib` and `xgc` (sums over the last 8 finished gameweeks) to the `player_recent_apps` view, for the web advisor's "Games" line. The collector is unchanged. It is safe to run twice.

## Migration 0006 (defence, set pieces)

Paste `supabase/migrations/0006_gw_defence_set_pieces.sql` into the SQL editor and run it before rebuilding or pushing the collector. It adds `starts`, `defensive_contribution` and `xgc` (expected goals conceded) to `player_gw_stats`, and `penalties_order`, `corners_order` and `direct_freekicks_order` to `players` (1 = first choice). The next run fetches every finished gameweek again once to fill the new columns for past rows. It is safe to run twice.

## Migration 0005 (form, total points)

Paste `supabase/migrations/0005_player_form.sql` into the SQL editor and run it before rebuilding or pushing the collector. It adds `players.form` (FPL's average points per match over the last 30 days) and `players.total_points` (season total). Points per gameweek are already in `player_gw_stats`. It is safe to run twice.

## Migration 0003 (minutes)

Paste `supabase/migrations/0003_player_minutes.sql` into the SQL editor and run it before rebuilding or pushing the collector. It adds `players.minutes` (season minutes from bootstrap-static), which the web advisor uses to shrink small-sample `ep_next`. It is safe to run twice.

## Migration 0002 (phase 2)

Paste `supabase/migrations/0002_live_players_gw_stats_news.sql` into the SQL editor and run it **before** rebuilding the collector or pushing it (the Actions workflow runs `go run ./collector`). It adds the live `players` columns and `gameweeks.data_checked`, makes `news_facts.expected_return` a `date`, drops `news_facts.chance` and adds a unique index on `news_facts (player_id, source_text)`. It is safe to run twice. The old binary keeps working against the new schema, so then rebuild for launchd: `go build -o bin/collector ./collector`.

## Labelling news

Run this in the SQL editor and download the result as CSV, then fill in the two label columns. For the evaluation, hand-label about 100 notes collected after the rules were written and compare per field.

```sql
select id, collected_at, player_id, source_text, kind, expected_return, method,
  '' as label_kind, '' as label_expected_return
from news_facts order by id;
```
