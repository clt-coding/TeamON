-- Birth date instead of a fixed age, which got out of date every year. The
-- API calculates the age when it reads the row.
--
-- The age column is turned into birth_date in place (today minus the age, so
-- the day and month are approximate). Unlike an UPDATE, this doesn't run the
-- updated_at trigger: other players see that date.

alter table public.player_profiles
  drop constraint player_profiles_age;

alter table public.player_profiles
  alter column age type date using (current_date - make_interval(years => age::int))::date;

alter table public.player_profiles
  rename column age to birth_date;

-- At least 13 years old, so never in the future either. The upper limit (100)
-- is only in the API: a saved row must not become invalid as time passes.
alter table public.player_profiles
  add constraint player_profiles_birth_date
  check (birth_date <= current_date - interval '13 years');

comment on column public.player_profiles.birth_date is
  'PRIVATE: only the owner may see it. Others get the age calculated from it.';
