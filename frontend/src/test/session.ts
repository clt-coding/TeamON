import type { Listing, PlayerProfile, User } from "../lib/api";
import { vi } from "vitest";
import { jsonResponse } from "../lib/api/testUtils";

export const testUser: User = {
  id: "u1",
  email: "nyxie@example.com",
  username: "kasia_top",
  role: "PLAYER",
  emailVerified: true,
  registrationComplete: true,
  createdAt: "2026-12-01T00:00:00Z",
};

export const testProfile: PlayerProfile = {
  userId: "u1",
  username: "kasia_top",
  discord: "kasia",
  riotId: null,
  countryCode: "PL",
  rank: "GOLD",
  rankDivision: 2,
  positions: ["TOP", "MID"],
  languages: ["PL", "EN"],
  gender: "FEMALE",
  age: 21,
  yearsPlaying: 3,
  voiceChat: "VOICE",
  playStyle: "CASUAL",
  bio: "Toplanerka z Gdańska.",
  favoriteChampions: [],
  interests: ["Muzyka"],
  lookingNow: false,
  avatarUrl: null,
  status: "ONLINE",
  presenceStatus: "ONLINE",
  createdAt: "2026-12-01T00:00:00Z",
  updatedAt: "2026-12-01T00:00:00Z",
};

/**
 * Answers the session restore (refresh) and the profile load, for rendering
 * with `restoreSession: true`: the page then sees "loading" before "signedIn",
 * like the app does on a reload.
 */
export function mockSession(profile: PlayerProfile | null = testProfile, user: User = testUser) {
  return mockApi(
    {
      "POST /api/v1/auth/refresh": () =>
        jsonResponse(200, { accessToken: "t", accessTokenExpiresAt: "2099-01-01T00:00:00Z", user }),
    },
    profile,
  );
}

type Handler = (init: RequestInit) => Response;

/**
 * Replaces fetch with routes keyed "METHOD /path" (path without the API URL
 * and query). Unknown routes answer 404. The session restore, the own profile
 * and heartbeats are answered unless overridden.
 */
export function mockApi(routes: Record<string, Handler> = {}, profile: PlayerProfile | null = testProfile) {
  const all: Record<string, Handler> = {
    "POST /api/v1/auth/refresh": () =>
      jsonResponse(200, { accessToken: "t", accessTokenExpiresAt: "2099-01-01T00:00:00Z", user: testUser }),
    "GET /api/v1/me/profile": () => jsonResponse(200, { profile }),
    "POST /api/v1/me/heartbeat": () => jsonResponse(200, { status: "ONLINE", presenceStatus: "ONLINE" }),
    ...routes,
  };
  const fn = vi.fn(async (input: RequestInfo | URL, init: RequestInit = {}) => {
    const path = new URL(String(input)).pathname;
    const handler = all[`${init.method ?? "GET"} ${path}`];
    return handler ? handler(init) : jsonResponse(404, { error: "not found", code: "not_found" });
  });
  vi.stubGlobal("fetch", fn);
  return fn;
}

/** An active listing by testProfile's player. */
export const testListing: Listing = {
  id: "11111111-2222-3333-4444-555555555555",
  type: "DUO",
  title: "Szukam duo na wieczór",
  description: "Gram toplane, szukam junglera.",
  roles: ["TOP"],
  slots: 1,
  gameModes: ["SOLO_DUO"],
  minRank: null,
  maxRank: null,
  languages: ["PL"],
  commitment: "ONE_DAY",
  voiceRequired: true,
  status: "ACTIVE",
  closedAt: null,
  createdAt: "2026-12-10T10:00:00Z",
  updatedAt: "2026-12-10T10:00:00Z",
  author: testProfile,
};
