import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { applyToListing, withdrawApplication } from "./applications";
import { API_URL, setAccessToken } from "./client";
import { fetchCall, jsonResponse, mockFetch } from "./testUtils";
import type { Application } from "./types";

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
