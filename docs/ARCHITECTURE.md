# TeamON Architecture

How the project is put together today.

For the day-to-day workflow (stories, branches, PRs), see [CONTRIBUTING.md](CONTRIBUTING.md).

## Repository layout

```
TeamON/
├── .github/
│   ├── actions/setup-frontend/   # shared CI setup step (Node + npm ci)
│   └── workflows/                # frontend-lint, frontend-tests, frontend-build
├── docs/                         # project documentation
├── frontend/                     # React web app
└── backend/                      # Go API (not created yet)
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
├── types/        # shared TypeScript types (Player, Position, GameMode…)
├── styles/       # global styles and the purple dark/light theme
├── routes.ts     # route paths
└── App.tsx       # route definitions
```

**Routes:**

| Path                  | Page          | What it shows                              |
| --------------------- | ------------- | ------------------------------------------ |
| `/`                   | LandingPage   | marketing / intro page                     |
| `/dashboard`          | DashboardPage | player listings with filters and sorting   |
| `/profile/:username`  | ProfilePage   | a player's profile and their open listings |
| `/profile/me`         | ProfilePage   | the logged-in user's own profile           |

### Where the data comes from today

There is **no backend yet**. All data is hard-coded in `frontend/src/data/players.mock.ts`:

- `players`: the list shown on the dashboard and landing page
- `currentUser`: a fake logged-in user (just `players[0]`)
- `findPlayerByUsername()`: used by the profile page

Filtering, searching and sorting all happen **in the browser** (`pages/DashboardPage/useFilteredPlayers.ts`, `data/filters.ts`).

The dashboard has a **tournament** search mode, but it always shows an empty list because tournament listings don't exist yet.

Static reference data lives in `frontend/src/data/` and can stay on the frontend: ranks, positions, game modes, champions and voice-chat options.

## Backend (planned)

The backend will be written in **Go**. The framework, database and hosting haven't been chosen yet; the first backend story should decide them and update this document.

### What the backend needs to provide

Taken from the current frontend and the features in the [README](../README.md):

1. **Players / profiles**: list, get by username, and create/update your own profile.
2. **Listings**: players post announcements ("looking for a duo", "need a support for a tournament"). The dashboard needs to list them with filters, search and sorting.
3. **Applications**: a player applies to a listing, and the listing owner accepts or rejects them.
4. **Private contact info**: a player's Discord tag stays hidden until the listing owner **accepts** their application. The backend must enforce this. Hiding it only in the UI isn't enough, because anyone can read the API response.
5. **Auth**: users need to sign in so there's a real "me" instead of `currentUser`. The method (Discord OAuth fits the audience well) is still to be decided.
6. **Tournament listings**: the second search mode on the dashboard.

### Data model notes

The frontend `Player` type (`frontend/src/types/player.ts`) is the best starting point for the API shape, but it mixes two things that should be separate in the backend:

- **Profile** fields: `username`, `age`, `flag`, `languages`, `positions`, `rank`, `image`, `yearsPlaying`, `voiceChat`, `favouriteChampions`, `bio`, `interests`, `games`, `online`
- **Listing** fields: `title`, `description`, `gameModes`, `postedAt`

One player can have several open listings (the profile page already shows "open listings"), so the backend should model **User → Listings → Applications** as separate entities. When the API is ready, the frontend types should be split the same way.

Things not in the frontend model yet that the backend will need: Discord tag, application status, timestamps, and IDs that aren't plain incrementing numbers (if IDs are exposed publicly).

### Suggested backend layout

Follow standard Go project conventions:

```
backend/
├── cmd/
│   └── api/
│       └── main.go        # entry point: config, wiring, start the HTTP server
├── internal/
│   ├── http/              # handlers, routing, middleware, request/response types
│   ├── player/            # one package per domain: model, service, storage
│   ├── listing/
│   ├── application/
│   └── config/            # reading env variables
├── go.mod
└── README.md              # how to run the backend locally
```

- `internal/` keeps packages private to the backend module.
- Group code **by domain** (`player`, `listing`) rather than by layer (`models`, `controllers`).
- Configuration comes from **environment variables**. Commit a `backend/.env.example` and never commit a real `.env`.

### Go conventions

- **File names**: lowercase `snake_case`, e.g. `listing_service.go`
- **Tests**: next to the code, `*_test.go`, e.g. `listing_service_test.go`
- **Package names**: short, lowercase, single word, no underscores (`listing`, not `listing_service`)
- **Formatting**: `gofmt` (or `goimports`) on every file, which is not optional in Go
- **Before pushing**, from `backend/`:
  ```bash
  go vet ./...
  go test ./...
  go build ./...
  ```

### API conventions

- JSON over HTTP, versioned under `/api/v1/...`
- Plural resource nouns: `GET /api/v1/listings`, `GET /api/v1/players/{username}`, `POST /api/v1/listings/{id}/applications`
- JSON fields in `camelCase` so they match the frontend types
- Filtering, search and sorting as query params, matching the frontend `Filters` type (`positions`, `gameModes`, `rankMin`, `rankMax`, `language`, `voiceChat`, `champions`, `sort=newest|oldest`)
- Errors use proper HTTP status codes and a consistent body, e.g. `{ "error": "listing not found" }`
- Document the endpoints as they're added, either as an OpenAPI file in `backend/` or in `backend/README.md`

### CI for the backend

Add workflows next to the frontend ones, using the same pattern:

- `.github/workflows/backend-lint.yml`, `backend-tests.yml` and `backend-build.yml`
- triggered only on changes to `backend/**` (the same `paths:` filter the frontend workflows use)
- branch prefix `ci/` for the PR that adds them

### Connecting the frontend

Once the API exists:

1. Add an API client in `frontend/src/api/` (one module per resource, e.g. `listings.ts`).
2. Read the API base URL from a Vite env variable (`VITE_API_URL`).
3. Replace the imports from `data/players.mock.ts` page by page. Keep the mock file for tests.
4. Move filtering and sorting to the backend once the data is large enough that loading everything in the browser is slow.

## Decisions still open

| Decision            | Notes                                                         |
| ------------------- | ------------------------------------------------------------- |
| Go HTTP framework   | standard library `net/http` router, chi, Gin, Echo…           |
| Database            | e.g. PostgreSQL; plus how migrations are run                  |
| Auth                | Discord OAuth is a natural fit for the audience               |
| Hosting / deploy    | for both frontend and backend                                 |
| Real-time "online"  | the `online` flag needs presence tracking or should be dropped |

When one of these is decided, update this document in the same PR.
