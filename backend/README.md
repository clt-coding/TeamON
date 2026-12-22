# TeamON backend

Go API (standard library `net/http`, Go 1.22+ routing).

## Running locally

```bash
cp .env.example .env.local   # then fill in the values
go install github.com/air-verse/air@latest
air                          # live reload, config in .air.toml
```

Without Air: `go run ./cmd/api`.

Config is read from `.env.local` / `.env` (if present) and from environment variables; real env vars take precedence.

## Database (Supabase / PostgreSQL)

The API connects through a `pgx` connection pool created in `internal/database/postgres.go` from `DATABASE_URL`. The server won't start if the database is unreachable.

Take the connection string from the Supabase dashboard (**Connect** button):

- **Session pooler** (port `5432`): recommended for this long-running server.
- **Transaction pooler** (port `6543`): also works; prepared statements are switched off automatically for this port.

Local database instead (needs Docker):

```bash
supabase start   # DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54322/postgres
```

### Schema

The first migration, `supabase/migrations/*_init_schema.sql`, creates:

- **Auth:** `users` (optional password, argon2id/bcrypt hash), `otp_codes` (email codes, hashed), `passkey_credentials` + `webauthn_ceremonies` (passkeys), `sessions` (refresh tokens, hashed)
- **Domain:** `player_profiles` (1:1 with users), `listings` → `applications` → `chat_messages`

