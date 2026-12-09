# TeamON frontend

React 19 + TypeScript + Vite web app. The project layout and plans are in [docs/ARCHITECTURE.md](../docs/ARCHITECTURE.md).

## Running locally

Needs Node 22 (same as CI).

```bash
npm install
cp .env.example .env.local   # optional: only if the backend isn't on http://localhost:8080
npm run dev                  # http://localhost:5173
```

To talk to the API, run the backend too ([backend/README.md](../backend/README.md)). Its CORS settings already allow `localhost:5173` in development.

## Scripts

| Command            | What it does                         |
| ------------------ | ------------------------------------ |
| `npm run dev`      | dev server with hot reload           |
| `npm run build`    | type-check (`tsc -b`) and build      |
| `npm run preview`  | serve the build on `localhost:4173`  |
| `npm run lint`     | ESLint                               |
| `npm test`         | Vitest in watch mode                 |
| `npm run test:run` | Vitest once (what CI runs)           |

## Environment variables

Vite reads `.env.local` (ignored by git) for `dev`, `build` and the tests. Only `VITE_*` variables reach the app, and they end up in the built JavaScript, so they must never hold secrets. See [.env.example](.env.example).

| Variable       | Default                 | Meaning                                                     |
| -------------- | ----------------------- | ----------------------------------------------------------- |
| `VITE_API_URL` | `http://localhost:8080` | backend base URL, without `/api/v1` and without a trailing `/` |

Values are fixed at build time, so for a deploy `VITE_API_URL` is a Cloudflare **build** variable (see [Deploy](#deploy-cloudflare-workers)); after changing it, rebuild the frontend.

## Calling the API

Everything goes through `src/lib/api` (import from `src/lib/api`, not from the files inside):

- `apiCall<T>(path, { method, body, auth, signal })` sends JSON with the refresh cookie (`credentials: "include"`) and the access token, and throws `ApiError` (`status`, `code`, `message`) on failure. Branch on `code`, e.g. `invalid_code`, `rate_limited`, `network_error`.
- One function per endpoint: `startEmailAuth`, `verifyEmailCode`, `loginWithPassword`, `register`, `refresh`, `logout`, `getMe`, `getHealth`. New endpoints get their own file next to them (e.g. `listings.ts`) and are exported from `index.ts`.

The access token is kept only in memory. On app start call `refresh()`: it restores the session from the httpOnly refresh cookie, or throws `invalid_session` when the user is signed out. An expired access token is refreshed automatically once per request.

Sign-in flow:

```ts
import { ApiError, startEmailAuth, verifyEmailCode } from "../lib/api";

await startEmailAuth(email, language);              // the user gets a 6-digit code
const { user } = await verifyEmailCode(email, code);
if (!user.registrationComplete) {
  // show the register form → register({ username, password, passwordConfirm })
}
```

The full list of endpoints and error codes is in [backend/README.md](../backend/README.md#endpoints).

## Deploy (Cloudflare Workers)

The app is deployed as a Cloudflare Worker that only serves the built files ([wrangler.jsonc](wrangler.jsonc)). Workers Builds deploys every push to `main`, and builds a preview for other branches.

| Setting (Worker → Settings → Build) | Value                 |
| ----------------------------------- | --------------------- |
| Root directory (Path)               | `frontend`            |
| Build command                       | `npm run build`       |
| Deploy command                      | `npx wrangler deploy` |
| Build variables                     | `VITE_API_URL`, `NODE_VERSION=22` |

`VITE_API_URL` must be a **build** variable (it is baked in by `vite build`); the Worker's runtime variables don't reach the app. Unknown paths return `index.html` (`not_found_handling: "single-page-application"`), so React Router routes work on refresh. The `name` in `wrangler.jsonc` must match the Worker's name in the dashboard.

The backend has to allow the frontend's address in `CORS_ALLOWED_ORIGINS`.

## Tests

Tests sit next to the code (`*.test.ts(x)`) and run in jsdom. API functions are tested with a mocked `fetch` (`src/lib/api/testUtils.ts`), so they don't need a running backend.
