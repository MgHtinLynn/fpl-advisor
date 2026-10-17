-- Appearances over the last 8 finished gameweeks, for the web advisor's "Played X of the last 8" fact and a
-- returning player's points per appearance. A view, so the collector writes nothing new. Safe to run twice.
-- security_invoker: anon reads it through player_gw_stats' own read_all policy.
-- n_gws counts the player's rows in the window (fewer for a player added to FPL mid-window).
create or replace view player_recent_apps with (security_invoker = on) as
select player_id,
       count(*)::int as n_gws,
       (count(*) filter (where minutes > 0))::int as apps,
       (count(*) filter (where minutes >= 60))::int as full_apps,
       coalesce(sum(minutes), 0)::int as minutes,
       coalesce(sum(points), 0)::int as points
from player_gw_stats
where gw in (select id from gameweeks where finished order by id desc limit 8)
group by player_id;

grant select on player_recent_apps to anon;
