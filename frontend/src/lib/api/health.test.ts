import { afterEach, describe, expect, it, vi } from "vitest";
import { API_URL } from "./client";
import { getHealth } from "./health";
import { fetchCall, jsonResponse, mockFetch } from "./testUtils";

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("getHealth", () => {
  it("returns ok when the API and database are up", async () => {
    const fetch = mockFetch(jsonResponse(200, { status: "ok", database: "ok" }));

    await expect(getHealth()).resolves.toEqual({ status: "ok", database: "ok" });
    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/health`);
  });

  it("resolves with an error status when the database is down (503)", async () => {
    mockFetch(jsonResponse(503, { status: "error", database: "unreachable" }));
    await expect(getHealth()).resolves.toEqual({ status: "error", database: "unreachable" });
  });

  it("throws when the API can't be reached", async () => {
    mockFetch(new TypeError("Failed to fetch"));
    await expect(getHealth()).rejects.toMatchObject({ code: "network_error" });
  });
});
