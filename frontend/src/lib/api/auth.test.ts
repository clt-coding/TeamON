import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { deleteAccount, getMe, loginWithPassword, logout, refresh, register, startEmailAuth, verifyEmailCode } from "./auth";
import { API_URL, apiCall, getAccessToken, setAccessToken } from "./client";
import { fetchCall, jsonResponse, mockFetch } from "./testUtils";
import type { AuthResponse, User } from "./types";

const user: User = {
  id: "8b6f0d2e-0000-4000-8000-000000000001",
  email: "player@teamon.test",
  username: null,
  role: "PLAYER",
  emailVerified: true,
  registrationComplete: false,
  createdAt: "2026-11-30T10:00:00Z",
};

const authResponse = (token: string, u: User = user): AuthResponse => ({
  accessToken: token,
  accessTokenExpiresAt: "2026-11-30T10:15:00Z",
  user: u,
});

beforeEach(() => {
  setAccessToken(null);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("startEmailAuth", () => {
  it("posts the email and a lower-case language, without a token", async () => {
    setAccessToken("tok");
    const fetch = mockFetch(jsonResponse(202, { status: "code_sent" }));

    await expect(startEmailAuth("player@teamon.test", "EN")).resolves.toBeUndefined();

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/auth/email/start`);
    expect(call.method).toBe("POST");
    expect(call.body).toEqual({ email: "player@teamon.test", language: "en" });
    expect(call.headers.Authorization).toBeUndefined();
  });

  it("defaults to Polish", async () => {
    const fetch = mockFetch(jsonResponse(202, { status: "code_sent" }));
    await startEmailAuth("player@teamon.test");
    expect(fetchCall(fetch).body.language).toBe("pl");
  });

  it("throws the API error, e.g. rate_limited", async () => {
    mockFetch(jsonResponse(429, { error: "too many codes requested", code: "rate_limited" }));
    await expect(startEmailAuth("player@teamon.test")).rejects.toMatchObject({ status: 429, code: "rate_limited" });
  });
});

describe("verifyEmailCode", () => {
  it("posts the code and stores the access token", async () => {
    const fetch = mockFetch(jsonResponse(200, authResponse("tok")));

    await expect(verifyEmailCode("player@teamon.test", "123456")).resolves.toEqual(authResponse("tok"));

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/auth/email/verify`);
    expect(call.body).toEqual({ email: "player@teamon.test", code: "123456" });
    expect(call.credentials).toBe("include");
    expect(getAccessToken()).toBe("tok");
  });

  it("keeps the old token when the code is wrong", async () => {
    mockFetch(jsonResponse(400, { error: "invalid or expired code", code: "invalid_code" }));
    await expect(verifyEmailCode("player@teamon.test", "000000")).rejects.toMatchObject({ code: "invalid_code" });
    expect(getAccessToken()).toBeNull();
  });
});

describe("loginWithPassword", () => {
  it("posts the credentials and stores the access token", async () => {
    const fetch = mockFetch(jsonResponse(200, authResponse("tok")));

    await loginWithPassword("player@teamon.test", "secret-pass");

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/auth/login`);
    expect(call.body).toEqual({ email: "player@teamon.test", password: "secret-pass" });
    expect(call.headers.Authorization).toBeUndefined();
    expect(getAccessToken()).toBe("tok");
  });
});

describe("register", () => {
  it("posts the form with the token and stores the new one", async () => {
    setAccessToken("before");
    const done = authResponse("after", { ...user, username: "faker", registrationComplete: true });
    const fetch = mockFetch(jsonResponse(200, done));
    const input = { username: "faker", password: "secret-pass", passwordConfirm: "secret-pass", birthDate: "2005-03-14" };

    await expect(register(input)).resolves.toEqual(done);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/auth/register`);
    expect(call.body).toEqual(input);
    expect(call.headers.Authorization).toBe("Bearer before");
    expect(getAccessToken()).toBe("after");
  });
});

describe("refresh", () => {
  it("relies on the cookie and stores the new token", async () => {
    const fetch = mockFetch(jsonResponse(200, authResponse("fresh")));

    await refresh();

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/auth/refresh`);
    expect(call.method).toBe("POST");
    expect(call.credentials).toBe("include");
    expect(call.headers.Authorization).toBeUndefined();
    expect(getAccessToken()).toBe("fresh");
  });

  it("throws invalid_session when signed out", async () => {
    mockFetch(jsonResponse(401, { error: "session expired", code: "invalid_session" }));
    await expect(refresh()).rejects.toMatchObject({ code: "invalid_session" });
  });

  it("is used by apiCall when the access token expires", async () => {
    setAccessToken("old");
    const fetch = mockFetch(
      jsonResponse(401, { error: "expired", code: "invalid_token" }),
      jsonResponse(200, authResponse("fresh")),
      jsonResponse(200, { ok: true }),
    );

    await expect(apiCall("/api/v1/something")).resolves.toEqual({ ok: true });

    expect(fetchCall(fetch, 1).url).toBe(`${API_URL}/api/v1/auth/refresh`);
    expect(fetchCall(fetch, 2).headers.Authorization).toBe("Bearer fresh");
  });
});

describe("logout", () => {
  it("posts logout and forgets the token", async () => {
    setAccessToken("tok");
    const fetch = mockFetch(jsonResponse(204));

    await logout();

    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/auth/logout`);
    expect(getAccessToken()).toBeNull();
  });

  it("forgets the token even when the request fails", async () => {
    setAccessToken("tok");
    mockFetch(new TypeError("Failed to fetch"));

    await expect(logout()).rejects.toMatchObject({ code: "network_error" });
    expect(getAccessToken()).toBeNull();
  });
});

describe("deleteAccount", () => {
  it("deletes the account and forgets the token", async () => {
    setAccessToken("tok");
    const fetch = mockFetch(jsonResponse(204));

    await expect(deleteAccount()).resolves.toBeUndefined();

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/me`);
    expect(call.method).toBe("DELETE");
    expect(call.headers.Authorization).toBe("Bearer tok");
    expect(getAccessToken()).toBeNull();
  });

  it("stays signed in when it fails", async () => {
    setAccessToken("tok");
    mockFetch(jsonResponse(500, { error: "something went wrong", code: "internal_error" }));

    await expect(deleteAccount()).rejects.toMatchObject({ code: "internal_error" });
    expect(getAccessToken()).toBe("tok");
  });

  it("is signed out when the account is already gone", async () => {
    setAccessToken("tok");
    mockFetch(
      jsonResponse(401, { error: "access token is invalid or expired", code: "invalid_token" }),
      jsonResponse(401, { error: "session expired", code: "invalid_session" }),
    );

    await expect(deleteAccount()).rejects.toMatchObject({ code: "invalid_token" });
    expect(getAccessToken()).toBeNull();
  });
});

describe("getMe", () => {
  it("returns the signed-in user", async () => {
    setAccessToken("tok");
    const fetch = mockFetch(jsonResponse(200, { user }));

    await expect(getMe()).resolves.toEqual(user);

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/me`);
    expect(call.method).toBe("GET");
    expect(call.headers.Authorization).toBe("Bearer tok");
  });
});
