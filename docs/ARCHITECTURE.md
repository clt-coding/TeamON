# TeamON Architecture

How the project is put together today.

For the day-to-day workflow (stories, branches, PRs), see [CONTRIBUTING.md](CONTRIBUTING.md).

## Repository layout

```
TeamON/
├── .github/
│   ├── actions/setup-frontend/   # shared CI setup step (Node + npm ci)
│   ├── actions/setup-backend/    # shared CI setup step (Go + go mod download)
│   └── workflows/                # frontend-* and backend-* lint, tests, build; backend migrate + deploy
├── docs/                         # project documentation
├── frontend/                     # React web app
└── backend/                      # Go API + Supabase migrations
```

Each app lives in its own top-level folder with its own dependencies, tests and CI workflows. The frontend and backend don't share code; they talk only through the HTTP API.

## Frontend (current state)

**Stack:** React 19, TypeScript, Vite, React Router, CSS Modules, Vitest + Testing Library, ESLint.

```
frontend/src/
├── components/   # ui/ (generic), layout/ (Sidebar, Topbar), player/ (domain)
├── pages/        # LandingPage, DashboardPage, ProfilePage, NotFoundPage
├── context/      # AppContext: UI language (PL/EN), saved in localStorage
├── data/         # mock data and static lists (ranks, positions, champions, filters)
├── i18n/         # pl.json / en.json translations and the useTranslation hook
├── lib/api/      # API client (apiCall, ApiError) and one function per endpoint
├── types/        # shared TypeScript types (Player, Position, GameMode…)
├── styles/       # global styles and the purple dark/light theme
├── routes.ts     # route paths
└── App.tsx       # route definitions
```

**Routes:**

| Path                 | Page          | What it shows                              |
| -------------------- | ------------- | ------------------------------------------ |
| `/`                  | LandingPage   | marketing / intro page                     |
| `/dashboard`         | DashboardPage | player listings with filters and sorting   |
| `/profile/:username` | ProfilePage   | a player's profile and their open listings |
| `/profile/me`        | ProfilePage   | the logged-in user's own profile           |

### Where the data comes from today

The pages don't call the backend yet. The API client for the existing auth endpoints is ready in `frontend/src/lib/api` (see [Connecting the frontend](#connecting-the-frontend)), but there are no sign-in screens using it, and the backend has only one profile endpoint so far (`GET /api/v1/me/profile`) and no listing endpoints. All page data is hard-coded in `frontend/src/data/players.mock.ts`:

- `players`: the list shown on the dashboard and landing page
- `currentUser`: a fake logged-in user (just `players[0]`)
- `findPlayerByUsername()`: used by the profile page

Filtering, searching and sorting all happen **in the browser** (`pages/DashboardPage/useFilteredPlayers.ts`, `data/filters.ts`).

The dashboard has a **tournament** search mode, but it always shows an empty list because tournament listings don't exist yet.

Static reference data lives in `frontend/src/data/` and can stay on the frontend: ranks, positions, game modes, champions and voice-chat options.

## Backend

