import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { API_URL, setAccessToken } from "./client";
import {
  closeListing,
  createListing,
  deleteListing,
  getListing,
  listListings,
  listMyListings,
  patchListing,
  toListingInput,
  updateListing,
} from "./listings";
import { fetchCall, jsonResponse, mockFetch } from "./testUtils";
import type { Listing, ListingInput, PublicPlayerProfile } from "./types";

const author: PublicPlayerProfile = {
  userId: "8b6f0d2e-0000-4000-8000-000000000001",
  username: "nyxie",
  riotId: "Nyx#EUW",
  countryCode: "PL",
  rank: "GOLD",
  rankDivision: 2,
  positions: ["MID"],
  languages: ["PL"],
  gender: "UNSPECIFIED",
  age: null,
  yearsPlaying: null,
  voiceChat: "ANY",
  playStyle: "CASUAL",
  lookingNow: true,
  bio: null,
  favoriteChampions: ["Lux"],
  interests: [],
  avatarUrl: "/api/v1/avatars/av1",
  status: "ONLINE",
  createdAt: "2026-12-09T14:00:00Z",
  updatedAt: "2026-12-09T14:00:00Z",
};

const input: ListingInput = {
  type: "TEAM",
  title: "Szukamy junglera",
  description: "Gramy wieczorami",
  roles: ["JUNGLE", "TOP"],
  slots: 2,
  gameModes: ["FLEX"],
  minRank: "SILVER",
  maxRank: null,
  languages: ["PL"],
  commitment: "PERMANENT",
  voiceRequired: true,
};

const listing: Listing = {
  ...input,
  id: "5c0ffee0-0000-4000-8000-000000000002",
  status: "ACTIVE",
  closedAt: null,
  createdAt: "2026-12-09T15:00:00Z",
  updatedAt: "2026-12-09T15:00:00Z",
  author,
};

/** The listing as lib/api returns it: the avatar has the API's base URL. */
const withFullAvatar: Listing = { ...listing, author: { ...author, avatarUrl: `${API_URL}/api/v1/avatars/av1` } };

beforeEach(() => {
  setAccessToken("tok");
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("listListings", () => {
  it("GETs the first page without filters", async () => {
    const fetch = mockFetch(jsonResponse(200, { listings: [listing], nextCursor: "c1" }));

    await expect(listListings()).resolves.toEqual({ listings: [withFullAvatar], nextCursor: "c1" });

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/listings`);
    expect(call.method).toBe("GET");
    expect(call.headers.Authorization).toBe("Bearer tok");
  });

  it("sends the filters as query parameters, lists comma-separated", async () => {
    const fetch = mockFetch(jsonResponse(200, { listings: [], nextCursor: null }));

    await listListings({
      type: "DUO",
      gameModes: ["SOLO_DUO", "FLEX"],
      roles: [],
      minRank: "GOLD",
      language: "",
      voiceRequired: false,
      champions: ["Kai'Sa", "Lux"],
      q: "wieczór & noc",
      author: "nyxie",
      sort: "OLDEST",
      limit: 10,
      cursor: "c1",
    });

    const url = new URL(fetchCall(fetch).url);
    expect(url.pathname).toBe("/api/v1/listings");
    expect(Object.fromEntries(url.searchParams)).toEqual({
      type: "DUO",
      gameModes: "SOLO_DUO,FLEX",
      minRank: "GOLD",
      voiceRequired: "false",
      champions: "Kai'Sa,Lux",
      q: "wieczór & noc",
      author: "nyxie",
      sort: "OLDEST",
      limit: "10",
      cursor: "c1",
    });
  });

  it("throws invalid_field for a bad filter", async () => {
    mockFetch(jsonResponse(400, { error: "must be between 1 and 50", code: "invalid_field", field: "limit" }));
    await expect(listListings({ limit: 99 })).rejects.toMatchObject({ code: "invalid_field", field: "limit" });
  });
});

describe("listMyListings", () => {
  it("GETs the player's own listings with a status filter", async () => {
    const fetch = mockFetch(jsonResponse(200, { listings: [{ ...listing, author: { ...author, avatarUrl: null } }], nextCursor: null }));

    const page = await listMyListings({ status: ["CLOSED"] });

    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/me/listings?status=CLOSED`);
    expect(page.listings[0].author.avatarUrl).toBeNull();
    expect(page.nextCursor).toBeNull();
  });

  it("has no query without filters", async () => {
    const fetch = mockFetch(jsonResponse(200, { listings: [], nextCursor: null }));
    await listMyListings();
    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/me/listings`);
  });
});

describe("getListing", () => {
  it("GETs one listing by its encoded id", async () => {
    const fetch = mockFetch(jsonResponse(200, { listing }));

    await expect(getListing("a/b")).resolves.toEqual(withFullAvatar);

    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/listings/a%2Fb`);
  });

  it("throws not_found for an unknown listing", async () => {
    mockFetch(jsonResponse(404, { error: "listing not found", code: "not_found" }));
    await expect(getListing("x")).rejects.toMatchObject({ status: 404, code: "not_found" });
  });
});

