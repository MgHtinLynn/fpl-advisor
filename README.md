# fpl-advisor

Hourly collector of public Fantasy Premier League game data into Supabase, for the FPL Advisor term project (CPE 663, KMUTT). It stores public game data only, never manager data.

Each run fetches `bootstrap-static` and `fixtures`, upserts teams, players, gameweeks and fixtures, and logs every change in a player's `status`, `news`, `chance_of_playing_next_round` and `now_cost` to `changes`. The first run of each UTC day also saves `player_snapshots` (with `ep_next`) and the raw JSON to the private `raw` Storage bucket. Every run writes a `collector_runs` row, so gaps are visible.

## Setup

1. Paste `supabase/migrations/0001_init.sql` into the Supabase SQL editor and run it.
2. `cp .env.example .env` and fill it in.
3. Run once: `go build -o bin/collector ./collector && set -a && . ./.env && ./bin/collector`
4. GitHub: add `DATABASE_URL`, `SUPABASE_URL` and `SUPABASE_SERVICE_KEY` as Actions secrets. `.github/workflows/collect.yml` runs hourly at :07; start it by hand from the Actions tab.
5. Laptop fallback (assumes the repo is at `~/Code/htinlynn/fpl-advisor`):
   `cp collector/fpl-advisor.collector.plist ~/Library/LaunchAgents/ && launchctl bootstrap gui/$(id -u) ~/Library/LaunchAgents/fpl-advisor.collector.plist`
   Logs go to `~/Library/Logs/fpl-collector.log`.

GitHub turns off scheduled workflows in a public repo after 60 days without a commit.
