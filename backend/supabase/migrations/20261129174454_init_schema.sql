-- =============================================================================
-- TeamON: initial schema
--
-- Auth:   email OTP, passkeys (WebAuthn) and an optional password.
--         Passwords are stored only as argon2id/bcrypt hashes.
-- Domain: users -> player_profiles (1:1)
--         users -> listings -> applications -> chat_messages
--
-- Notes
-- * The Go API connects as the database owner (bypasses RLS). RLS is enabled
--   on every table with NO policies, so Supabase's public Data API
--   (anon / authenticated keys) cannot read or write anything directly.
-- * Discord tags are private until an application is ACCEPTED. The API must
--   enforce this; never return player_profiles.discord_tag unconditionally.
-- * Emails are always stored lowercased (enforced by a CHECK).
-- * Secrets (passwords, OTP codes, session tokens) are stored only as hashes.
-- =============================================================================


-- -----------------------------------------------------------------------------
-- Enums
-- -----------------------------------------------------------------------------

create type public.user_role as enum ('PLAYER', 'ADMIN');

-- Declared in ascending order, so enum comparison (<, >, BETWEEN) works for ranges.
create type public.lol_rank as enum (
  'IRON', 'BRONZE', 'SILVER', 'GOLD', 'PLATINUM', 'EMERALD',
  'DIAMOND', 'MASTER', 'GRANDMASTER', 'CHALLENGER'
);

create type public.lol_position  as enum ('TOP', 'JUNGLE', 'MID', 'BOT', 'SUPPORT');
create type public.lol_game_mode as enum ('SOLO_DUO', 'FLEX', 'RANKED_5V5', 'DRAFT', 'ARAM', 'ARENA', 'CLASSIC');

create type public.gender_type as enum ('FEMALE', 'MALE', 'OTHER', 'UNSPECIFIED');
create type public.voice_pref  as enum ('VOICE', 'TEXT_ONLY', 'ANY');
create type public.play_style  as enum ('TOURNAMENT', 'RANKED_DUO', 'TRYHARD', 'CASUAL');

create type public.auth_method   as enum ('PASSKEY', 'EMAIL_OTP', 'PASSWORD');
-- AUTH:           sign in / sign up with an email code (also proves the email).
-- VERIFY_EMAIL:   verify an email that was added without a code
--                 (e.g. after signing up with a password).
-- CHANGE_EMAIL:   confirm a new email address (sent to the NEW address).
-- ADD_PASSKEY:    step-up check before registering another passkey.
-- RESET_PASSWORD: "forgot password" code; also used to set a first password.
create type public.otp_purpose   as enum ('AUTH', 'VERIFY_EMAIL', 'CHANGE_EMAIL', 'ADD_PASSKEY', 'RESET_PASSWORD');
create type public.ceremony_type as enum ('REGISTRATION', 'AUTHENTICATION');

create type public.listing_type       as enum ('DUO', 'TEAM', 'TOURNAMENT');
create type public.commitment_type    as enum ('ONE_DAY', 'PERMANENT');
create type public.listing_status     as enum ('ACTIVE', 'CLOSED');
create type public.application_status as enum ('PENDING', 'ACCEPTED', 'REJECTED', 'WITHDRAWN');


-- -----------------------------------------------------------------------------
-- Helpers
-- -----------------------------------------------------------------------------

create function public.set_updated_at()
returns trigger
language plpgsql
set search_path = ''
as $$
begin
  new.updated_at := now();
  return new;
end;
$$;


-- -----------------------------------------------------------------------------
-- users
-- -----------------------------------------------------------------------------

create table public.users (
  id                    uuid         primary key default gen_random_uuid(),
  username              varchar(32)  not null,
  email                 varchar(254) not null,
  role                  public.user_role not null default 'PLAYER',
  email_verified_at     timestamptz,
  password_hash         varchar(255),
  password_changed_at   timestamptz,
  failed_login_attempts smallint     not null default 0,
  locked_until          timestamptz,
  last_login_at         timestamptz,
  created_at            timestamptz  not null default now(),
  updated_at            timestamptz  not null default now(),

  constraint users_username_format check (username ~ '^[A-Za-z0-9_.-]{3,32}$'),
  constraint users_email_lowercase check (email = lower(email)),
  constraint users_email_format    check (email ~ '^[^@\s]+@[^@\s]+\.[^@\s]+$'),
  -- Only real password hashes in PHC / modular crypt format: argon2id or bcrypt.
  constraint users_password_hash_format check (password_hash ~ '^\$(argon2id\$v=\d+\$m=\d+,t=\d+,p=\d+\$|2[aby]\$\d{2}\$)'),
  constraint users_password_changed_at  check ((password_hash is null) = (password_changed_at is null)),
  constraint users_failed_login_attempts check (failed_login_attempts >= 0)
);

