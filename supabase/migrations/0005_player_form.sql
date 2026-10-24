-- FPL's form (average points per match over the last 30 days) and season total points per player, from
-- bootstrap-static. Safe to run twice. The existing read_all policy and anon grant cover the new columns.
alter table players add column if not exists form real;
alter table players add column if not exists total_points int;