`*_avatars_and_listing_rules.sql` adds `avatars` (one per user: the processed JPEG in `bytea`), drops the unused `player_profiles.avatar_url`, and a trigger on `listings`: the author needs a saved profile and may have at most 5 active listings (closed ones don't count).

`*_player_presence.sql` adds the player's status to `users`: `last_seen_at` (the last heartbeat), `is_idle` and `presence_status` (the status they picked).

`*_birth_date.sql` replaces the fixed `player_profiles.age` with `birth_date`. Existing profiles keep their age: their date is the day of the migration minus the age, so its day and month are approximate until the player corrects it.

RLS is enabled with no policies, so Supabase's public Data API can't touch the tables; only this API (connecting as the owner) can. `player_profiles.discord_tag` is private: return it only to the other side of an `ACCEPTED` application. `player_profiles.birth_date` is private too: return it only to its owner, and to others the age calculated from it.

### Migrations

Migrations live in `supabase/migrations/` and are managed with the Supabase CLI:

```bash
supabase migration new create_users   # creates supabase/migrations/<timestamp>_create_users.sql
supabase db reset                      # local: re-run all migrations + supabase/seed.sql
supabase link --project-ref <ref>      # once, to connect the remote project
supabase db push                       # apply new migrations to the remote project
```

**On merge to `main`, migrations are applied automatically** by `.github/workflows/backend-migrate.yml`, as the first step of every backend deploy ([Deploy](#deploy-google-cloud-run)), so the schema is updated before the new API goes live. It first checks them on a clean Postgres 17, then runs `supabase db push` against the Supabase project (a no-op when there's nothing new). One-time setup in GitHub (Settings → Secrets and variables → Actions):

| Name                    | Kind     | Where to get it                                         |
| ----------------------- | -------- | ------------------------------------------------------- |
| `SUPABASE_ACCESS_TOKEN` | secret   | Supabase dashboard → Account → Access Tokens            |
| `SUPABASE_DB_PASSWORD`  | secret   | the project's database password                         |
| `SUPABASE_PROJECT_ID`   | variable | the project ref: `supabase.com/dashboard/project/<ref>` |

Recommended: Settings → Environments → `production` → **Required reviewers**, so each migration (and so each deploy) waits for an approval. The workflow can also be run by hand (Actions → Backend migrate → Run workflow).

Never edit a migration that is already on `main`: it has been applied and won't run again. Add a new one instead.

## Endpoints

| Method | Path                          | Auth           | Description                                                |
| ------ | ----------------------------- | -------------- | ---------------------------------------------------------- |
| GET    | `/api/v1/health`              | –              | health check (API + database ping)                         |
| POST   | `/api/v1/auth/email/start`    | –              | `{email, language?}` → sends a 6-digit code; `202`         |
| POST   | `/api/v1/auth/email/verify`   | –              | `{email, code}` → signs in (creates the account if new)    |
| POST   | `/api/v1/auth/login`          | –              | `{email, password}` → signs in with a password             |
| POST   | `/api/v1/auth/register`       | access token   | `{username, password, passwordConfirm, birthDate?}` → finishes sign-up |
| POST   | `/api/v1/auth/refresh`        | refresh cookie | new access token + rotated refresh cookie                  |
| POST   | `/api/v1/auth/logout`         | refresh cookie | ends the session, clears the cookie; `204`                 |
| GET    | `/api/v1/me`                  | access token   | the signed-in user                                         |
| DELETE | `/api/v1/me`                  | access token   | deletes the account and all its data; `204`; see below     |
| POST   | `/api/v1/me/heartbeat`        | access token\* | `{idle}` → keeps the player online; see below              |
| PUT    | `/api/v1/me/status`           | access token\* | `{status}` → saves the status the player picked            |
| GET    | `/api/v1/me/profile`          | access token\* | the signed-in player's profile (with Discord and birth date); see below |
| PUT    | `/api/v1/me/profile`          | access token\* | saves the signed-in player's profile; see below            |
| GET    | `/api/v1/players/{username}`  | access token\* | another player's public profile (without Discord and birth date) |
| PUT    | `/api/v1/me/avatar`           | access token\* | uploads an avatar with a crop (multipart); see below       |
| DELETE | `/api/v1/me/avatar`           | access token\* | removes the avatar; `204`                                  |
| GET    | `/api/v1/avatars/{id}`        | –              | an avatar image (JPEG), for `<img src>`                    |
| GET    | `/api/v1/listings`            | access token\* | active listings: filters and pages; see below              |
| POST   | `/api/v1/listings`            | access token\* | posts a listing; `201`                                     |
| GET    | `/api/v1/listings/{id}`       | access token\* | one listing, active or closed                              |
| PUT    | `/api/v1/listings/{id}`       | access token\* | replaces the author's active listing                       |
| PATCH  | `/api/v1/listings/{id}`       | access token\* | changes only the given fields of the author's listing      |
| POST   | `/api/v1/listings/{id}/close` | access token\* | closes the author's listing                                |
| DELETE | `/api/v1/listings/{id}`       | access token\* | deletes a listing (author or admin); `204`; see below      |
| GET    | `/api/v1/me/listings`         | access token\* | the signed-in player's own listings, active and closed     |
| POST   | `/api/v1/listings/{id}/applications` | access token\* | `{note?}` → applies to an active listing; `201`; see below |
| POST   | `/api/v1/applications/{id}/withdraw` | access token\* | withdraws the player's own pending application; see below |
| GET    | `/api/v1/me/applications`            | access token\* | the player's own applications with their listings          |
| GET    | `/api/v1/listings/{id}/applications` | access token\* | applications to the author's listing; see below            |
| PATCH  | `/api/v1/applications/{id}/decision` | access token\* | `{status}` → the captain accepts or rejects; see below      |
| GET    | `/api/v1/applications/{id}/contact`  | access token\* | the other side's Discord after acceptance; see below       |

\* Also needs a finished registration, otherwise `403 registration_incomplete`.

### Sign-in / sign-up flow (email first)

1. `email/start` sends a code (valid 10 min). The response is the same whether or not the account exists.
2. `email/verify` checks it (5 tries per code). A new email gets an account right away, with a verified email and no username. Response: `{accessToken, accessTokenExpiresAt, user}` plus the refresh token in an httpOnly cookie (`teamon_refresh`, path `/api/v1/auth`).
3. If `user.registrationComplete` is `false`, show the registration form and send it to `auth/register` with `Authorization: Bearer <accessToken>`. It returns a new access token marked as registered. An unfinished sign-up is picked up again at the next sign-in.

   The form may also send `birthDate` (`"YYYY-MM-DD"`, same rules as in the [profile](#profiles)). A wrong date or someone under 13 gets `400 invalid_field` with `field: "birthDate"`, and the sign-up isn't finished. A valid one starts the player's profile, so `GET /api/v1/me/profile` is then no longer `null`. The other profile fields are sent with `PUT /api/v1/me/profile` right after; it replaces every field, so send `birthDate` there again.
4. Access tokens last 15 min (`JWT_ACCESS_TTL`); get a new one from `auth/refresh` (send cookies: `credentials: "include"`). Every request also checks in the database that the token's session is still there, so after a logout or an account deletion the access token stops working at once (`401 invalid_token`), not only when it expires.

**Password sign-in** (`auth/login`) works once the registration form has set a password, and returns the same response and cookie as `email/verify`. An unknown email, an account without a password and a wrong password all return `401 invalid_credentials` and take the same time, so the endpoint doesn't reveal which emails have accounts. After 5 wrong passwords, password sign-in is locked for 15 minutes (`429 account_locked`); signing in with an email code still works and lifts the lock, so the UI can offer "sign in with a code instead".

Endpoints that need a fully registered user must use `middleware.RequireRegistration` (it returns `403 registration_incomplete`).

Limits: one code per minute and 5 per hour per email, 20 per hour per IP (`TRUST_PROXY=true` behind a proxy). If the email can't be sent (e.g. Resend is down or rejects the address), the API returns `503 email_not_sent`, logs the provider's answer, and the failed attempt doesn't count towards the limits, so the user can retry right away. Errors look like `{"error": "invalid or expired code", "code": "invalid_code"}`; the frontend should branch on `code`. A validation error of one field also names it: `{"error": "…", "code": "invalid_field", "field": "riotId"}`. The `error` messages of `4xx` responses are written for players and may be shown as they are; a `500` never says what went wrong (the server log does).

### Deleting an account

**`DELETE /api/v1/me`** (no body) deletes the signed-in user's account for good and clears the refresh cookie: `204`. It works for an unfinished sign-up too. The frontend should ask for a confirmation first: there is no way back.

Everything that belongs to the user is deleted with it: the profile with the Discord tag, the avatar, every session (they are signed out on all devices), passkeys, listings with the applications to them, the user's own applications, their chats, and the sign-in codes sent to their email. The email and the username are free again: signing in with that email later creates a new, empty account.

The tables do it themselves: every foreign key to `users` is `on delete cascade` (a new table with users' data must have it too; `TestUserDeleteRemovesEverything` checks them all). Only sign-in codes are linked just by email, so `UserRepository.Delete` removes them in the same statement.

### Player status

Works like on Discord. The player picks a status, and others see the one worked out from it (`status` in profiles and in the `author` of listings):

| Picked (`presenceStatus`)     | Others see (`status`)                        |
| ----------------------------- | -------------------------------------------- |
| `ONLINE` (default)            | `ONLINE`, or `AWAY` while the player is idle |
| `AWAY`                        | `AWAY`                                       |
| `DND` (do not disturb)        | `DND`                                        |
| `INVISIBLE`                   | `OFFLINE`                                    |
| any, no heartbeat for 2.5 min | `OFFLINE`                                    |

**`POST /api/v1/me/heartbeat`** `{"idle": false}` says the app is open. The frontend sends it about every minute, and right when the player becomes idle (no activity for 5 minutes) or active again. Without one for 2.5 minutes (a lost or late one is fine) the player is `OFFLINE`; nothing runs on a timer, the API works it out when it reads a profile.

**`PUT /api/v1/me/status`** `{"status": "DND"}` saves the picked status: `ONLINE`, `AWAY`, `DND` or `INVISIBLE`, anything else is `400 invalid_field`. It stays until the player changes it, also after signing in again.

Both answer `200` with the player's own status, so the first heartbeat after starting the app also tells which one to select in the menu:

```json
{ "status": "OFFLINE", "presenceStatus": "INVISIBLE" }
```

Logging out shows the player offline at once (if they are signed in on another device too, its next heartbeat shows them online again). `presenceStatus` is private: only the player gets it, otherwise others could tell `INVISIBLE` from really offline.

### Profiles

All three endpoints need a finished registration (otherwise `403 {"code":"registration_incomplete"}`); no or an invalid token: `401`.

**`GET /api/v1/me/profile`** is always `200`. The body is `{"profile": {...}}`, or **`{"profile": null}` when the player has never saved a profile**: the frontend should then show an empty profile form.

```json
{
  "profile": {
    "userId": "5f0c…",
    "username": "nyxie",
    "riotId": "Nyx#EUW",
    "countryCode": "PL",
    "rank": "GOLD",
    "rankDivision": 2,
    "positions": ["MID", "TOP"],
    "languages": ["PL", "EN"],
    "gender": "UNSPECIFIED",
    "age": 21,
    "yearsPlaying": 3,
    "voiceChat": "ANY",
    "playStyle": "CASUAL",
    "lookingNow": false,
    "bio": null,
    "favoriteChampions": [],
    "interests": [],
    "avatarUrl": "/api/v1/avatars/6e2b0c4a-…",
    "status": "ONLINE",
    "createdAt": "2026-12-09T14:00:00Z",
    "updatedAt": "2026-12-09T14:00:00Z",
    "discord": "nyxie",
    "birthDate": "2005-03-14",
    "presenceStatus": "ONLINE"
  }
}
```

Lists are always `[]`, never `null`. Optional fields (`discord`, `riotId`, `countryCode`, `rank`, `rankDivision`, `birthDate`, `age`, `yearsPlaying`, `bio`, `avatarUrl`) can be `null`. `avatarUrl` is the path of the avatar image on the API (see Avatars); it's changed only by the avatar endpoints, `PUT` ignores it. `positions` is ordered: the first one is the main role. `status` is what others see and `presenceStatus` what the player picked (see [Player status](#player-status)); `PUT` ignores both. `age` is calculated from `birthDate` on every read (`null` without one), so `PUT` ignores it too. `discord`, `birthDate` and `presenceStatus` are returned only here, because it's the owner's own profile.

**`PUT /api/v1/me/profile`** saves the profile (the first save creates it) and returns it as saved, in the same shape as `GET`, with `200`. It **replaces every field**, so send the whole form: a missing field is saved as empty (`null` / `[]`) or as its default. Other fields (`userId`, `username`, `createdAt`…) are ignored, so a profile from `GET` can be edited and sent back.

```json
{
  "discord": "nyxie",
  "riotId": "Nyx#EUW",
  "countryCode": "PL",
  "rank": "GOLD",
  "rankDivision": 2,
  "positions": ["MID", "TOP"],
  "languages": ["PL", "EN"],
  "gender": "UNSPECIFIED",
  "birthDate": "2005-03-14",
  "yearsPlaying": 3,
  "voiceChat": "ANY",
  "playStyle": "CASUAL",
  "lookingNow": true,
  "bio": "Gram wieczorami.",
  "favoriteChampions": ["Lux"],
  "interests": ["Anime"]
}
```

| Field               | Rules (the database checks the same ones)                                                                             |
| ------------------- | --------------------------------------------------------------------------------------------------------------------- |
| `discord`           | 2-64 characters, one line. Private: never in another player's view. Once saved it can be changed, not removed        |
| `riotId`            | `Name#TAG`: a name of 3-16 characters and a tag of 3-5 letters or digits                                              |
| `countryCode`       | ISO 3166-1 two letters, e.g. `PL`                                                                                     |
| `rank`              | `IRON`, `BRONZE`, `SILVER`, `GOLD`, `PLATINUM`, `EMERALD`, `DIAMOND`, `MASTER`, `GRANDMASTER`, `CHALLENGER` or `null` |
| `rankDivision`      | 1-4 (I-IV), required from `IRON` to `DIAMOND`; ignored for `MASTER` and above and without a rank                      |
| `positions`         | `TOP`, `JUNGLE`, `MID`, `BOT`, `SUPPORT`; the first one is the main role                                              |
| `languages`         | up to 10 ISO 639-1 codes, e.g. `PL`, `EN`                                                                             |
| `gender`            | `FEMALE`, `MALE`, `OTHER` or `UNSPECIFIED` (default)                                                                  |
| `birthDate`         | `YYYY-MM-DD`, 13-100 years old. Private: others see only `age`. The database checks only the lower limit              |
| `yearsPlaying`      | 0-30                                                                                                                  |
| `voiceChat`         | `VOICE`, `TEXT_ONLY` or `ANY` (default)                                                                               |
| `playStyle`         | `TOURNAMENT`, `RANKED_DUO`, `TRYHARD` or `CASUAL` (default)                                                           |
| `lookingNow`        | "looking for someone to play with now", `false` by default                                                            |
| `bio`               | up to 1000 characters, line breaks allowed                                                                            |
| `favoriteChampions` | up to 5, each up to 32 characters                                                                                     |
| `interests`         | up to 10, each up to 32 characters                                                                                    |

The API also cleans the input: strings are trimmed and an empty one is saved as `null`, codes and enum values are uppercased (`"pl"` → `"PL"`), and duplicates are removed from lists. The first invalid field returns `400` with its name, so the form can show the message next to it:

```json
{ "error": "you must be at least 13 years old", "code": "invalid_field", "field": "birthDate" }
```

A body that isn't JSON, or a field of the wrong type (e.g. `"birthDate": 2005`), returns `400 invalid_json`.

**`GET /api/v1/players/{username}`** returns another player's public profile, found by username in any case (`Nyxie` = `nyxie`): `{"profile": {...}}` with the same fields as above **except `discord`, `birthDate` and `presenceStatus`**. `404 not_found` when there is no such player or they haven't saved a profile yet. The Discord tag is shared only with the other side of an accepted application (`GET /api/v1/applications/{id}/contact`).

A saved Discord username can be changed but not removed: `PUT /api/v1/me/profile` without it (or with `""`) then returns `400 invalid_field` with `field: "discord"`. Posting a listing and applying both need it, and the other side of an accepted application must be able to reach the player.

### Avatars

**`PUT /api/v1/me/avatar`** takes `multipart/form-data`:

| Field                       | Value                                                                                                                                                                                                                                                                                                                       |
| --------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `image`                     | the file: JPEG, PNG, WebP or GIF (its first frame), at most 10 MB and 25 megapixels                                                                                                                                                                                                                                         |
| `x`, `y`, `width`, `height` | optional, all four or none: the square to keep, in pixels of the image as the browser shows it (`naturalWidth` × `naturalHeight`, phone photos already upright), i.e. what crop components return (react-easy-crop: `croppedAreaPixels`). At least 64×64; fractions are rounded; the sides may differ by 1% (at least 2 px) |

Without a crop the largest centered square is kept. The server turns the photo upright (EXIF orientation), cuts out the square, scales it to 512×512 and stores a new JPEG, so nothing else of the uploaded file is kept (no EXIF, no GPS position). Transparent pixels become white. The response is `200 {"avatarUrl": "/api/v1/avatars/<id>"}`, and the profile's `avatarUrl` is the same from now on.

Errors: `413 image_too_large`; `415 unsupported_image` (e.g. HEIC: browsers usually convert iPhone photos to JPEG when they're picked with `<input type="file" accept="image/*">`); `400 invalid_field` with `field` = `image` (no file, not multipart), `crop` (not a square inside the image, under 64 px, only some of the four fields) or `x` / `y` / `width` / `height` (not a number).

**`GET /api/v1/avatars/{id}`** needs no token, so it works in `<img src>` (the ids are random UUIDs, known only from profiles). Every upload gets a new id, so an image never changes: it's cached for a year (`Cache-Control: immutable`, `ETag`). The old URL returns `404` after a new upload or after **`DELETE /api/v1/me/avatar`** (`204`, also without an avatar).

Decoding a 25-megapixel image takes up to ~200 MB of the 512 MiB the API has on Cloud Run, so each instance processes one upload at a time (others wait). Uploads get 2 minutes instead of the usual 15 s, for slow mobile connections.

### Listings

A listing (`{"listing": {...}}` from `GET`, `POST`, `PUT` and `close`):

```json
{
  "listing": {
    "id": "9d1c…",
    "type": "TEAM",
    "title": "Szukamy supporta na Clash",
    "description": "Gramy w weekendy.",
    "roles": ["SUPPORT"],
    "slots": 1,
    "gameModes": ["RANKED_5V5"],
    "minRank": "GOLD",
    "maxRank": null,
    "languages": ["PL"],
    "commitment": "ONE_DAY",
    "voiceRequired": true,
    "status": "ACTIVE",
    "closedAt": null,
    "createdAt": "2026-12-09T14:00:00Z",
    "updatedAt": "2026-12-09T14:00:00Z",
    "author": { "userId": "5f0c…", "username": "nyxie", "rank": "GOLD", "avatarUrl": null, "…": "…" }
  }
}
```

`author` is the author's public profile, the same as `GET /players/{username}`: **never the Discord tag**. The listing's `status` is `ACTIVE` or `CLOSED`; the player's is `author.status`.

**`POST /api/v1/listings`** (`201`) and **`PUT /api/v1/listings/{id}`** (`200`) take these fields; `PUT` replaces every one of them, like the profile. Other fields are ignored.

| Field                | Rules                                                                               |
| -------------------- | ----------------------------------------------------------------------------------- |
| `type`               | `DUO` (default), `TEAM` or `TOURNAMENT`                                             |
| `title`              | 3-120 characters, one line                                                          |
| `description`        | up to 2000 characters, line breaks allowed; `""` by default                         |
| `roles`              | the roles looked for: at least one of `TOP`, `JUNGLE`, `MID`, `BOT`, `SUPPORT`      |
| `slots`              | how many players: 1-4, `1` by default; always 1 for a `DUO`                         |
| `gameModes`          | `SOLO_DUO`, `FLEX`, `RANKED_5V5`, `DRAFT`, `ARAM`, `ARENA`, `CLASSIC`; may be empty |
| `minRank`, `maxRank` | the ranks wanted, as in profiles; `null` = no limit; `minRank` not above `maxRank`  |
| `languages`          | up to 10 ISO 639-1 codes players must speak                                         |
| `commitment`         | required: `ONE_DAY` (just for today) or `PERMANENT` (a steady duo / team)           |
| `voiceRequired`      | `false` by default                                                                  |

Input is cleaned like the profile's, and an invalid field returns `400 invalid_field` with its name. Posting needs a saved profile (`409 profile_required`) with a Discord username (`409 discord_required`), so accepted players can reach the captain, and fewer than 5 active listings (`409 too_many_listings`); the database checks the profile and the limit too, so parallel requests can't get around them.

**`PATCH /api/v1/listings/{id}`** (`200`) changes only the fields in the body; the others keep their values, and `{}` returns the listing unchanged. The fields and rules are the table's, checked on the listing as it will be after the change: e.g. changing `type` to `DUO` on a listing with 2 slots needs `"slots": 1` too. `null` is allowed only for `minRank` and `maxRank` (removes the limit). Fields that say who owns the listing or are set by the server (`id`, `author`, `authorId`, `captainId`, `ownerId`, `teamId`, `status`, `closedAt`, `createdAt`, `updatedAt`) return `400 invalid_field` "cannot be changed"; any other unknown field is `400` "unknown field", so a typo doesn't pass silently. A value of the wrong JSON type is also `400 invalid_field` with the field's name.

```json
{ "title": "Szukamy junglera na wieczór", "maxRank": null }
```

Only the author may change a listing: `PUT`, `PATCH` and **`POST /api/v1/listings/{id}/close`** return `403 not_owner` for someone else's. `PUT` and `PATCH` work only on an `ACTIVE` listing (`409 listing_closed`); closing a closed one returns it unchanged. An unknown id is `404 not_found`.

**`DELETE /api/v1/listings/{id}`** (no body) deletes a listing for good, active or closed: `204`. The author may delete it, and so may an admin (`users.role = 'ADMIN'`, shown as `role` in `GET /api/v1/me`); any other player gets `403 not_owner`. The role is read from the database on every request, so there is nothing in the token to refresh. An unknown or malformed id is `404 not_found`, also when it was deleted already. The database deletes the listing's applications and their chat messages with it (`applications.listing_id` and `chat_messages.application_id` are `on delete cascade`; `TestListingDeleteRemovesApplications` checks it). The frontend calls `deleteListing(id)` from `lib/api` and should ask for a confirmation first.

An admin is made by hand in the database (Supabase SQL editor): `update users set role = 'ADMIN' where username = '…';`.

**`GET /api/v1/listings`** returns active listings, newest first: `{"listings": [...], "nextCursor": "…"}`. For the next page send the same filters plus `cursor=<nextCursor>`; it's `null` on the last page. The cursor marks the last listing seen, so new listings posted meanwhile don't shift pages (no duplicates, no gaps). All filters are optional; lists are `a,b` or a repeated parameter (`roles=MID&roles=TOP`) and match any of their values:

| Parameter            | Matches                                                                            |
| -------------------- | ---------------------------------------------------------------------------------- |
| `type`               | `DUO`, `TEAM` or `TOURNAMENT`                                                      |
| `gameModes`          | listings for any of these modes                                                    |
| `roles`              | listings looking for any of these roles                                            |
| `minRank`, `maxRank` | the author's rank, inclusive (authors without a rank don't match)                  |
| `language`           | spoken by the author or required by the listing, e.g. `PL`                         |
| `voiceRequired`      | `true` or `false`                                                                  |
| `champions`          | any of the author's favorite champions, in any case (up to 10)                     |
| `q`                  | text in the title, the description or the author's username (up to 100 characters) |
| `author`             | the author's username                                                              |
| `sort`               | `NEWEST` (default) or `OLDEST`                                                     |
| `limit`              | 1-50, default 20                                                                   |
| `cursor`             | `nextCursor` of the previous page                                                  |

An invalid parameter returns `400 invalid_field` with its name in `field`. **`GET /api/v1/me/listings`** takes the same parameters (without `author`) plus `status` (`ACTIVE`, `CLOSED` or both, the default) and returns the player's own listings.

### Applications

**`POST /api/v1/listings/{id}/applications`** applies the signed-in player to a listing. The body is optional: `{"note": "…"}` (a message to the captain, up to 500 characters) or nothing at all. The answer is `201`:

```json
{ "application": { "id": "…", "listingId": "…", "applicantId": "…", "note": "Gram supportem", "status": "PENDING", "respondedAt": null, "createdAt": "2026-12-12T14:00:00Z" } }
```

| Status | `code`             | When                                                                     |
| ------ | ------------------ | ------------------------------------------------------------------------ |
| 400    | `invalid_field`    | `note` longer than 500 characters (`field: "note"`)                      |
| 403    | `own_listing`      | the player is the listing's author                                       |
| 404    | `not_found`        | unknown or malformed listing id                                          |
| 409    | `listing_closed`   | the listing is `CLOSED`                                                  |
| 409    | `discord_required` | no Discord username in the player's profile (`PUT /api/v1/me/profile`) |
| 409    | `already_applied`  | the player already has a `PENDING` or `ACCEPTED` application to it       |

After a `REJECTED` or `WITHDRAWN` application the player may apply again. The database checks the rules too, so two requests at once can't get around them: the unique index `applications_open_key` (one open application per player and listing), the trigger `applications_not_own_listing`, and the insert itself, which only inserts into an `ACTIVE` listing. The frontend calls `applyToListing(id, note?)` from `lib/api`. The applicant is always the signed-in player (from the access token), never a field of the body.

**`POST /api/v1/applications/{id}/withdraw`** (no body) withdraws the player's own `PENDING` application: `200` with the application, now `WITHDRAWN` with `respondedAt` set, so it no longer waits for the captain. Withdrawing a withdrawn application returns it unchanged. Errors: `404 not_found` (unknown or malformed id), `403 not_applicant` (someone else's application), `409 already_answered` (the captain has already accepted or rejected it: the answer stays). The update only changes a row that is still `PENDING`, so a captain's answer given a moment earlier is never overwritten. The frontend calls `withdrawApplication(id)` from `lib/api`.

**`GET /api/v1/me/applications`** lists the signed-in player's own applications, newest first, in every status (so the player sees how each one ended), each with its listing (the author's public profile, never Discord):

```json
{ "applications": [ { "id": "…", "listingId": "…", "applicantId": "…", "note": null, "status": "REJECTED", "respondedAt": "…", "createdAt": "…", "listing": { "id": "…", "title": "…", "status": "ACTIVE", "author": { … } } } ] }
```

**`GET /api/v1/listings/{id}/applications`** lists the applications to the signed-in player's own listing (active or closed), newest first, each with the applicant's public profile under `applicant`. The Discord tag is never included: it will be shared only after acceptance (#55). Another player's listing is `403 not_owner`, an unknown one `404 not_found`. Without a filter withdrawn applications are left out.

Both take an optional `status` filter: `PENDING`, `ACCEPTED`, `REJECTED`, `WITHDRAWN`, as `a,b` or repeated (`?status=PENDING` for the captain's incoming requests); an unknown value is `400 invalid_field` (`field: "status"`). The lists aren't paged: there are few applications per player and per listing. The frontend calls `listMyApplications({ status })` and `listListingApplications(listingId, { status })` from `lib/api`.

**`PATCH /api/v1/applications/{id}/decision`** `{"status": "ACCEPTED"}` or `{"status": "REJECTED"}` is the captain's answer to a `PENDING` application of their listing (active or closed): `200` with the application, its `respondedAt` set to the time of the decision. Errors: `400 invalid_field` (another status, `field: "status"`), `404 not_found`, `403 not_owner` (not the listing's author), `409 application_withdrawn` (the player withdrew it) and `409 already_answered` (a decision was already saved). The existing status always stays: the update only changes a row that is still `PENDING` and belongs to the captain's listing. The frontend calls `decideApplication(id, "ACCEPTED" | "REJECTED")`.

**`GET /api/v1/applications/{id}/contact`** shares Discord once an application is `ACCEPTED`: the captain gets the applicant's, the applicant gets the captain's, as saved in their profile (`player_profiles.discord_tag`):

```json
{ "contact": { "userId": "…", "username": "nyxie", "discord": "nyx_tag" } }
```

`discord` is `null` only for older accounts that posted before Discord was required. Anyone else gets `403 not_participant`; for any other status it is `403 not_accepted`; an unknown id is `404 not_found`. This is the only endpoint that returns another player's Discord. The frontend calls `getApplicationContact(id)`.

### Calling the API from the frontend (CORS)

The browser may call the API only from origins in `CORS_ALLOWED_ORIGINS`. In development it defaults to the Vite servers (`http://localhost:5173`, `:4173`), so nothing needs configuring locally. Requests must send cookies, or `refresh` / `logout` won't see the refresh token. The frontend's API client (`frontend/src/lib/api`, see [frontend/README.md](../frontend/README.md#calling-the-api)) already does this, and reads the API address from `VITE_API_URL`:

```ts
fetch(`${import.meta.env.VITE_API_URL}/api/v1/auth/refresh`, {
  method: "POST",
  credentials: "include",
});
```

In production, set `CORS_ALLOWED_ORIGINS` to the frontend's address. Where the frontend and API live decides `COOKIE_SAMESITE`:

| Frontend / API  | Example                                                 | `COOKIE_SAMESITE`                    |
| --------------- | ------------------------------------------------------- | ------------------------------------ |
| same site       | `teamon.games` + `api.teamon.games`                     | `lax` (default, safest)              |
| different sites | `teamon.<account>.workers.dev` + `teamon-api-….run.app` | `none` (forces `Secure`, HTTPS only) |

Some browsers (Safari, Firefox with strict tracking protection) block cross-site cookies even with `SameSite=None`, so a custom domain with the API on a subdomain is the most reliable setup.

In development without `RESEND_API_KEY`, the email (with the code) is printed in the server log instead of being sent. With Resend, `EMAIL_FROM` must use a domain verified in Resend (`onboarding@resend.dev` can only send to your own Resend account email).

## Tests

```bash
go test -race -cover ./...
```

Tests that need PostgreSQL (`internal/repository`, the whole-API tests in `cmd/api`, the database pool integration test) are skipped unless `TEST_DATABASE_URL` points to a database with the migrations applied. CI always runs them. Locally, with `supabase start` (applies migrations automatically):

```bash
TEST_DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54322/postgres go test -race -cover ./...
```

### Postman

`postman/` has a collection with tests for every endpoint (`TeamON.postman_collection.json`) and a local environment (`TeamON.local.postman_environment.json`). In Postman: **Import** both files, select the **TeamON local** environment (`baseUrl` = `http://localhost:8080/api/v1`), start the API (`air`), then run the folders in order:

1. **01 Health & validation**: validation errors, missing/invalid tokens, CORS. Runs on its own.
2. **02 Sign-up: request code**: sends a code to a new address. If the API has `RESEND_API_KEY` set (real emails), first put **your own address** in the environment variable **`testEmail`**: each run uses a `+` alias of it (`you+pm1795…@gmail.com`), which arrives in your normal inbox. Resend rejects `@example.com`, which the collection uses when `testEmail` is empty; that works only without `RESEND_API_KEY`.
3. Copy the code from the inbox (or, without `RESEND_API_KEY`, from the server log: `Twój kod TeamON: 123456`) into the environment variable **`otp_code`**.
4. **03 Sign-up: finish**: verify, registration (with its validation errors), `/me`, saving the profile (with a validation error), the public profile, the player's status, listings (create, search, update, patch with its validation errors, applications, their lists, decisions and contacts, close, delete), an avatar upload with a crop, refresh, logout, password login. The avatar requests send `postman/avatar.png`: in Postman set **Settings → General → Working directory** to `backend/postman` (or pick the file again in the request).
5. **04 Lockout** (optional): 5 wrong passwords, then checks the right one is refused. That account stays locked for 15 minutes.
6. **05 Delete account** (optional): signs in, deletes the account and checks that nothing works with it any more. Run it instead of 04: a locked account can't sign in with its password.

Each run creates a new account. Requesting codes is limited to 20 per hour per IP, so about 20 full runs per hour.

From the terminal (Postman's CLI, [newman](https://www.npmjs.com/package/newman)), with the code passed in for folder 03:

```bash
npx newman run postman/TeamON.postman_collection.json -e postman/TeamON.local.postman_environment.json --folder "01 Health & validation" --folder "02 Sign-up: request code" --export-environment /tmp/teamon-env.json
npx newman run postman/TeamON.postman_collection.json -e /tmp/teamon-env.json --env-var otp_code=123456 --working-dir postman --folder "03 Sign-up: finish (set otp_code first)" --folder "04 Lockout (optional)"
```

## Deploy (Google Cloud Run)

Every backend change merged to `main` is deployed by `.github/workflows/backend-deploy.yml`:

1. new migrations are applied (`backend-migrate.yml`);
2. `Dockerfile` is built (a static binary on distroless, ~20 MB) and pushed to Artifact Registry;
3. the image is deployed to the Cloud Run service `teamon-api` and `/api/v1/health` is checked.

The service scales to zero (min 0, max 2 instances), so it costs nothing while idle and fits in Cloud Run's free tier. The first request after a quiet period waits about a second for an instance to start. Secrets come from Secret Manager; the rest of the config is set by the workflow on every deploy, so the service always matches the workflow file.

Run the image locally:

```bash
docker build -t teamon-api .
docker run --rm -p 8080:8080 --env-file .env.local teamon-api
```

(`--env-file` takes the values literally: no quotes or inline `# comments` in that file.)

### One-time setup

Needs a Google Cloud project with billing enabled (Cloud Run requires it even within the free tier; set a budget alert in Billing → Budgets) and the [gcloud CLI](https://cloud.google.com/sdk/docs/install). Run in a terminal, adjusting the first lines:

```bash
PROJECT_ID=your-project-id          # gcloud projects list
REGION=europe-west1                 # supports custom domains, low price tier
GITHUB_REPO=clt-coding/TeamON

gcloud auth login
gcloud config set project "$PROJECT_ID"
PROJECT_NUMBER=$(gcloud projects describe "$PROJECT_ID" --format='value(projectNumber)')
RUNTIME_SA="teamon-api@$PROJECT_ID.iam.gserviceaccount.com"
DEPLOY_SA="github-deployer@$PROJECT_ID.iam.gserviceaccount.com"

# 1. APIs
gcloud services enable run.googleapis.com artifactregistry.googleapis.com \
  secretmanager.googleapis.com iamcredentials.googleapis.com sts.googleapis.com

# 2. Image repository, keeping only the 5 newest images (the free tier has 0.5 GB)
gcloud artifacts repositories create teamon --repository-format=docker --location="$REGION"
cat > cleanup-policy.json <<'EOF'
[
  {"name": "keep-newest", "action": {"type": "Keep"}, "mostRecentVersions": {"keepCount": 5}},
  {"name": "delete-rest", "action": {"type": "Delete"}, "condition": {"tagState": "any", "olderThan": "1d"}}
]
EOF
gcloud artifacts repositories set-cleanup-policies teamon --location="$REGION" \
  --policy=cleanup-policy.json --no-dry-run
rm cleanup-policy.json

# 3. Service accounts: one the API runs as, one GitHub Actions deploys as
gcloud iam service-accounts create teamon-api --display-name="TeamON API (Cloud Run)"
gcloud iam service-accounts create github-deployer --display-name="GitHub Actions deploy"
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member="serviceAccount:$DEPLOY_SA" --role=roles/run.admin
gcloud artifacts repositories add-iam-policy-binding teamon --location="$REGION" \
  --member="serviceAccount:$DEPLOY_SA" --role=roles/artifactregistry.writer
gcloud iam service-accounts add-iam-policy-binding "$RUNTIME_SA" \
  --member="serviceAccount:$DEPLOY_SA" --role=roles/iam.serviceAccountUser

# 4. Generated secrets (the database URL and Resend key are added below, by hand)
openssl rand -base64 48 | tr -d '\n' | gcloud secrets create teamon-jwt-secret --data-file=-
openssl rand -base64 48 | tr -d '\n' | gcloud secrets create teamon-otp-secret --data-file=-

# 5. Workload Identity Federation: only workflows on main of this repo may deploy
gcloud iam workload-identity-pools create github --location=global --display-name="GitHub Actions"
gcloud iam workload-identity-pools providers create-oidc teamon \
  --location=global --workload-identity-pool=github \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository,attribute.ref=assertion.ref" \
  --attribute-condition="assertion.repository == '$GITHUB_REPO' && assertion.ref == 'refs/heads/main'"
gcloud iam service-accounts add-iam-policy-binding "$DEPLOY_SA" --role=roles/iam.workloadIdentityUser \
  --member="principalSet://iam.googleapis.com/projects/$PROJECT_NUMBER/locations/global/workloadIdentityPools/github/attribute.repository/$GITHUB_REPO"

# 6. Values for GitHub
echo "GCP_PROJECT_ID=$PROJECT_ID"
echo "GCP_REGION=$REGION"
echo "GCP_WIF_PROVIDER=projects/$PROJECT_NUMBER/locations/global/workloadIdentityPools/github/providers/teamon"
echo "GCP_DEPLOY_SA=$DEPLOY_SA"
echo "GCP_RUNTIME_SA=$RUNTIME_SA"
```

Then the two secrets you paste in. Run these **one line at a time** (in the same terminal, so `$RUNTIME_SA` is still set; works in bash, e.g. Cloud Shell, and zsh). Each `read` waits for you to paste the value and press Enter; nothing is shown or saved in the shell history. Pasted together with the next line, `read` would take that line as the value.

```bash
gcloud secrets create teamon-database-url
gcloud secrets create teamon-resend-api-key
printf 'Supabase session pooler URL: '; read -rs DB_URL; echo
[ -n "$DB_URL" ] && printf '%s' "$DB_URL" | gcloud secrets versions add teamon-database-url --data-file=-
printf 'Resend API key: '; read -rs RESEND_KEY; echo
[ -n "$RESEND_KEY" ] && printf '%s' "$RESEND_KEY" | gcloud secrets versions add teamon-resend-api-key --data-file=-
unset DB_URL RESEND_KEY
```

`gcloud secrets create` only makes an empty secret; the value is its first version (`versions add`). "Secret … not found or has no versions" means the value step didn't run: repeat the `read` and `versions add` lines.

The database URL is the **session pooler** string from Supabase (project → **Connect** → Session pooler; port `5432`, works over IPv4, unlike the IPv6-only direct host), with `[YOUR-PASSWORD]` replaced by the database password (no brackets) and `?sslmode=require` added at the end:

```text
postgresql://postgres.<project-ref>:<password>@aws-0-<region>.pooler.supabase.com:5432/postgres?sslmode=require
```

If the password contains `@ : / ? # % [ ]`, URL-encode those characters (e.g. `@` → `%40`) or reset the password to letters and digits (Project Settings → Database).

Let the API read all four secrets:

```bash
for s in teamon-database-url teamon-resend-api-key teamon-jwt-secret teamon-otp-secret; do
  gcloud secrets add-iam-policy-binding "$s" \
    --member="serviceAccount:$RUNTIME_SA" --role=roles/secretmanager.secretAccessor
done
```

Check them without printing the values:

```bash
gcloud secrets list --format='value(name)'                                         # the four teamon-* names
gcloud secrets versions access latest --secret=teamon-database-url | cut -c1-14    # postgresql://p
gcloud secrets versions access latest --secret=teamon-resend-api-key | cut -c1-3   # re_
gcloud secrets versions access latest --secret=teamon-jwt-secret | wc -c           # 64
gcloud secrets versions access latest --secret=teamon-otp-secret | wc -c           # 64
```

To change a secret later, add a new version the same way; the API uses it from the next deploy:

```bash
printf 'New database URL: '; read -rs DB_URL; echo
[ -n "$DB_URL" ] && printf '%s' "$DB_URL" | gcloud secrets versions add teamon-database-url --data-file=-
unset DB_URL
```

Then in GitHub (Settings → Secrets and variables → Actions → **Variables**) add the five printed values and:

| Variable               | Example                                         |
| ---------------------- | ----------------------------------------------- |
| `CORS_ALLOWED_ORIGINS` | `https://teamon.games,https://www.teamon.games`       |
| `EMAIL_FROM`           | `TeamON <noreply@teamon.games>` (domain verified in Resend) |
| `COOKIE_SAMESITE`      | optional: `lax` (default) when the frontend and API share a domain; `none` while they're on different sites, e.g. `teamon.<account>.workers.dev` + `teamon-api-….run.app` |

None of these are secret, so they're variables, not secrets. The first deploy starts with the next backend change on `main`, or by hand: Actions → Backend deploy → Run workflow (on `main`; other branches are refused by the identity condition above). The service's URL is in the run summary.

### Custom domain

To serve the API as `api.teamon.games` (same site as the frontend, so `COOKIE_SAMESITE=lax` works):

```bash
gcloud domains verify teamon.games   # once: proves you own the domain (Google Search Console)
gcloud beta run domain-mappings create --service teamon-api --domain api.teamon.games --region "$REGION"
```

Then add the DNS record it prints (`CNAME api → ghs.googlehosted.com.`). If the domain's DNS is on Cloudflare, set that record to **DNS only** (grey cloud), or Google can't issue the certificate. HTTPS starts working within about 15 minutes.

Behind Cloud Run, `TRUST_PROXY=true` is set by the workflow: the client IP is the last `X-Forwarded-For` entry, which Cloud Run adds; anything before it comes from the client and is ignored.

## Before pushing

```bash
golangci-lint run   # install: brew install golangci-lint
go vet ./...
go test ./...
go build ./...
```
