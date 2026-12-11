-- Player status, like on Discord (online, away, do not disturb, invisible).
--
-- The frontend sends a heartbeat about once a minute (POST
-- /api/v1/me/heartbeat). A player without one for 2.5 minutes is offline; the
-- API works that out when it reads the row, so nothing has to run on a timer.
--
-- The columns are on users, not on player_profiles: a heartbeat must not
-- change the profile's updated_at, which other players see.

create type public.presence_status as enum ('ONLINE', 'AWAY', 'DND', 'INVISIBLE');

alter table public.users
  add column last_seen_at    timestamptz,
  add column is_idle         boolean not null default false,
  add column presence_status public.presence_status not null default 'ONLINE';

comment on column public.users.last_seen_at is
  'Last heartbeat. NULL = signed out or never seen (offline).';
comment on column public.users.is_idle is
  'No activity in the app for a while (from the last heartbeat). Shows ONLINE as AWAY.';
comment on column public.users.presence_status is
  'The status the player picked. INVISIBLE is PRIVATE: others must see OFFLINE.';