-- Usernames are unique regardless of case ("Nyxie" and "nyxie" clash).
create unique index users_username_key on public.users (lower(username));
create unique index users_email_key    on public.users (email);

create trigger users_set_updated_at
  before update on public.users
  for each row execute function public.set_updated_at();

comment on table  public.users is 'Accounts. Sign-in by email OTP, passkey or (optionally) password.';
comment on column public.users.id is 'Also used as the WebAuthn user handle (16 bytes, no personal data).';
comment on column public.users.email_verified_at is 'Set when the user first proves the email (AUTH, VERIFY_EMAIL or RESET_PASSWORD code).';
comment on column public.users.password_hash is 'argon2id (preferred) or bcrypt hash, with its parameters. NULL = no password set (OTP / passkey only).';
comment on column public.users.password_changed_at is 'When the password was last set. Revoke other sessions when it changes.';
comment on column public.users.failed_login_attempts is 'Failed password attempts since the last success; reset to 0 on success.';
comment on column public.users.locked_until is 'Password sign-in is refused until this time (set after too many failed attempts).';


-- -----------------------------------------------------------------------------
-- passkey_credentials (WebAuthn)
-- -----------------------------------------------------------------------------

create table public.passkey_credentials (
  id               bytea        primary key,
  user_id          uuid         not null references public.users (id) on delete cascade,
  public_key       bytea        not null,
  attestation_type varchar(50)  not null default 'none',
  transports       text[]       not null default '{}',
  sign_count       bigint       not null default 0,
  aaguid           bytea,
  backup_eligible  boolean      not null default false,
  backup_state     boolean      not null default false,
  clone_warning    boolean      not null default false,
  device_name      varchar(100),
  created_at       timestamptz  not null default now(),
  last_used_at     timestamptz,

  constraint passkey_credentials_id_length     check (octet_length(id) between 16 and 1023),
  constraint passkey_credentials_sign_count    check (sign_count >= 0),
  constraint passkey_credentials_aaguid_length check (aaguid is null or octet_length(aaguid) = 16)
);

create index passkey_credentials_user_id_idx on public.passkey_credentials (user_id);

comment on table  public.passkey_credentials is 'Registered WebAuthn credentials (passkeys).';
comment on column public.passkey_credentials.id is 'Credential ID from the authenticator (raw bytes).';
comment on column public.passkey_credentials.backup_eligible is 'BE flag: the credential can be synced (e.g. iCloud Keychain). Must not change after registration.';
comment on column public.passkey_credentials.backup_state is 'BS flag: the credential is currently backed up. Updated on every sign-in.';
comment on column public.passkey_credentials.clone_warning is 'Set when sign_count went backwards (possible cloned authenticator).';


-- -----------------------------------------------------------------------------
-- otp_codes (email one-time codes)
-- -----------------------------------------------------------------------------

create table public.otp_codes (
  id          uuid         primary key default gen_random_uuid(),
  email       varchar(254) not null,
  user_id     uuid         references public.users (id) on delete cascade,
  code_hash   varchar(128) not null,
  purpose     public.otp_purpose not null,
  attempts    smallint     not null default 0,
  ip_address  inet,
  expires_at  timestamptz  not null,
  used_at     timestamptz,
  created_at  timestamptz  not null default now(),

  constraint otp_codes_email_lowercase check (email = lower(email)),
  constraint otp_codes_attempts        check (attempts between 0 and 10),
  constraint otp_codes_expiry          check (expires_at > created_at),
  -- Only AUTH can be requested before the account exists (sign-up).
  constraint otp_codes_user_required   check (purpose = 'AUTH' or user_id is not null)
);

