import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { API_URL, setAccessToken } from "./client";
import { getMyProfile } from "./profile";
import { fetchCall, jsonResponse, mockFetch } from "./testUtils";
import type { PlayerProfile } from "./types";

const profile: PlayerProfile = {
  userId: "8b6f0d2e-0000-4000-8000-000000000001",
  username: "nyxie",
  discord: "nyxie",
  riotId: null,
  countryCode: "PL",
  rank: "GOLD",
  rankDivision: 2,
  positions: ["MID", "TOP"],
  languages: ["PL", "EN"],
  gender: "UNSPECIFIED",
  age: null,
  yearsPlaying: null,
  voiceChat: "ANY",
  playStyle: "CASUAL",
  bio: null,
  favoriteChampions: [],
  interests: [],
  createdAt: "2026-12-09T14:00:00Z",
  updatedAt: "2026-12-09T14:00:00Z",
};

beforeEach(() => {
  setAccessToken("tok");
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("getMyProfile", () => {
  it("returns the saved profile", async () => {
    const fetch = mockFetch(jsonResponse(200, { profile }));

    await expect(getMyProfile()).resolves.toEqual(profile);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/me/profile`);
    expect(call.method).toBe("GET");
    expect(call.headers.Authorization).toBe("Bearer tok");
  });

  it("returns null when the player has no profile yet", async () => {
    mockFetch(jsonResponse(200, { profile: null }));
    await expect(getMyProfile()).resolves.toBeNull();
  });

  it("throws registration_incomplete before sign-up is finished", async () => {
    mockFetch(jsonResponse(403, { error: "finish signing up first", code: "registration_incomplete" }));
    await expect(getMyProfile()).rejects.toMatchObject({ status: 403, code: "registration_incomplete" });
  });
});
