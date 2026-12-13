import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
  applyToListing,
  decideApplication,
  getApplicationContact,
  listListingApplications,
  listMyApplications,
  withdrawApplication,
} from "./applications";
import { API_URL, setAccessToken } from "./client";
import { fetchCall, jsonResponse, mockFetch } from "./testUtils";
import type { Application, Listing, PublicPlayerProfile } from "./types";

const listingId = "5c0ffee0-0000-4000-8000-000000000002";

const application: Application = {
  id: "a1a1a1a1-0000-4000-8000-000000000003",
  listingId,
  applicantId: "8b6f0d2e-0000-4000-8000-000000000001",
  note: "Gram supportem",
  status: "PENDING",
  respondedAt: null,
  createdAt: "2026-12-12T14:00:00Z",
};

beforeEach(() => setAccessToken("token"));
afterEach(() => {
  setAccessToken(null);
  vi.unstubAllGlobals();
});

describe("applyToListing", () => {
  it("POSTs the note and returns the application", async () => {
    const fetch = mockFetch(jsonResponse(201, { application }));

    await expect(applyToListing(listingId, "Gram supportem")).resolves.toEqual(application);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/listings/${listingId}/applications`);
    expect(call.method).toBe("POST");
    expect(call.body).toEqual({ note: "Gram supportem" });
    expect(call.headers.Authorization).toBe("Bearer token");
  });

  it.each([undefined, "", "   "])("leaves out an empty note (%j)", async (note) => {
    const fetch = mockFetch(jsonResponse(201, { application: { ...application, note: null } }));
    await applyToListing(listingId, note);
    expect(fetchCall(fetch).body).toEqual({});
  });

  it.each([
    [400, "invalid_field"],
    [403, "own_listing"],
    [404, "not_found"],
    [409, "listing_closed"],
    [409, "discord_required"],
    [409, "already_applied"],
  ])("throws %i %s", async (status, code) => {
    mockFetch(jsonResponse(status, { error: "nope", code }));
    await expect(applyToListing(listingId)).rejects.toMatchObject({ status, code });
  });
});

describe("withdrawApplication", () => {
  it("POSTs to /withdraw without a body and returns the application", async () => {
    const withdrawn = { ...application, status: "WITHDRAWN", respondedAt: "2026-12-12T15:00:00Z" };
    const fetch = mockFetch(jsonResponse(200, { application: withdrawn }));

    await expect(withdrawApplication(application.id)).resolves.toEqual(withdrawn);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/applications/${application.id}/withdraw`);
    expect(call.method).toBe("POST");
    expect(call.body).toBeUndefined();
  });

  it.each([
    [403, "not_applicant"],
    [404, "not_found"],
    [409, "already_answered"],
  ])("throws %i %s", async (status, code) => {
    mockFetch(jsonResponse(status, { error: "nope", code }));
    await expect(withdrawApplication(application.id)).rejects.toMatchObject({ status, code });
  });
});

const profile: PublicPlayerProfile = {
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
  favoriteChampions: [],
  interests: [],
  avatarUrl: "/api/v1/avatars/av1",
  status: "ONLINE",
  createdAt: "2026-12-09T14:00:00Z",
  updatedAt: "2026-12-09T14:00:00Z",
};

const listing: Listing = {
  id: listingId,
  type: "DUO",
  title: "Duo na wieczór",
  description: "",
  roles: ["SUPPORT"],
  slots: 1,
  gameModes: ["SOLO_DUO"],
  minRank: null,
  maxRank: null,
  languages: [],
  commitment: "ONE_DAY",
  voiceRequired: false,
  status: "ACTIVE",
  closedAt: null,
  createdAt: "2026-12-12T13:00:00Z",
  updatedAt: "2026-12-12T13:00:00Z",
  author: profile,
};

describe("listMyApplications", () => {
  it("GETs the player's applications with full avatar URLs", async () => {
    const fetch = mockFetch(jsonResponse(200, { applications: [{ ...application, listing }] }));

    const list = await listMyApplications();

    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/me/applications`);
    expect(list[0]).toMatchObject({ id: application.id, listing: { id: listingId } });
    expect(list[0].listing.author.avatarUrl).toBe(`${API_URL}/api/v1/avatars/av1`);
  });

  it("sends the status filter", async () => {
    const fetch = mockFetch(jsonResponse(200, { applications: [] }));
    await expect(listMyApplications({ status: ["PENDING", "ACCEPTED"] })).resolves.toEqual([]);
    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/me/applications?status=PENDING,ACCEPTED`);
  });

  it("throws invalid_field for an unknown status", async () => {
    mockFetch(jsonResponse(400, { error: "nope", code: "invalid_field", field: "status" }));
    await expect(listMyApplications()).rejects.toMatchObject({ status: 400, code: "invalid_field", field: "status" });
  });
});

describe("listListingApplications", () => {
  it("GETs the applications to a listing with the applicants' full avatar URLs", async () => {
    const fetch = mockFetch(jsonResponse(200, { applications: [{ ...application, applicant: profile }] }));

    const list = await listListingApplications(listingId, { status: ["PENDING"] });

    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/listings/${listingId}/applications?status=PENDING`);
    expect(list[0].applicant).toMatchObject({ username: "nyxie", avatarUrl: `${API_URL}/api/v1/avatars/av1` });
  });

  it("leaves out an empty filter", async () => {
    const fetch = mockFetch(jsonResponse(200, { applications: [] }));
    await listListingApplications(listingId, { status: [] });
    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/listings/${listingId}/applications`);
  });

  it.each([
    [403, "not_owner"],
    [404, "not_found"],
  ])("throws %i %s", async (status, code) => {
    mockFetch(jsonResponse(status, { error: "nope", code }));
    await expect(listListingApplications(listingId)).rejects.toMatchObject({ status, code });
  });
});

describe("decideApplication", () => {
  it("PATCHes the decision and returns the application", async () => {
    const accepted = { ...application, status: "ACCEPTED", respondedAt: "2026-12-12T15:00:00Z" };
    const fetch = mockFetch(jsonResponse(200, { application: accepted }));

    await expect(decideApplication(application.id, "ACCEPTED")).resolves.toEqual(accepted);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/applications/${application.id}/decision`);
    expect(call.method).toBe("PATCH");
    expect(call.body).toEqual({ status: "ACCEPTED" });
  });

  it.each([
    [403, "not_owner"],
    [404, "not_found"],
    [409, "application_withdrawn"],
    [409, "already_answered"],
  ])("throws %i %s", async (status, code) => {
    mockFetch(jsonResponse(status, { error: "nope", code }));
    await expect(decideApplication(application.id, "REJECTED")).rejects.toMatchObject({ status, code });
  });
});

describe("getApplicationContact", () => {
  it("GETs the other side's Discord", async () => {
    const contact = { userId: profile.userId, username: "nyxie", discord: "nyx_tag" };
    const fetch = mockFetch(jsonResponse(200, { contact }));

    await expect(getApplicationContact(application.id)).resolves.toEqual(contact);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/applications/${application.id}/contact`);
    expect(call.method).toBe("GET");
  });

  it.each([
    [403, "not_participant"],
    [403, "not_accepted"],
    [404, "not_found"],
  ])("throws %i %s", async (status, code) => {
    mockFetch(jsonResponse(status, { error: "nope", code }));
    await expect(getApplicationContact(application.id)).rejects.toMatchObject({ status, code });
  });
});
