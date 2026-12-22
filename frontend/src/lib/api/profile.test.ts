import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { API_URL, ApiError, setAccessToken } from "./client";
import { getMyProfile, getPlayerProfile, rankHasDivision, toProfileInput, updateMyProfile } from "./profile";
import { fetchCall, jsonResponse, mockFetch } from "./testUtils";
import { LOL_RANKS } from "./types";
import type { PlayerProfile, ProfileInput, PublicPlayerProfile } from "./types";

const profile: PlayerProfile = {
  userId: "8b6f0d2e-0000-4000-8000-000000000001",
  username: "nyxie",
  discord: "nyxie",
  riotId: "Nyx#EUW",
  countryCode: "PL",
  rank: "GOLD",
  rankDivision: 2,
  positions: ["MID", "TOP"],
  languages: ["PL", "EN"],
  gender: "UNSPECIFIED",
  birthDate: "2005-03-14",
  age: 21,
  yearsPlaying: 3,
  voiceChat: "ANY",
  playStyle: "CASUAL",
  lookingNow: true,
  bio: "Hej!",
  favoriteChampions: ["Lux"],
  interests: ["Anime"],
  avatarUrl: null,
  status: "OFFLINE",
  presenceStatus: "INVISIBLE",
  createdAt: "2026-12-09T14:00:00Z",
  updatedAt: "2026-12-09T14:00:00Z",
};

const input: ProfileInput = {
  discord: "nyxie",
  riotId: "Nyx#EUW",
  countryCode: "PL",
  rank: "GOLD",
  rankDivision: 2,
  positions: ["MID", "TOP"],
  languages: ["PL", "EN"],
  gender: "UNSPECIFIED",
  birthDate: "2005-03-14",
  yearsPlaying: 3,
  voiceChat: "ANY",
  playStyle: "CASUAL",
  lookingNow: true,
  bio: "Hej!",
  favoriteChampions: ["Lux"],
  interests: ["Anime"],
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

  it("makes the avatar path a full URL", async () => {
    mockFetch(jsonResponse(200, { profile: { ...profile, avatarUrl: "/api/v1/avatars/a1" } }));
    const got = await getMyProfile();
    expect(got?.avatarUrl).toBe(`${API_URL}/api/v1/avatars/a1`);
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

describe("updateMyProfile", () => {
  it("PUTs the editable fields and returns the saved profile", async () => {
    const fetch = mockFetch(jsonResponse(200, { profile }));

    await expect(updateMyProfile(input)).resolves.toEqual(profile);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/me/profile`);
    expect(call.method).toBe("PUT");
    expect(call.headers.Authorization).toBe("Bearer tok");
    expect(call.body).toEqual(input);
  });

  it("sends only the editable fields of a full profile, never the avatar", async () => {
    const fetch = mockFetch(jsonResponse(200, { profile: { ...profile, avatarUrl: "/api/v1/avatars/a3" } }));

    const saved = await updateMyProfile({ ...profile, bio: "Nowe bio", avatarUrl: "https://x/old.jpg" } as ProfileInput);

    expect(fetchCall(fetch).body).toEqual({ ...input, bio: "Nowe bio" });
    expect(saved.avatarUrl).toBe(`${API_URL}/api/v1/avatars/a3`);
  });

  it("throws invalid_field with the name of the invalid field", async () => {
    mockFetch(
      jsonResponse(400, { error: "you must be at least 13 years old", code: "invalid_field", field: "birthDate" }),
    );

    const err = await updateMyProfile({ ...input, birthDate: "2020-01-01" }).catch((e: unknown) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status: 400, code: "invalid_field", field: "birthDate", message: "you must be at least 13 years old" });
  });
});

describe("getPlayerProfile", () => {
  const pub: PublicPlayerProfile = { ...profile };
  delete (pub as Partial<PlayerProfile>).discord;
  delete (pub as Partial<PlayerProfile>).birthDate;
  delete (pub as Partial<PlayerProfile>).presenceStatus;

  it("returns the public profile", async () => {
    const fetch = mockFetch(jsonResponse(200, { profile: pub }));

    await expect(getPlayerProfile("nyxie")).resolves.toEqual(pub);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/players/nyxie`);
    expect(call.method).toBe("GET");
    expect(call.headers.Authorization).toBe("Bearer tok");
  });

  it("makes the avatar path a full URL", async () => {
    mockFetch(jsonResponse(200, { profile: { ...pub, avatarUrl: "/api/v1/avatars/a2" } }));
    await expect(getPlayerProfile("nyxie")).resolves.toEqual({ ...pub, avatarUrl: `${API_URL}/api/v1/avatars/a2` });
  });

  it("encodes the username in the path", async () => {
    const fetch = mockFetch(jsonResponse(200, { profile: pub }));
    await getPlayerProfile("a/b c");
    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/players/a%2Fb%20c`);
  });

  it("throws not_found for an unknown player", async () => {
    mockFetch(jsonResponse(404, { error: "player not found", code: "not_found" }));
    await expect(getPlayerProfile("nobody")).rejects.toMatchObject({ status: 404, code: "not_found" });
  });
});

describe("toProfileInput", () => {
  it("gives the API's defaults for a profile that was never saved", () => {
    expect(toProfileInput(null)).toEqual({
      discord: null,
      riotId: null,
      countryCode: null,
      rank: null,
      rankDivision: null,
      positions: [],
      languages: [],
      gender: "UNSPECIFIED",
      birthDate: null,
      yearsPlaying: null,
      voiceChat: "ANY",
      playStyle: "CASUAL",
      lookingNow: false,
      bio: null,
      favoriteChampions: [],
      interests: [],
    });
  });

  it("keeps only the editable fields, with copied lists", () => {
    const form = toProfileInput(profile);

    expect(form).toEqual(input);
    form.positions.push("SUPPORT");
    form.interests.push("Kawa");
    expect(profile.positions).toEqual(["MID", "TOP"]);
    expect(profile.interests).toEqual(["Anime"]);
  });
});

describe("rankHasDivision", () => {
  it("is true from IRON to DIAMOND only", () => {
    const withDivision = LOL_RANKS.filter(rankHasDivision);
    expect(withDivision).toEqual(["IRON", "BRONZE", "SILVER", "GOLD", "PLATINUM", "EMERALD", "DIAMOND"]);
    expect(rankHasDivision(null)).toBe(false);
  });
});