**Stack:** Go, standard library `net/http` (Go 1.22+ routing), PostgreSQL on **Supabase** via a `pgx` connection pool, migrations with the Supabase CLI, [Air](https://github.com/air-verse/air) for live reload. How to run it locally: [backend/README.md](../backend/README.md).

**Current state:** server skeleton with config, logging, graceful shutdown and `GET /api/v1/health` (pings the database). The first migration (`backend/supabase/migrations/*_init_schema.sql`) creates the full schema: auth (`users`, `otp_codes`, `passkey_credentials`, `webauthn_ceremonies`, `sessions`) and the domain (`player_profiles`, `listings`, `applications`, `chat_messages`). Auth endpoints are done (email code sign-in/sign-up, registration form, password sign-in with lockout, refresh, logout, `/me`; see [backend/README.md](../backend/README.md#endpoints)); the second migration makes `users.username` optional until the registration form is submitted. Profiles: `GET /api/v1/me/profile` returns the signed-in player's own profile (with their Discord tag), or `{"profile": null}` when they haven't saved one yet. Saving a profile, other players' profiles and listings aren't done yet.

**Auth:** by **email one-time code**, **passkey** (WebAuthn) or an optional **password**. The password is never stored in plain text, only as an argon2id hash (bcrypt also accepted); OTP codes and session tokens are stored only as hashes. Password sign-in locks the account for a while after too many failed attempts (`users.failed_login_attempts`, `users.locked_until`), and "forgot password" uses an email code (`RESET_PASSWORD`).

### What the backend needs to provide

Taken from the current frontend and the features in the [README](../README.md):

1. **Players / profiles**: list, get by username, and create/update your own profile.
2. **Listings**: players post announcements ("looking for a duo", "need a support for a tournament"). The dashboard needs to list them with filters, search and sorting.
3. **Applications**: a player applies to a listing, and the listing owner accepts or rejects them.
4. **Private contact info**: a player's Discord tag stays hidden until the listing owner **accepts** their application. The backend must enforce this. Hiding it only in the UI isn't enough, because anyone can read the API response.
5. **Auth**: users need to sign in so there's a real "me" instead of `currentUser`. Email one-time code, passkey or password (see above).
6. **Tournament listings**: the second search mode on the dashboard.

### Data model notes

The frontend `Player` type (`frontend/src/types/player.ts`) is the best starting point for the API shape, but it mixes two things that should be separate in the backend:

- **Profile** fields: `username`, `age`, `flag`, `languages`, `positions`, `rank`, `image`, `yearsPlaying`, `voiceChat`, `favouriteChampions`, `bio`, `interests`, `games`, `online`
- **Listing** fields: `title`, `description`, `gameModes`, `postedAt`

One player can have several open listings (the profile page already shows "open listings"), so the backend should model **User → Listings → Applications** as separate entities. When the API is ready, the frontend types should be split the same way.

Things not in the frontend model yet that the backend will need: Discord tag, application status, timestamps, and IDs that aren't plain incrementing numbers (if IDs are exposed publicly).

### Backend layout

Code is split **by layer**. A request goes `http/handler` → `service` → `repository` → database:

```
backend/
├── cmd/
│   └── api/
│       └── main.go          # entry point: config, DB pool, routes, start + graceful shutdown
├── internal/
│   ├── config/              # reading env variables (+ .env.local / .env)
│   ├── database/            # pgx connection pool
│   ├── domain/              # entities and domain errors (User, Listing, Application…), no DB or HTTP code
│   ├── repository/          # SQL queries; one file per table group, e.g. listing_repository.go
│   ├── service/             # business rules (who may see a Discord tag, accepting an application…)
│   ├── http/
│   │   ├── handler/         # parse request → call service → write JSON
│   │   ├── middleware/      # logging, auth, CORS…
│   │   ├── routes/          # all routes in one place
│   │   └── httpx/           # JSON responses, error format, signed-in user in the context
│   └── pkg/
│       ├── hasher/          # hashing passwords (argon2id), OTP codes and session tokens
│       ├── jwt/             # signing and verifying access tokens
│       └── mailer/          # sending email (Resend; only logged in development)
├── supabase/
│   ├── config.toml          # Supabase CLI config (local stack)
│   ├── migrations/          # SQL migrations, applied in filename order
│   └── seed.sql             # local dev data, loaded by `supabase db reset`
├── .air.toml                # live reload
├── .golangci.yml            # linter config
├── go.mod
└── README.md                # how to run the backend locally
```

- `internal/` keeps packages private to the backend module.
- Dependencies point inwards: `handler` → `service` → `repository` → `domain`. `domain` imports none of them; handlers never run SQL.
- Layers talk through small interfaces defined where they're used (as `handler.Pinger` does today), so each layer can be tested with fakes.
- Configuration comes from **environment variables**. Commit a `backend/.env.example` and never commit a real `.env`.

### Go conventions

- **File names**: lowercase `snake_case`, e.g. `listing_service.go`
- **Tests**: next to the code, `*_test.go`, e.g. `listing_service_test.go`
- **Package names**: short, lowercase, single word, no underscores (`service`, not `listing_service`)
- **Formatting**: `gofmt` (or `goimports`) on every file, which is not optional in Go
- **Linting**: [golangci-lint](https://golangci-lint.run) v2 with `backend/.golangci.yml` (also checks `gofmt` / `goimports`)
- **Before pushing**, from `backend/`:
  ```bash
  golangci-lint run
  go vet ./...
  go test ./...
  go build ./...
  ```

### API conventions

- JSON over HTTP, versioned under `/api/v1/...`
- Plural resource nouns: `GET /api/v1/listings`, `GET /api/v1/players/{username}`, `POST /api/v1/listings/{id}/applications`
- JSON fields in `camelCase` so they match the frontend types
- Filtering, search and sorting as query params, matching the frontend `Filters` type (`positions`, `gameModes`, `rankMin`, `rankMax`, `language`, `voiceChat`, `champions`, `sort=newest|oldest`)
- Errors use proper HTTP status codes and a consistent body, e.g. `{ "error": "listing not found", "code": "not_found" }`. `code` is stable and meant for the frontend; `error` is a readable message
- Document the endpoints as they're added, either as an OpenAPI file in `backend/` or in `backend/README.md`

### CI for the backend

Same pattern as the frontend: each workflow runs only on changes to `backend/**` (plus its own file and `.github/actions/setup-backend/**`), and they share the `setup-backend` action.

| Workflow              | What it runs                                                                                                                                                                                                                           |
| --------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backend-lint.yml`    | `go mod tidy -diff`, golangci-lint (pinned version)                                                                                                                                                                                    |
| `backend-tests.yml`   | applies all migrations to Postgres 17, then `go test -race` (including the repository tests) with coverage in the job summary                                                                                                          |
| `backend-build.yml`   | `go vet`, `go build ./cmd/api`                                                                                                                                                                                                         |
| `backend-migrate.yml` | on push to `main` touching `backend/supabase/migrations/**`: checks the migrations on a clean Postgres, then `supabase db push` to the Supabase project (`production` environment; setup in [backend/README.md](../backend/README.md)) |

### Connecting the frontend

Done:

- **API client** in `frontend/src/lib/api/`: `apiCall` in `client.ts` and one module per resource (`auth.ts`, `health.ts`, `profile.ts`; next e.g. `listings.ts`), all exported from `index.ts`. Usage: [frontend/README.md](../frontend/README.md#calling-the-api).
- **API address** from the Vite env variable `VITE_API_URL` (default `http://localhost:8080`; `frontend/.env.example`). It is built into the bundle, so it is set in the hosting's settings at build time.
- **Tokens:** the access token is kept only in memory (not `localStorage`, which any injected script could read). The refresh token is an httpOnly cookie the frontend never sees. `refresh()` on app start restores the session, and `apiCall` refreshes an expired access token by itself.

Next:

1. Sign-in screens: email → code → register form when `user.registrationComplete` is `false`, plus password sign-in; a signed-in user in context instead of `currentUser`.
2. Replace the imports from `data/players.mock.ts` page by page as the endpoints appear. Keep the mock file for tests.
3. Move filtering and sorting to the backend once the data is large enough that loading everything in the browser is slow.

## Decisions still open

| Decision           | Notes                                                                                                                                 |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------- |
| Hosting / deploy   | for both frontend and backend                                                                                                         |
| Real-time "online" | the `online` flag needs presence tracking or should be dropped (the schema has `sessions.last_used_at`, enough for "active recently") |

When one of these is decided, update this document in the same PR.

### Decided

| Decision          | Choice                                                                                                           |
| ----------------- | ---------------------------------------------------------------------------------------------------------------- |
| Go HTTP framework | standard library `net/http` (Go 1.22+ method/path patterns)                                                      |
| Database          | PostgreSQL on Supabase, `pgx` pool; migrations in `backend/supabase/migrations`, applied with `supabase db push` |
| Auth              | email OTP + passkeys (WebAuthn) + optional password (argon2id)                                                   |
