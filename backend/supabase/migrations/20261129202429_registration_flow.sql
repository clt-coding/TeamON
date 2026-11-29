-- =============================================================================
-- Email-first sign-up
--
-- 1. The user enters an email and gets a one-time code (otp_codes, purpose AUTH).
-- 2. After the code is verified, the account is created right away with a
--    verified email but no username yet (registration_completed_at IS NULL).
-- 3. The registration form (username + password) completes the account.
--    Until then, every sign-in sends the user back to the registration form.
-- =============================================================================

alter table public.users
  alter column username drop not null,
  add column registration_completed_at timestamptz;

-- Accounts created before this migration always had a username: mark them complete.
update public.users
set registration_completed_at = created_at
where registration_completed_at is null;

alter table public.users
  add constraint users_registration_complete
  check (registration_completed_at is null or username is not null);

comment on column public.users.username is
  'NULL until the registration form is submitted.';
comment on column public.users.registration_completed_at is
  'Set when the registration form (username + password) is submitted. NULL = email verified, sign-up not finished.';

-- Rate limiting: how many codes one IP address requested recently.
create index otp_codes_ip_created_idx
  on public.otp_codes (ip_address, created_at desc)
  where ip_address is not null;
