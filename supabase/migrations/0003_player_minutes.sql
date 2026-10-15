-- Season minutes per player, so the web advisor can shrink small-sample ep_next toward the position average.
-- Safe to run twice. The existing read_all policy and anon grant cover the new column.
alter table players add column if not exists minutes int;
