import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { API_URL, setAccessToken } from "./client";
import { sendHeartbeat, setPresenceStatus } from "./presence";
import { fetchCall, jsonResponse, mockFetch } from "./testUtils";
import { PRESENCE_STATUSES } from "./types";

beforeEach(() => {
  setAccessToken("tok");
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("sendHeartbeat", () => {
  it.each([true, false])("posts idle = %s and returns the status", async (idle) => {
    const presence = { status: idle ? "AWAY" : "ONLINE", presenceStatus: "ONLINE" };
    const fetch = mockFetch(jsonResponse(200, presence));

    await expect(sendHeartbeat(idle)).resolves.toEqual(presence);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/me/heartbeat`);
    expect(call.method).toBe("POST");
    expect(call.body).toEqual({ idle });
    expect(call.headers.Authorization).toBe("Bearer tok");
  });

  it("throws the API's error", async () => {
    mockFetch(jsonResponse(403, { error: "finish signing up first", code: "registration_incomplete" }));
    await expect(sendHeartbeat(false)).rejects.toMatchObject({ status: 403, code: "registration_incomplete" });
  });

  it("can be aborted", async () => {
    const controller = new AbortController();
    const fetch = mockFetch(jsonResponse(200, { status: "ONLINE", presenceStatus: "ONLINE" }));
    await sendHeartbeat(false, controller.signal);
    expect(fetch.mock.calls[0][1]?.signal).toBe(controller.signal);
  });
});

describe("setPresenceStatus", () => {
  it.each(PRESENCE_STATUSES)("saves %s", async (status) => {
    const presence = { status: status === "INVISIBLE" ? "OFFLINE" : status, presenceStatus: status };
    const fetch = mockFetch(jsonResponse(200, presence));

    await expect(setPresenceStatus(status)).resolves.toEqual(presence);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/me/status`);
    expect(call.method).toBe("PUT");
    expect(call.body).toEqual({ status });
  });

  it("throws invalid_field for an unknown status", async () => {
    mockFetch(jsonResponse(400, { error: "must be one of …", code: "invalid_field", field: "status" }));
    await expect(setPresenceStatus("DND")).rejects.toMatchObject({ code: "invalid_field", field: "status" });
  });
});