-- Find the latest still-usable code for an email + purpose.
create index otp_codes_active_idx  on public.otp_codes (email, purpose, created_at desc) where used_at is null;
create index otp_codes_user_id_idx on public.otp_codes (user_id);
-- Cleanup job: delete where expires_at < now() - interval '1 day'.
create index otp_codes_expires_idx on public.otp_codes (expires_at);

comment on table  public.otp_codes is 'Email one-time codes. Only a hash of the code is stored.';
comment on column public.otp_codes.code_hash is 'HMAC-SHA256(server secret, code), hex. Never store the plain code.';
comment on column public.otp_codes.attempts is 'Failed guesses. The API rejects the code after the limit (e.g. 5).';
comment on column public.otp_codes.email is 'Address the code was sent to. For CHANGE_EMAIL this is the new address.';


-- -----------------------------------------------------------------------------
-- webauthn_ceremonies (short-lived challenge state)
-- -----------------------------------------------------------------------------

create table public.webauthn_ceremonies (
  id            uuid         primary key default gen_random_uuid(),
  user_id       uuid         references public.users (id) on delete cascade,
  challenge     varchar(255) not null,
  ceremony_type public.ceremony_type not null,
  session_data  jsonb        not null,
  expires_at    timestamptz  not null,
  created_at    timestamptz  not null default now(),

  constraint webauthn_ceremonies_challenge_key unique (challenge),
  constraint webauthn_ceremonies_expiry        check (expires_at > created_at),
  -- Registration is always for a known user. Authentication may be
  -- discoverable (passkey picks the account), so user_id can be null.
  constraint webauthn_ceremonies_user_required check (ceremony_type = 'AUTHENTICATION' or user_id is not null)
);

create index webauthn_ceremonies_user_id_idx on public.webauthn_ceremonies (user_id);
create index webauthn_ceremonies_expires_idx on public.webauthn_ceremonies (expires_at);

comment on table public.webauthn_ceremonies is 'Pending WebAuthn registration/login. Delete the row when it is used (single use).';


-- -----------------------------------------------------------------------------
-- sessions (refresh tokens)
-- -----------------------------------------------------------------------------

create table public.sessions (
  id           uuid         primary key default gen_random_uuid(),
  token_hash   varchar(128) not null,
  user_id      uuid         not null references public.users (id) on delete cascade,
  auth_method  public.auth_method not null,
  user_agent   varchar(512),
  ip_address   inet,
  expires_at   timestamptz  not null,
  last_used_at timestamptz,
  revoked_at   timestamptz,
  created_at   timestamptz  not null default now(),

  constraint sessions_token_hash_key unique (token_hash),
  constraint sessions_expiry         check (expires_at > created_at)
);

create index sessions_user_id_idx on public.sessions (user_id) where revoked_at is null;
create index sessions_expires_idx on public.sessions (expires_at);

comment on table  public.sessions is 'Signed-in devices. One row per refresh token; access tokens are short-lived JWTs.';
comment on column public.sessions.token_hash is 'SHA-256 of the refresh token, hex. Rotate on every refresh.';
comment on column public.sessions.revoked_at is 'Set on sign-out or when a reused (stolen) refresh token is detected.';


-- -----------------------------------------------------------------------------
-- player_profiles
-- -----------------------------------------------------------------------------

