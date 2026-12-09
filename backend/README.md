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

RLS is enabled with no policies, so Supabase's public Data API can't touch the tables; only this API (connecting as the owner) can. `player_profiles.discord_tag` is private: return it only to the other side of an `ACCEPTED` application.

### Migrations

Migrations live in `supabase/migrations/` and are managed with the Supabase CLI:

```bash
supabase migration new create_users   # creates supabase/migrations/<timestamp>_create_users.sql
supabase db reset                      # local: re-run all migrations + supabase/seed.sql
supabase link --project-ref <ref>      # once, to connect the remote project
supabase db push                       # apply new migrations to the remote project
```

**On merge to `main`, migrations are applied automatically** by `.github/workflows/backend-migrate.yml`: it first checks them on a clean Postgres 17, then runs `supabase db push` against the Supabase project. One-time setup in GitHub (Settings → Secrets and variables → Actions):

| Name                    | Kind     | Where to get it                                         |
| ----------------------- | -------- | ------------------------------------------------------- |
| `SUPABASE_ACCESS_TOKEN` | secret   | Supabase dashboard → Account → Access Tokens            |
| `SUPABASE_DB_PASSWORD`  | secret   | the project's database password                         |
| `SUPABASE_PROJECT_ID`   | variable | the project ref: `supabase.com/dashboard/project/<ref>` |

Recommended: Settings → Environments → `production` → **Required reviewers**, so each migration waits for an approval. The workflow can also be run by hand (Actions → Backend migrate → Run workflow).

Never edit a migration that is already on `main`: it has been applied and won't run again. Add a new one instead.

## Endpoints

| Method | Path                        | Auth           | Description                                                |
| ------ | --------------------------- | -------------- | ---------------------------------------------------------- |
| GET    | `/api/v1/health`            | –              | health check (API + database ping)                         |
| POST   | `/api/v1/auth/email/start`  | –              | `{email, language?}` → sends a 6-digit code; `202`         |
| POST   | `/api/v1/auth/email/verify` | –              | `{email, code}` → signs in (creates the account if new)    |
| POST   | `/api/v1/auth/login`        | –              | `{email, password}` → signs in with a password             |
| POST   | `/api/v1/auth/register`     | access token   | `{username, password, passwordConfirm}` → finishes sign-up |
| POST   | `/api/v1/auth/refresh`      | refresh cookie | new access token + rotated refresh cookie                  |
| POST   | `/api/v1/auth/logout`       | refresh cookie | ends the session, clears the cookie; `204`                 |
| GET    | `/api/v1/me`                | access token   | the signed-in user                                         |
| GET    | `/api/v1/me/profile`        | access token\* | the signed-in player's profile (with Discord); see below   |

### Sign-in / sign-up flow (email first)

1. `email/start` sends a code (valid 10 min). The response is the same whether or not the account exists.
2. `email/verify` checks it (5 tries per code). A new email gets an account right away, with a verified email and no username. Response: `{accessToken, accessTokenExpiresAt, user}` plus the refresh token in an httpOnly cookie (`teamon_refresh`, path `/api/v1/auth`).
3. If `user.registrationComplete` is `false`, show the registration form and send it to `auth/register` with `Authorization: Bearer <accessToken>`. It returns a new access token marked as registered. An unfinished sign-up is picked up again at the next sign-in.
4. Access tokens last 15 min (`JWT_ACCESS_TTL`); get a new one from `auth/refresh` (send cookies: `credentials: "include"`).

**Password sign-in** (`auth/login`) works once the registration form has set a password, and returns the same response and cookie as `email/verify`. An unknown email, an account without a password and a wrong password all return `401 invalid_credentials` and take the same time, so the endpoint doesn't reveal which emails have accounts. After 5 wrong passwords, password sign-in is locked for 15 minutes (`429 account_locked`); signing in with an email code still works and lifts the lock, so the UI can offer "sign in with a code instead".

Endpoints that need a fully registered user must use `middleware.RequireRegistration` (it returns `403 registration_incomplete`).

Limits: one code per minute and 5 per hour per email, 20 per hour per IP (`TRUST_PROXY=true` behind a proxy). If the email can't be sent (e.g. Resend is down or rejects the address), the API returns `503 email_not_sent`, logs the provider's answer, and the failed attempt doesn't count towards the limits, so the user can retry right away. Errors look like `{"error": "invalid or expired code", "code": "invalid_code"}`; the frontend should branch on `code`.

### `GET /api/v1/me/profile`

\* Needs a finished registration: otherwise `403 {"code":"registration_incomplete"}`. No/invalid token: `401`.

