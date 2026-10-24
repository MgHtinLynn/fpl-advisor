-- Per gameweek: starts, defensive contribution and expected goals conceded, from event/{gw}/live/. The collector
-- refetches every checked gameweek that has no starts yet, so the next run backfills the old rows.
-- Per player: set-piece order (1 = first choice, null = not on the list), from bootstrap-static.
-- Safe to run twice. The existing read_all policies and anon grants cover the new columns.
alter table player_gw_stats add column if not exists starts int;
alter table player_gw_stats add column if not exists defensive_contribution int;
alter table player_gw_stats add column if not exists xgc real;
alter table players add column if not exists penalties_order int;
alter table players add column if not exists corners_order int;
alter table players add column if not exists direct_freekicks_order int;
