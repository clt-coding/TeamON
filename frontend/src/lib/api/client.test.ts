import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { API_URL, ApiError, apiCall, apiUrl, getAccessToken, setAccessToken, setRefreshHandler } from "./client";
import { fetchCall, jsonResponse, mockFetch } from "./testUtils";

beforeEach(() => {
  setAccessToken(null);
  setRefreshHandler(null);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("apiCall", () => {
  it("has a base URL without a trailing slash", () => {
    expect(API_URL).toMatch(/^https?:\/\/[^/]+.*[^/]$/);
  });

  it("sends a GET with cookies and returns the JSON body", async () => {
    const fetch = mockFetch(jsonResponse(200, { ok: true }));

    await expect(apiCall("/api/v1/thing")).resolves.toEqual({ ok: true });

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/thing`);
    expect(call.method).toBe("GET");
    expect(call.credentials).toBe("include");
    expect(call.headers.Accept).toBe("application/json");
    expect(call.headers["Content-Type"]).toBeUndefined();
    expect(call.body).toBeUndefined();
  });

  it("sends the body as JSON", async () => {
    const fetch = mockFetch(jsonResponse(200, {}));

    await apiCall("/x", { method: "POST", body: { a: 1 } });

    const call = fetchCall(fetch);
    expect(call.method).toBe("POST");
    expect(call.headers["Content-Type"]).toBe("application/json");
    expect(call.body).toEqual({ a: 1 });
  });

  it("sends FormData as it is, letting the browser set Content-Type", async () => {
    const fetch = mockFetch(jsonResponse(200, {}));
    const form = new FormData();
    form.set("x", "1");

    await apiCall("/upload", { method: "PUT", body: form });

    const call = fetchCall(fetch);
    expect(call.form).toBe(form);
    expect(call.headers["Content-Type"]).toBeUndefined();
  });

  it("returns undefined for an empty body (204)", async () => {
    mockFetch(jsonResponse(204));
    await expect(apiCall("/x", { method: "POST" })).resolves.toBeUndefined();
  });

  it("returns undefined for a body that isn't JSON", async () => {
    mockFetch(new Response("not json", { status: 200 }));
    await expect(apiCall("/x")).resolves.toBeUndefined();
  });

  it("sends the access token unless auth is off", async () => {
    setAccessToken("tok");
    const fetch = mockFetch(jsonResponse(200, {}), jsonResponse(200, {}));

    await apiCall("/private");
    await apiCall("/public", { auth: false });

    expect(fetchCall(fetch, 0).headers.Authorization).toBe("Bearer tok");
    expect(fetchCall(fetch, 1).headers.Authorization).toBeUndefined();
  });

  it("sends no Authorization header without a token", async () => {
    const fetch = mockFetch(jsonResponse(200, {}));
    await apiCall("/private");
    expect(fetchCall(fetch).headers.Authorization).toBeUndefined();
  });

  it("throws ApiError with the API's code and message", async () => {
    mockFetch(jsonResponse(429, { error: "too many requests", code: "rate_limited" }));

    const err = await apiCall("/x").catch((e: unknown) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ name: "ApiError", status: 429, code: "rate_limited", message: "too many requests" });
    expect((err as ApiError).field).toBeUndefined();
  });

  it("keeps the invalid field's name of an invalid_field error", async () => {
    mockFetch(jsonResponse(400, { error: "must look like Name#TAG", code: "invalid_field", field: "riotId" }));
    await expect(apiCall("/x")).rejects.toMatchObject({ status: 400, code: "invalid_field", field: "riotId" });
  });

  it("ignores a field that isn't a string", async () => {
    mockFetch(jsonResponse(400, { error: "bad", code: "invalid_field", field: 7 }));
    await expect(apiCall("/x")).rejects.toMatchObject({ code: "invalid_field", field: undefined });
  });

  it("falls back to http_<status> when the error body isn't the API's", async () => {
    mockFetch(new Response("<html>bad gateway</html>", { status: 502, statusText: "Bad Gateway" }));
    await expect(apiCall("/x")).rejects.toMatchObject({ status: 502, code: "http_502", message: "Bad Gateway" });
  });

  it("uses a generic message when there is no status text", async () => {
    mockFetch(jsonResponse(500, { code: 42 }));
    await expect(apiCall("/x")).rejects.toMatchObject({ code: "http_500", message: "request failed" });
  });

  it("turns a network failure into ApiError network_error", async () => {
    mockFetch(new TypeError("Failed to fetch"));
    await expect(apiCall("/x")).rejects.toMatchObject({ status: 0, code: "network_error" });
  });

  it("rethrows the abort error when the caller aborts", async () => {
    const controller = new AbortController();
    controller.abort();
    const abort = new DOMException("aborted", "AbortError");
    mockFetch(abort);

    await expect(apiCall("/x", { signal: controller.signal })).rejects.toBe(abort);
  });
});

describe("apiCall token refresh", () => {
  const expired = () => jsonResponse(401, { error: "access token is invalid or expired", code: "invalid_token" });

  it("refreshes an expired token once and retries", async () => {
    setAccessToken("old");
    const handler = vi.fn(async () => setAccessToken("new"));
    setRefreshHandler(handler);
    const fetch = mockFetch(expired(), jsonResponse(200, { ok: 1 }));

    await expect(apiCall("/private")).resolves.toEqual({ ok: 1 });

    expect(handler).toHaveBeenCalledTimes(1);
    expect(fetchCall(fetch, 0).headers.Authorization).toBe("Bearer old");
    expect(fetchCall(fetch, 1).headers.Authorization).toBe("Bearer new");
  });

  it("shares one refresh between parallel requests", async () => {
    setAccessToken("old");
    const handler = vi.fn(async () => setAccessToken("new"));
    setRefreshHandler(handler);
    mockFetch(expired(), expired(), jsonResponse(200, 1), jsonResponse(200, 2));

    await expect(Promise.all([apiCall("/a"), apiCall("/b")])).resolves.toEqual([1, 2]);
    expect(handler).toHaveBeenCalledTimes(1);
  });

  it("clears the token and throws the original error when refresh fails", async () => {
    setAccessToken("old");
    setRefreshHandler(() => Promise.reject(new Error("signed out")));
    const fetch = mockFetch(expired());

    await expect(apiCall("/private")).rejects.toMatchObject({ code: "invalid_token" });
    expect(getAccessToken()).toBeNull();
    expect(fetch).toHaveBeenCalledTimes(1);
  });

  it("doesn't retry without a refresh handler", async () => {
    const fetch = mockFetch(expired());
    await expect(apiCall("/private")).rejects.toMatchObject({ code: "invalid_token" });
    expect(fetch).toHaveBeenCalledTimes(1);
  });

  it("doesn't refresh for public calls or other 401s", async () => {
    const handler = vi.fn(async () => undefined);
    setRefreshHandler(handler);
    mockFetch(expired(), jsonResponse(401, { error: "bad", code: "invalid_credentials" }));

    await expect(apiCall("/public", { auth: false })).rejects.toMatchObject({ code: "invalid_token" });
    await expect(apiCall("/private")).rejects.toMatchObject({ code: "invalid_credentials" });
    expect(handler).not.toHaveBeenCalled();
  });

  it("refreshes at most once per request", async () => {
    setRefreshHandler(async () => undefined);
    const fetch = mockFetch(expired(), expired());

    await expect(apiCall("/private")).rejects.toMatchObject({ code: "invalid_token" });
    expect(fetch).toHaveBeenCalledTimes(2);
  });
});

describe("apiUrl", () => {
  it("puts the API's base URL before a path", () => {
    expect(apiUrl("/api/v1/avatars/a")).toBe(`${API_URL}/api/v1/avatars/a`);
  });

  it("keeps a full URL", () => {
    expect(apiUrl("https://cdn.example.com/a.jpg")).toBe("https://cdn.example.com/a.jpg");
    expect(apiUrl("HTTP://x/a")).toBe("HTTP://x/a");
  });
});