Always `200`. The body is `{"profile": {...}}`, or **`{"profile": null}` when the player has never saved a profile**: the frontend should then show an empty profile form.

```json
{
  "profile": {
    "userId": "5f0c…",
    "username": "nyxie",
    "discord": "nyxie",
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
    "bio": null,
    "favoriteChampions": [],
    "interests": [],
    "createdAt": "2026-12-09T14:00:00Z",
    "updatedAt": "2026-12-09T14:00:00Z"
  }
}
```

Lists are always `[]`, never `null`. Optional fields (`discord`, `riotId`, `countryCode`, `rank`, `rankDivision`, `age`, `yearsPlaying`, `bio`) can be `null`. `positions` is ordered: the first one is the main role. `discord` is returned here because it's the owner's own profile; other endpoints must not return it.

### Calling the API from the frontend (CORS)

The browser may call the API only from origins in `CORS_ALLOWED_ORIGINS`. In development it defaults to the Vite servers (`http://localhost:5173`, `:4173`), so nothing needs configuring locally. Requests must send cookies, or `refresh` / `logout` won't see the refresh token. The frontend's API client (`frontend/src/lib/api`, see [frontend/README.md](../frontend/README.md#calling-the-api)) already does this, and reads the API address from `VITE_API_URL`:

```ts
fetch(`${import.meta.env.VITE_API_URL}/api/v1/auth/refresh`, {
  method: "POST",
  credentials: "include",
});
```

In production, set `CORS_ALLOWED_ORIGINS` to the frontend's address. Where the frontend and API live decides `COOKIE_SAMESITE`:

| Frontend / API  | Example                                         | `COOKIE_SAMESITE`                    |
| --------------- | ----------------------------------------------- | ------------------------------------ |
| same site       | `teamon.pl` + `api.teamon.pl`                   | `lax` (default, safest)              |
| different sites | `teamon.vercel.app` + `teamon-api.onrender.com` | `none` (forces `Secure`, HTTPS only) |

Some browsers (Safari, Firefox with strict tracking protection) block cross-site cookies even with `SameSite=None`, so a custom domain with the API on a subdomain is the most reliable setup.

In development without `RESEND_API_KEY`, the email (with the code) is printed in the server log instead of being sent. With Resend, `EMAIL_FROM` must use a domain verified in Resend (`onboarding@resend.dev` can only send to your own Resend account email).

## Tests

```bash
go test -race -cover ./...
```

Tests that need PostgreSQL (`internal/repository`, the database pool integration test) are skipped unless `TEST_DATABASE_URL` points to a database with the migrations applied. CI always runs them. Locally, with `supabase start` (applies migrations automatically):

```bash
TEST_DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54322/postgres go test -race -cover ./...
```

### Postman

`postman/` has a collection with tests for every endpoint (`TeamON.postman_collection.json`) and a local environment (`TeamON.local.postman_environment.json`). In Postman: **Import** both files, select the **TeamON local** environment (`baseUrl` = `http://localhost:8080/api/v1`), start the API (`air`), then run the folders in order:

1. **01 Health & validation**: validation errors, missing/invalid tokens, CORS. Runs on its own.
2. **02 Sign-up: request code**: sends a code to a new address. If the API has `RESEND_API_KEY` set (real emails), first put **your own address** in the environment variable **`testEmail`**: each run uses a `+` alias of it (`you+pm1795…@gmail.com`), which arrives in your normal inbox. Resend rejects `@example.com`, which the collection uses when `testEmail` is empty; that works only without `RESEND_API_KEY`.
3. Copy the code from the inbox (or, without `RESEND_API_KEY`, from the server log: `Twój kod TeamON: 123456`) into the environment variable **`otp_code`**.
4. **03 Sign-up: finish**: verify, registration (with its validation errors), `/me`, refresh, logout, password login.
5. **04 Lockout** (optional): 5 wrong passwords, then checks the right one is refused. That account stays locked for 15 minutes.

Each run creates a new account. Requesting codes is limited to 20 per hour per IP, so about 20 full runs per hour.

From the terminal (Postman's CLI, [newman](https://www.npmjs.com/package/newman)), with the code passed in for folder 03:

```bash
npx newman run postman/TeamON.postman_collection.json -e postman/TeamON.local.postman_environment.json --folder "01 Health & validation" --folder "02 Sign-up: request code" --export-environment /tmp/teamon-env.json
npx newman run postman/TeamON.postman_collection.json -e /tmp/teamon-env.json --env-var otp_code=123456 --folder "03 Sign-up: finish (set otp_code first)" --folder "04 Lockout (optional)"
```

## Before pushing

```bash
golangci-lint run   # install: brew install golangci-lint
go vet ./...
go test ./...
go build ./...
```
