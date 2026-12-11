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

Sign-in and registration use the API (`pages/AuthPage`, `context/AuthContext`, through `frontend/src/lib/api`; see [Connecting the frontend](#connecting-the-frontend)). The player fields of the registration form (Discord, age, country, languages) are still kept only in `localStorage` (`context/AuthContext/profileStore.ts`), although the profile endpoints now exist. The other pages don't call the backend yet, although the profile, avatar and listing endpoints exist and `frontend/src/lib/api` has functions for them. Their data is hard-coded in `frontend/src/data/players.mock.ts`:

- `players`: the list shown on the dashboard and landing page
- `currentUser`: a fake logged-in user (just `players[0]`)
- `findPlayerByUsername()`: used by the profile page

Filtering, searching and sorting all happen **in the browser** (`pages/DashboardPage/useFilteredPlayers.ts`, `data/filters.ts`).

The dashboard has a **tournament** search mode, but it always shows an empty list because tournament listings don't exist yet.

Static reference data lives in `frontend/src/data/` and can stay on the frontend: ranks, positions, game modes, champions and voice-chat options.

## Backend

**Stack:** Go, standard library `net/http` (Go 1.22+ routing), PostgreSQL on **Supabase** via a `pgx` connection pool, migrations with the Supabase CLI, [Air](https://github.com/air-verse/air) for live reload. How to run it locally: [backend/README.md](../backend/README.md).

**Current state:** server skeleton with config, logging, graceful shutdown and `GET /api/v1/health` (pings the database). The first migration (`backend/supabase/migrations/*_init_schema.sql`) creates the full schema: auth (`users`, `otp_codes`, `passkey_credentials`, `webauthn_ceremonies`, `sessions`) and the domain (`player_profiles`, `listings`, `applications`, `chat_messages`). Auth endpoints are done (email code sign-in/sign-up, registration form, password sign-in with lockout, refresh, logout, `/me`; see [backend/README.md](../backend/README.md#endpoints)); the second migration makes `users.username` optional until the registration form is submitted. Profiles are done: `GET` / `PUT /api/v1/me/profile` read and save the signed-in player's own profile (with their Discord tag; the API validates every field with the same rules as the database), and `GET /api/v1/players/{username}` returns another player's public profile, never with the Discord tag. Avatars are done: an upload with a crop is turned upright, cut, scaled to 512×512 JPEG on the server and served from `GET /api/v1/avatars/{id}`. Listings are done: create, update, close, delete (author only), and a search of active listings with filters and cursor pages; the author shown with a listing is the public profile, without Discord. The player's status (online, away, do not disturb, invisible) and deleting an account are done too. Applications aren't done yet.

**Auth:** by **email one-time code**, **passkey** (WebAuthn) or an optional **password**. The password is never stored in plain text, only as an argon2id hash (bcrypt also accepted); OTP codes and session tokens are stored only as hashes. Password sign-in locks the account for a while after too many failed attempts (`users.failed_login_attempts`, `users.locked_until`), and "forgot password" uses an email code (`RESET_PASSWORD`).

### What the backend needs to provide

Taken from the current frontend and the features in the [README](../README.md):

1. **Players / profiles**: get by username, and create/update your own profile (done). A list of players comes with listings.
2. **Listings**: players post announcements ("looking for a duo", "need a support for a tournament"). The dashboard needs to list them with filters, search and sorting (done in the API, including `TOURNAMENT` listings).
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

| Workflow              | What it runs                                                                                                                                                                                                                                                                                                                                  |
| --------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `backend-lint.yml`    | `go mod tidy -diff`, golangci-lint (pinned version)                                                                                                                                                                                                                                                                                           |
| `backend-tests.yml`   | applies all migrations to Postgres 17, then `go test -race` (including the repository tests) with coverage in the job summary                                                                                                                                                                                                                 |
| `backend-build.yml`   | `go vet`, `go build ./cmd/api`                                                                                                                                                                                                                                                                                                                |
| `backend-migrate.yml` | called by `backend-deploy.yml` (or run by hand): checks the migrations on a clean Postgres, then `supabase db push` to the Supabase project (`production` environment; setup in [backend/README.md](../backend/README.md))                                                                                                                    |
| `backend-deploy.yml`  | on push to `main` touching `backend/**`: runs `backend-migrate.yml`, then builds `backend/Dockerfile`, pushes it to Artifact Registry, deploys it to Cloud Run and checks `/api/v1/health`. Signs in to Google with Workload Identity Federation (no stored keys); setup in [backend/README.md](../backend/README.md#deploy-google-cloud-run) |

The frontend is deployed by Cloudflare Workers Builds (configured in the Cloudflare dashboard, not a GitHub workflow): every push to `main` is built and deployed, other branches get preview URLs. Settings: [frontend/README.md](../frontend/README.md#deploy-cloudflare-workers).

### Connecting the frontend

Done:

- **API client** in `frontend/src/lib/api/`: `apiCall` in `client.ts` and one module per resource (`auth.ts`, `health.ts`, `profile.ts`, `avatar.ts`, `listings.ts`, `presence.ts`), all exported from `index.ts`. Usage: [frontend/README.md](../frontend/README.md#calling-the-api).
- **API address** from the Vite env variable `VITE_API_URL` (default `http://localhost:8080`; `frontend/.env.example`). It is built into the bundle, so it is set in the hosting's settings at build time.
- **Tokens:** the access token is kept only in memory (not `localStorage`, which any injected script could read). The refresh token is an httpOnly cookie the frontend never sees. `refresh()` on app start restores the session, and `apiCall` refreshes an expired access token by itself.
- **Sign-in screens:** email → code → register form when `user.registrationComplete` is `false`, plus password sign-in; the signed-in user is in `AuthContext`.
- **Profile functions** in `lib/api/profile.ts`: `getMyProfile`, `updateMyProfile`, `getPlayerProfile`, plus `toProfileInput` (form values from a profile, or the defaults) and `PROFILE_LIMITS` (the API's validation limits).
- **Avatar functions** in `lib/api/avatar.ts`: `uploadAvatar(file, crop)` (the crop in pixels, as crop components return it) and `deleteAvatar`. Every `avatarUrl` lib/api returns is a full URL for `<img src>`.
- **Listing functions** in `lib/api/listings.ts`: `listListings(filters)` (pages with `nextCursor`), `listMyListings`, `getListing`, `createListing`, `updateListing`, `closeListing`, `deleteListing`, plus `toListingInput` and `LISTING_LIMITS`.
- **Status functions** in `lib/api/presence.ts`: `sendHeartbeat(idle)` and `setPresenceStatus(status)`, plus `PRESENCE_TIMING`. `StatusProvider` (`context/StatusContext`) uses them: heartbeats, going idle, and the status picked in the profile menu. Profiles and listing authors have `status`; cards show it as online / offline. **Account deletion:** `deleteAccount` in `lib/api/auth.ts`.

Next:

1. Save the registration form's player fields with `updateMyProfile` instead of `profileStore.ts` (`localStorage`), and load them with `getMyProfile`. Show an `invalid_field` error next to the field named in `ApiError.field`.
2. Profile page on `getPlayerProfile` (and `getMyProfile` for `/profile/me`), with a form to edit your own profile and an avatar picker with a crop (`uploadAvatar`). Its "open listings" come from `listListings({ author })`.
3. Dashboard on `listListings`: the filters become query parameters (the backend filters and sorts), "load more" passes `nextCursor`. A form to post a listing (`createListing`), and "my listings" with close / delete. Keep `data/players.mock.ts` for tests.
4. Deleting the account in the settings, with a confirmation (`deleteAccount`).

## Decisions still open

None right now. When one comes up, list it here; when it's decided, move it below in the same PR.

### Decided

| Decision          | Choice                                                                                                                                                                                                                                                                       |
| ----------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Go HTTP framework | standard library `net/http` (Go 1.22+ method/path patterns)                                                                                                                                                                                                                  |
| Database          | PostgreSQL on Supabase, `pgx` pool; migrations in `backend/supabase/migrations`, applied with `supabase db push`                                                                                                                                                             |
| Auth              | email OTP + passkeys (WebAuthn) + optional password (argon2id)                                                                                                                                                                                                               |
| Hosting           | frontend: Cloudflare Workers (static assets); backend: Google Cloud Run (`europe-west1`, scales to zero), image in Artifact Registry, secrets in Secret Manager. Domains: frontend on `teamon.games`, API on `api.teamon.games`, so the refresh cookie stays same-site       |
| Avatars           | cropped and scaled on the server (512×512 JPEG, tens of KB) and stored in PostgreSQL (`avatars.image`), served by the API with a one-year cache (a new upload gets a new URL). Move them to object storage (Supabase Storage / Cloud Storage) if the database grows too much |
| Player status     | the frontend sends a heartbeat every minute (`users.last_seen_at`); whether someone is online is worked out when their profile is read, so there is no timer and no WebSocket. Every API request checks its session in the database, so logging out or deleting the account takes effect at once |
