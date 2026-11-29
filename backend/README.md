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

| Name                    | Kind     | Where to get it                                          |
| ----------------------- | -------- | -------------------------------------------------------- |
| `SUPABASE_ACCESS_TOKEN` | secret   | Supabase dashboard → Account → Access Tokens             |
| `SUPABASE_DB_PASSWORD`  | secret   | the project's database password                          |
| `SUPABASE_PROJECT_ID`   | variable | the project ref: `supabase.com/dashboard/project/<ref>`  |

Recommended: Settings → Environments → `production` → **Required reviewers**, so each migration waits for an approval. The workflow can also be run by hand (Actions → Backend migrate → Run workflow).

Never edit a migration that is already on `main`: it has been applied and won't run again. Add a new one instead.

## Endpoints

| Method | Path             | Description                          |
| ------ | ---------------- | ------------------------------------ |
| GET    | `/api/v1/health` | health check (API + database ping)   |

## Tests

```bash
go test -race -cover ./...
```

The database integration test is skipped unless `TEST_DATABASE_URL` is set:

```bash
TEST_DATABASE_URL=postgresql://postgres:postgres@127.0.0.1:54322/postgres go test ./internal/database/
```

## Before pushing

```bash
golangci-lint run   # install: brew install golangci-lint
go vet ./...
go test ./...
go build ./...
```
