-- player_recent_apps (0004) plus starts, defensive contribution and expected goals conceded over the same last 8
-- finished gameweeks (columns from 0006). New columns go last: create or replace view can only append. Safe to run twice.
create or replace view player_recent_apps with (security_invoker = on) as
select player_id,
       count(*)::int as n_gws,
       (count(*) filter (where minutes > 0))::int as apps,
       (count(*) filter (where minutes >= 60))::int as full_apps,
       coalesce(sum(minutes), 0)::int as minutes,
       coalesce(sum(points), 0)::int as points,
       coalesce(sum(starts), 0)::int as starts,
       coalesce(sum(defensive_contribution), 0)::int as def_contrib,
       coalesce(sum(xgc), 0)::real as xgc
from player_gw_stats
where gw in (select id from gameweeks where finished order by id desc limit 8)
group by player_id;

grant select on player_recent_apps to anon;
