-- Avatars and the rules for posting listings.
--
-- 1. avatars: each player's profile picture, in the database. The API crops
--    every upload to the square the player picked and stores it as a 512x512
--    JPEG (usually 30-80 kB), so thousands of players fit in the free Supabase
--    plan. It is served by the API at /api/v1/avatars/{id}; every upload gets
--    a new id, so browsers may cache that URL forever. If they ever need more
--    space, move the bytes to object storage and keep the URL.
-- 2. player_profiles.avatar_url is dropped: it was never used.
-- 3. listings: posting needs a saved profile (the dashboard shows the author's
--    rank, roles and languages from it), and a player can have at most 5
--    active listings.

-- -----------------------------------------------------------------------------
-- avatars
-- -----------------------------------------------------------------------------

create table public.avatars (
  id           uuid        primary key default gen_random_uuid(),
  user_id      uuid        not null references public.users (id) on delete cascade,
  image        bytea       not null,
  content_type varchar(32) not null,
  width        smallint    not null,
  height       smallint    not null,
  created_at   timestamptz not null default now(),

  constraint avatars_user_id_key     unique (user_id),
  constraint avatars_content_type    check (content_type in ('image/jpeg', 'image/png', 'image/webp')),
  constraint avatars_image_size      check (octet_length(image) between 1 and 1048576),
  constraint avatars_dimensions      check (width between 1 and 2048 and height between 1 and 2048)
);

alter table public.avatars enable row level security;

comment on table  public.avatars is 'Profile pictures, already cropped and scaled by the API. One per user.';
comment on column public.avatars.id is 'Changes with every upload, so /api/v1/avatars/{id} never changes content.';

alter table public.player_profiles drop column avatar_url;

-- -----------------------------------------------------------------------------
-- listings: a profile is required, at most 5 active per player
-- -----------------------------------------------------------------------------

create function public.check_listing_captain()
returns trigger
language plpgsql
set search_path = ''
as $$
begin
  -- Locking the captain's profile makes two listings posted at the same time
  -- wait for each other, so both can't slip under the limit.
  perform 1 from public.player_profiles where user_id = new.captain_id for update;
  if not found then
    raise exception 'save your profile before posting a listing'
      using errcode = 'check_violation', constraint = 'listings_captain_has_profile';
  end if;

  if new.status = 'ACTIVE' and (
    select count(*) from public.listings
    where captain_id = new.captain_id and status = 'ACTIVE'
  ) >= 5 then
    raise exception 'at most 5 active listings per player'
      using errcode = 'check_violation', constraint = 'listings_active_limit';
  end if;

  return new;
end;
$$;

create trigger listings_check_captain
  before insert on public.listings
  for each row execute function public.check_listing_captain();
