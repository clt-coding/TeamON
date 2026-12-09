import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AVATAR_LIMITS, deleteAvatar, uploadAvatar } from "./avatar";
import { API_URL, ApiError, setAccessToken, setRefreshHandler } from "./client";
import { fetchCall, jsonResponse, mockFetch } from "./testUtils";

beforeEach(() => {
  setAccessToken("tok");
  setRefreshHandler(null);
});

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("uploadAvatar", () => {
  it("PUTs the image and the crop as a form and returns the full avatar URL", async () => {
    const fetch = mockFetch(jsonResponse(200, { avatarUrl: "/api/v1/avatars/new" }));
    const file = new File(["jpeg"], "me.jpg", { type: "image/jpeg" });

    await expect(uploadAvatar(file, { x: 10.5, y: 0, width: 300, height: 301 })).resolves.toBe(
      `${API_URL}/api/v1/avatars/new`,
    );

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/me/avatar`);
    expect(call.method).toBe("PUT");
    expect(call.headers.Authorization).toBe("Bearer tok");
    expect(call.headers["Content-Type"]).toBeUndefined();
    const form = call.form!;
    expect([form.get("x"), form.get("y"), form.get("width"), form.get("height")]).toEqual(["10.5", "0", "300", "301"]);
    const image = form.get("image") as File;
    expect(image.name).toBe("me.jpg");
    expect(await image.text()).toBe("jpeg");
  });

  it("sends no crop when there is none, and names a plain Blob", async () => {
    const fetch = mockFetch(jsonResponse(200, { avatarUrl: "/api/v1/avatars/new" }));

    await uploadAvatar(new Blob(["png"], { type: "image/png" }));

    const form = fetchCall(fetch).form!;
    expect(form.has("x")).toBe(false);
    expect((form.get("image") as File).name).toBe("avatar");
  });

  it("refuses a file over 10 MB without uploading it", async () => {
    const fetch = mockFetch();
    const big = new Blob([new Uint8Array(AVATAR_LIMITS.maxBytes + 1)]);

    const err = await uploadAvatar(big).catch((e: unknown) => e);

    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status: 413, code: "image_too_large" });
    expect(fetch).not.toHaveBeenCalled();
  });

  it.each([
    [415, "unsupported_image", undefined],
    [413, "image_too_large", undefined],
    [400, "invalid_field", "crop"],
  ])("throws %i %s", async (status, code, field) => {
    mockFetch(jsonResponse(status, { error: "nope", code, field }));
    await expect(uploadAvatar(new Blob(["x"]))).rejects.toMatchObject({ status, code, field });
  });

  it("sends the same form again after refreshing an expired token", async () => {
    setRefreshHandler(async () => setAccessToken("new"));
    const fetch = mockFetch(
      jsonResponse(401, { error: "expired", code: "invalid_token" }),
      jsonResponse(200, { avatarUrl: "/api/v1/avatars/new" }),
    );

    await uploadAvatar(new Blob(["x"]), { x: 0, y: 0, width: 64, height: 64 });

    expect(fetch).toHaveBeenCalledTimes(2);
    const retry = fetchCall(fetch, 1);
    expect(retry.headers.Authorization).toBe("Bearer new");
    expect(retry.form?.get("width")).toBe("64");
  });
});

describe("deleteAvatar", () => {
  it("DELETEs the avatar", async () => {
    const fetch = mockFetch(jsonResponse(204));

    await expect(deleteAvatar()).resolves.toBeUndefined();

    const call = fetchCall(fetch);
    expect(call.url).toBe(`${API_URL}/api/v1/me/avatar`);
    expect(call.method).toBe("DELETE");
  });
});