create table public.player_profiles (
  user_id               uuid        primary key references public.users (id) on delete cascade,
  discord_tag           varchar(64),
  riot_id               varchar(64),
  country_code          char(2),
  avatar_url            text,
  rank_tier             public.lol_rank,
  rank_division         smallint,
  is_rank_verified      boolean     not null default false,
  preferred_roles       public.lol_position[] not null default '{}',
  languages             text[]      not null default '{}',
  gender                public.gender_type not null default 'UNSPECIFIED',
  age                   smallint,
  years_playing         smallint,
  voice_chat_pref       public.voice_pref  not null default 'ANY',
  play_style            public.play_style  not null default 'CASUAL',
  bio                   text,
  favorite_champions    text[]      not null default '{}',
  interests             text[]      not null default '{}',
  availability_schedule jsonb,
  looking_now           boolean     not null default false,
  created_at            timestamptz not null default now(),
  updated_at            timestamptz not null default now(),

  -- Riot ID: "GameName#TAG" (name 3-16 chars, tag 3-5 letters/digits).
  constraint player_profiles_riot_id_format  check (riot_id ~ '^[^#]{3,16}#[A-Za-z0-9]{3,5}$'),
  constraint player_profiles_discord_length  check (char_length(discord_tag) between 2 and 64),
  constraint player_profiles_country_format  check (country_code ~ '^[A-Z]{2}$'),
  -- IRON..DIAMOND have divisions I-IV (1-4); MASTER+ and unranked have none.
  constraint player_profiles_rank_division check (
    (rank_tier is null and rank_division is null)
    or (rank_tier >= 'MASTER' and rank_division is null)
    or (rank_tier < 'MASTER' and rank_division is not null and rank_division between 1 and 4)
  ),
  constraint player_profiles_age           check (age between 13 and 100),
  constraint player_profiles_years_playing check (years_playing between 0 and 30),
  constraint player_profiles_roles_count   check (cardinality(preferred_roles) <= 5),
  -- ISO 639-1 codes, uppercase: {PL,EN}
  constraint player_profiles_languages     check (array_to_string(languages, ',') ~ '^([A-Z]{2}(,|$))*$'),
  constraint player_profiles_bio_length    check (char_length(bio) <= 1000),
  constraint player_profiles_champs_count  check (cardinality(favorite_champions) <= 5),
  constraint player_profiles_interests     check (cardinality(interests) <= 10),
  constraint player_profiles_schedule      check (jsonb_typeof(availability_schedule) = 'object')
);

create index player_profiles_rank_idx      on public.player_profiles (rank_tier, rank_division);
create index player_profiles_roles_idx     on public.player_profiles using gin (preferred_roles);
create index player_profiles_languages_idx on public.player_profiles using gin (languages);
create index player_profiles_looking_idx   on public.player_profiles (updated_at desc) where looking_now;

create trigger player_profiles_set_updated_at
  before update on public.player_profiles
  for each row execute function public.set_updated_at();

comment on table  public.player_profiles is 'Public player profile (1:1 with users).';
comment on column public.player_profiles.discord_tag is 'PRIVATE. Reveal only to the other side of an ACCEPTED application.';
comment on column public.player_profiles.preferred_roles is 'Ordered: the first role is the main role.';
comment on column public.player_profiles.rank_division is '1 = I ... 4 = IV. Null for MASTER and above.';


-- -----------------------------------------------------------------------------
-- listings
-- -----------------------------------------------------------------------------

create table public.listings (
  id                 uuid         primary key default gen_random_uuid(),
  captain_id         uuid         not null references public.users (id) on delete cascade,
  listing_type       public.listing_type not null default 'DUO',
  title              varchar(120) not null,
  description        text         not null,
  needed_roles       public.lol_position[]  not null,
  slots              smallint     not null default 1,
  game_modes         public.lol_game_mode[] not null default '{}',
  min_rank           public.lol_rank,
  max_rank           public.lol_rank,
  required_languages text[]       not null default '{}',
  commitment_type    public.commitment_type not null,
  voice_required     boolean      not null default false,
  status             public.listing_status  not null default 'ACTIVE',
  closed_at          timestamptz,
  created_at         timestamptz  not null default now(),
  updated_at         timestamptz  not null default now(),

  constraint listings_title_length       check (char_length(btrim(title)) between 3 and 120),
  constraint listings_description_length check (char_length(description) <= 2000),
  constraint listings_roles_count        check (cardinality(needed_roles) between 1 and 5),
  constraint listings_slots              check (slots between 1 and 4),
  -- NULL on either side means "no limit".
  constraint listings_rank_range         check (min_rank is null or max_rank is null or min_rank <= max_rank),
  constraint listings_languages          check (array_to_string(required_languages, ',') ~ '^([A-Z]{2}(,|$))*$'),
  constraint listings_closed_at          check ((status = 'CLOSED') = (closed_at is not null))
);

-- Dashboard: newest active listings first.
create index listings_active_created_idx on public.listings (created_at desc) where status = 'ACTIVE';
create index listings_captain_id_idx     on public.listings (captain_id, created_at desc);
create index listings_roles_idx          on public.listings using gin (needed_roles);
create index listings_game_modes_idx     on public.listings using gin (game_modes);
create index listings_languages_idx      on public.listings using gin (required_languages);