describe("createListing", () => {
  it("POSTs only the editable fields", async () => {
    const fetch = mockFetch(jsonResponse(201, { listing }));

    await expect(createListing({ ...listing } as ListingInput)).resolves.toEqual(withFullAvatar);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/listings`);
    expect(call.method).toBe("POST");
    expect(call.body).toEqual(input);
  });

  it.each([
    [409, "profile_required"],
    [409, "discord_required"],
    [409, "too_many_listings"],
    [400, "invalid_field"],
  ])("throws %i %s", async (status, code) => {
    mockFetch(jsonResponse(status, { error: "nope", code }));
    await expect(createListing(input)).rejects.toMatchObject({ status, code });
  });
});

describe("updateListing", () => {
  it("PUTs every editable field", async () => {
    const fetch = mockFetch(jsonResponse(200, { listing }));

    await expect(updateListing(listing.id, input)).resolves.toEqual(withFullAvatar);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/listings/${listing.id}`);
    expect(call.method).toBe("PUT");
    expect(call.body).toEqual(input);
  });

  it.each([
    [403, "not_owner"],
    [409, "listing_closed"],
  ])("throws %i %s", async (status, code) => {
    mockFetch(jsonResponse(status, { error: "nope", code }));
    await expect(updateListing(listing.id, input)).rejects.toMatchObject({ status, code });
  });
});

describe("patchListing", () => {
  it("PATCHes only the given fields, keeping null", async () => {
    const fetch = mockFetch(jsonResponse(200, { listing }));

    await expect(patchListing(listing.id, { title: "Nowy tytuł", maxRank: null })).resolves.toEqual(withFullAvatar);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/listings/${listing.id}`);
    expect(call.method).toBe("PATCH");
    expect(call.body).toEqual({ title: "Nowy tytuł", maxRank: null });
  });

  it("leaves out undefined and non-editable fields", async () => {
    const fetch = mockFetch(jsonResponse(200, { listing }));
    const changes = { ...listing, title: undefined, slots: 3 };

    await patchListing(listing.id, changes);

    const expected: Partial<ListingInput> = { ...input, slots: 3 };
    delete expected.title;
    expect(fetchCall(fetch).body).toEqual(expected);
  });

  it.each([
    [400, "invalid_field"],
    [403, "not_owner"],
    [409, "listing_closed"],
  ])("throws %i %s", async (status, code) => {
    mockFetch(jsonResponse(status, { error: "nope", code }));
    await expect(patchListing(listing.id, { slots: 2 })).rejects.toMatchObject({ status, code });
  });
});

describe("closeListing and deleteListing", () => {
  it("POSTs to /close and returns the closed listing", async () => {
    const closed = { ...listing, status: "CLOSED", closedAt: "2026-12-09T16:00:00Z" };
    const fetch = mockFetch(jsonResponse(200, { listing: closed }));

    await expect(closeListing(listing.id)).resolves.toMatchObject({ status: "CLOSED" });

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/listings/${listing.id}/close`);
    expect(call.method).toBe("POST");
  });

  it("DELETEs a listing", async () => {
    const fetch = mockFetch(jsonResponse(204));

    await expect(deleteListing(listing.id)).resolves.toBeUndefined();

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/listings/${listing.id}`);
    expect(call.method).toBe("DELETE");
  });

  it.each([
    [403, "not_owner"],
    [404, "not_found"],
  ])("deleteListing throws %i %s", async (status, code) => {
    mockFetch(jsonResponse(status, { error: "nope", code }));
    await expect(deleteListing(listing.id)).rejects.toMatchObject({ status, code });
  });
});

describe("toListingInput", () => {
  it("gives the API's defaults for a new listing", () => {
    expect(toListingInput(null)).toEqual({
      type: "DUO",
      title: "",
      description: "",
      roles: [],
      slots: 1,
      gameModes: [],
      minRank: null,
      maxRank: null,
      languages: [],
      commitment: "ONE_DAY",
      voiceRequired: false,
    });
  });

  it("keeps only the editable fields, with copied lists", () => {
    const form = toListingInput(listing);

    expect(form).toEqual(input);
    form.roles.push("SUPPORT");
    form.gameModes.push("ARAM");
    form.languages.push("EN");
    expect(listing.roles).toEqual(["JUNGLE", "TOP"]);
    expect(listing.gameModes).toEqual(["FLEX"]);
    expect(listing.languages).toEqual(["PL"]);
  });
});
