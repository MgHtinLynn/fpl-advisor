-- Public FPL game data only. No manager tables, by design.
create table teams (
  id int primary key, name text, short_name text,
  strength_attack_home int, strength_attack_away int,
  strength_defence_home int, strength_defence_away int
);
create table players (
  id int primary key, web_name text, team_id int references teams(id),
  position smallint  -- 1 GK, 2 DEF, 3 MID, 4 FWD
);
create table gameweeks (
  id int primary key, deadline timestamptz,
  is_current boolean, is_next boolean, finished boolean
);
create table player_snapshots (
  player_id int references players(id), collected_on date,  -- UTC date, one per day
  price int, status text, news text, chance_next int, ep_next real, selected_pct real,
  transfers_in_event int, transfers_out_event int, cost_change_event int,
  primary key (player_id, collected_on)
);
create table fixtures (
  id int primary key, gw int, home_id int, away_id int,  -- gw null = unscheduled
  home_difficulty int, away_difficulty int, kickoff timestamptz,
  home_score int, away_score int, finished boolean
);
create table player_gw_stats (
  player_id int, gw int, minutes int, points int, goals int, assists int,
  clean_sheet int, bonus int, xg real, xa real,
  primary key (player_id, gw)
);
create table news_facts (
  id bigint generated always as identity primary key,
  player_id int, collected_at timestamptz, source_text text,
  kind text, expected_return text, chance int, method text, confidence real
);
create table changes (
  id bigint generated always as identity primary key,
  player_id int, collected_at timestamptz,
  field text, old_value text, new_value text
);
create index on changes (player_id, collected_at);
create table collector_runs (
  ran_at timestamptz primary key, ok boolean, note text
);

-- Public read, no public write. The Go collector writes as the database owner, which bypasses RLS.
do $$ declare t text; begin
  foreach t in array array['teams','players','gameweeks','player_snapshots','fixtures',
                           'player_gw_stats','news_facts','changes','collector_runs'] loop
    execute format('alter table %I enable row level security', t);
    execute format('create policy read_all on %I for select to anon using (true)', t);
  end loop;
end $$;

-- Private bucket for the daily raw JSON (raw/YYYY-MM-DD/*.json).
insert into storage.buckets (id, name, public) values ('raw', 'raw', false)
on conflict (id) do nothing;