create trigger listings_set_updated_at
  before update on public.listings
  for each row execute function public.set_updated_at();

comment on table  public.listings is 'Listings: "looking for a duo / a support for a tournament".';
comment on column public.listings.captain_id is 'Owner of the listing; accepts or rejects applications.';
comment on column public.listings.slots is 'How many players the captain is looking for.';


-- -----------------------------------------------------------------------------
-- applications
-- -----------------------------------------------------------------------------

create table public.applications (
  id           uuid        primary key default gen_random_uuid(),
  listing_id   uuid        not null references public.listings (id) on delete cascade,
  applicant_id uuid        not null references public.users (id)  on delete cascade,
  initial_note text,
  status       public.application_status not null default 'PENDING',
  responded_at timestamptz,
  created_at   timestamptz not null default now(),
  updated_at   timestamptz not null default now(),

  constraint applications_note_length  check (char_length(initial_note) <= 500),
  constraint applications_responded_at check ((status = 'PENDING') = (responded_at is null))
);

-- One open application per player per listing (can re-apply after REJECTED/WITHDRAWN).
create unique index applications_open_key
  on public.applications (listing_id, applicant_id)
  where status in ('PENDING', 'ACCEPTED');
create index applications_listing_status_idx on public.applications (listing_id, status);
create index applications_applicant_idx    on public.applications (applicant_id, created_at desc);

create trigger applications_set_updated_at
  before update on public.applications
  for each row execute function public.set_updated_at();

-- A captain cannot apply to their own listing.
create function public.check_application_not_own_listing()
returns trigger
language plpgsql
set search_path = ''
as $$
begin
  if exists (
    select 1 from public.listings l
    where l.id = new.listing_id and l.captain_id = new.applicant_id
  ) then
    raise exception 'cannot apply to your own listing'
      using errcode = 'check_violation', constraint = 'applications_not_own_listing';
  end if;
  return new;
end;
$$;

create trigger applications_not_own_listing
  before insert or update of listing_id, applicant_id on public.applications
  for each row execute function public.check_application_not_own_listing();

comment on table  public.applications is 'A player applying to a listing. ACCEPTED reveals Discord tags to both sides.';
comment on column public.applications.responded_at is 'When the status left PENDING (accepted, rejected or withdrawn).';


-- -----------------------------------------------------------------------------
-- chat_messages
-- -----------------------------------------------------------------------------

create table public.chat_messages (
  id             uuid        primary key default gen_random_uuid(),
  application_id uuid        not null references public.applications (id) on delete cascade,
  sender_id      uuid        not null references public.users (id)        on delete cascade,
  content        text        not null,
  read_at        timestamptz,
  created_at     timestamptz not null default now(),

  constraint chat_messages_content_length check (char_length(btrim(content)) between 1 and 2000)
);

create index chat_messages_thread_idx on public.chat_messages (application_id, created_at);
create index chat_messages_sender_idx on public.chat_messages (sender_id);

-- Only the applicant and the listing's captain can write in an application's chat.
create function public.check_chat_sender()
returns trigger
language plpgsql
set search_path = ''
as $$
begin
  if not exists (
    select 1
    from public.applications a
    join public.listings l on l.id = a.listing_id
    where a.id = new.application_id
      and new.sender_id in (a.applicant_id, l.captain_id)
  ) then
    raise exception 'sender is not part of this application'
      using errcode = 'check_violation', constraint = 'chat_messages_sender_is_participant';
  end if;
  return new;
end;
$$;

create trigger chat_messages_sender_is_participant
  before insert or update of application_id, sender_id on public.chat_messages
  for each row execute function public.check_chat_sender();

comment on table public.chat_messages is 'Messages between an applicant and the listing captain.';


-- -----------------------------------------------------------------------------
-- Row Level Security: block Supabase's public Data API.
-- The Go backend connects as the owner role and is not affected.
-- -----------------------------------------------------------------------------

alter table public.users               enable row level security;
alter table public.passkey_credentials enable row level security;
alter table public.otp_codes           enable row level security;
alter table public.webauthn_ceremonies enable row level security;
alter table public.sessions            enable row level security;
alter table public.player_profiles     enable row level security;
alter table public.listings            enable row level security;
alter table public.applications        enable row level security;
alter table public.chat_messages       enable row level security;
