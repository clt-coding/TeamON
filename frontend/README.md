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

- `apiCall<T>(path, { method, body, auth, signal })` sends JSON (or `FormData` as it is) with the refresh cookie (`credentials: "include"`) and the access token, and throws `ApiError` (`status`, `code`, `message`, and `field` for `invalid_field`) on failure. Branch on `code`, e.g. `invalid_code`, `rate_limited`, `network_error`.
- One function per endpoint: `startEmailAuth`, `verifyEmailCode`, `loginWithPassword`, `register`, `refresh`, `logout`, `getMe`, `deleteAccount`, `getHealth`, `sendHeartbeat`, `setPresenceStatus`, `getMyProfile`, `updateMyProfile`, `getPlayerProfile`, `uploadAvatar`, `deleteAvatar`, `listListings`, `listMyListings`, `getListing`, `createListing`, `updateListing`, `closeListing`, `deleteListing`. New endpoints get their own file next to them and are exported from `index.ts`.
- For profile forms: `toProfileInput(profile)` (the editable fields, or the defaults for `null`), `PROFILE_LIMITS` (the API's limits), `rankHasDivision(rank)`, and the allowed values `LOL_RANKS`, `LOL_POSITIONS`, `GENDERS`, `VOICE_CHAT_PREFS`, `PLAY_STYLES`.
- For listing forms and filters: `toListingInput(listing)`, `LISTING_LIMITS`, and `LISTING_TYPES`, `GAME_MODES`, `COMMITMENTS`, `LISTING_STATUSES`. For avatars: `AVATAR_LIMITS` (size, accepted types for `<input accept>`).
- For the status: `PRESENCE_TIMING` (how often to send a heartbeat, when a player counts as idle), `PRESENCE_STATUSES` (what a player can pick) and `PLAYER_STATUSES` (what others see).
- `avatarUrl` (in profiles and in every listing's `author`) is already a full URL: put it straight into `<img src>`; `null` means no avatar.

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

Profile form (saving replaces every field, so always send the whole form):

```ts
import { ApiError, getMyProfile, toProfileInput, updateMyProfile } from "../lib/api";

const form = toProfileInput(await getMyProfile()); // null (never saved) → defaults
form.riotId = "Nyx#EUW";
try {
  const saved = await updateMyProfile(form);
} catch (err) {
  if (err instanceof ApiError && err.code === "invalid_field") {
    // show err.message next to the field err.field ("riotId", "age"…)
  }
}
```

Another player's profile: `getPlayerProfile(username)` (never has `discord`; `not_found` when there is no such player or they haven't saved a profile).

Avatar with a crop: let the player pick a square in a crop component, then send the original file with the square **in pixels of the image** (react-easy-crop's `croppedAreaPixels`, not percentages). The server turns phone photos upright, crops, scales to 512×512 and returns the new URL:

```ts
import { ApiError, AVATAR_LIMITS, uploadAvatar } from "../lib/api";

// <input type="file" accept={AVATAR_LIMITS.types.join(",")}>
try {
  const avatarUrl = await uploadAvatar(file, croppedAreaPixels); // { x, y, width, height }
} catch (err) {
  // image_too_large (over 10 MB / 25 MP), unsupported_image (e.g. HEIC),
  // invalid_field with err.field "crop" (not a square inside the image, under 64 px)
}
```

Listings: a feed with filters and "load more", and the player's own listings:

```ts
import { createListing, listListings, listMyListings, toListingInput } from "../lib/api";

const page = await listListings({ roles: ["SUPPORT"], gameModes: ["FLEX"], minRank: "GOLD", q: "clash" });
const more = page.nextCursor
  ? await listListings({ roles: ["SUPPORT"], gameModes: ["FLEX"], minRank: "GOLD", q: "clash", cursor: page.nextCursor })
  : null; // null cursor = last page

const form = toListingInput(null); // defaults: DUO, 1 slot, ONE_DAY
form.title = "Duo na wieczór";
form.roles = ["MID"];
const listing = await createListing(form);
// profile_required (save a profile first), too_many_listings (5 active), invalid_field

const mine = await listMyListings({ status: ["ACTIVE"] });
```

`updateListing(id, input)` replaces every field (`not_owner`, `listing_closed`), `closeListing(id)` keeps the listing visible as `CLOSED`, `deleteListing(id)` removes it. A listing's `author` is the public profile, without `discord`.

Player status: every profile and every listing's `author` has `status` (`ONLINE`, `AWAY`, `DND` or `OFFLINE`), which is what to show. While the player is signed in and the app is open, `StatusProvider` (`src/context/StatusContext`) sends a heartbeat every minute and whenever they become idle or active again; without heartbeats they look offline. It also loads and saves the status picked in the profile menu. In components use `useMyStatus()`; the functions below are for the provider:

```ts
import { sendHeartbeat, setPresenceStatus } from "../lib/api";

const { presenceStatus } = await sendHeartbeat(false); // also tells the status picked last time
await setPresenceStatus("INVISIBLE"); // others now see OFFLINE
```

`presenceStatus` (`ONLINE`, `AWAY`, `DND` or `INVISIBLE`) is what the player picked (the status menu calls `AWAY` "idle"; `lib/status` maps the names). It's private, so only `getMyProfile` and the two functions above return it.

Deleting the account: `deleteAccount()` removes everything for good and signs the user out on every device, so ask for a confirmation first. Afterwards clear the signed-in user, as after `logout()`. No page uses it yet.

The full list of endpoints, field rules and error codes is in [backend/README.md](../backend/README.md#endpoints).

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
