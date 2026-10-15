-- Phase 2: live player fields, gameweek data_checked, news_facts for the rules-only extractor.
-- Safe to run twice. The existing read_all policies and anon grants cover the new columns.
alter table players
  add column if not exists first_name text,
  add column if not exists second_name text,
  add column if not exists now_cost int,
  add column if not exists status text,
  add column if not exists news text,
  add column if not exists news_added timestamptz,
  add column if not exists chance_next int,
  add column if not exists ep_next real,
  add column if not exists selected_pct real,
  add column if not exists transfers_in_event int,
  add column if not exists transfers_out_event int,
  add column if not exists cost_change_start int;

alter table gameweeks add column if not exists data_checked boolean;

-- news_facts is still empty. Chance of playing comes from the API, not the text.
alter table news_facts drop column if exists chance;
alter table news_facts alter column expected_return type date using expected_return::date;
-- One fact per distinct note per player; the collector inserts with on conflict do nothing.
create unique index if not exists news_facts_player_id_source_text_key on news_facts (player_id, source_text);
