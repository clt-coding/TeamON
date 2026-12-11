import { act, fireEvent, renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { PRESENCE_TIMING, type PresenceStatus, type User } from "../../lib/api";
import { jsonResponse } from "../../lib/api/testUtils";
import { AuthProvider, useAuth } from "../AuthContext";
import { mockApi, testUser } from "../../test/session";
import { IDLE_AFTER_MS } from "./context";
import { StatusProvider } from "./StatusProvider";
import { useMyStatus } from "./useMyStatus";

const wrapper = ({ children }: { children: ReactNode }) => (
  <AuthProvider restore={false}>
    <StatusProvider>{children}</StatusProvider>
  </AuthProvider>
);

const presence = (presenceStatus: PresenceStatus) => () =>
  jsonResponse(200, { status: presenceStatus === "INVISIBLE" ? "OFFLINE" : presenceStatus, presenceStatus });

async function renderSignedIn(user: User = testUser) {
  const hook = renderHook(() => ({ auth: useAuth(), me: useMyStatus() }), { wrapper });
  await act(async () => hook.result.current.auth.signIn({ accessToken: "t", accessTokenExpiresAt: "", user }));
  return hook;
}

const wait = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

/** Bodies of the requests to `path`, oldest first. */
function sent(fetch: ReturnType<typeof mockApi>, path: string) {
  return fetch.mock.calls
    .filter(([url]) => String(url).endsWith(path))
    .map(([, init]) => JSON.parse(String(init?.body)) as unknown);
}
const heartbeats = (fetch: ReturnType<typeof mockApi>) => sent(fetch, "/me/heartbeat");
const saves = (fetch: ReturnType<typeof mockApi>) => sent(fetch, "/me/status");

beforeEach(() => void vi.useFakeTimers());
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

describe("StatusProvider: idle", () => {
  let fetch: ReturnType<typeof mockApi>;
  beforeEach(() => {
    fetch = mockApi({ "PUT /api/v1/me/status": presence("DND") });
  });

  it("starts online", async () => {
    const { result } = await renderSignedIn();
    expect(result.current.me.status).toBe("online");
    expect(result.current.me.selectedStatus).toBe("online");
  });

  it("switches to idle after 5 minutes without activity and back on activity", async () => {
    const { result } = await renderSignedIn();
    await wait(IDLE_AFTER_MS - 1000);
    expect(result.current.me.status).toBe("online");

    await wait(1000);
    expect(result.current.me.status).toBe("idle");
    expect(result.current.me.selectedStatus).toBe("online");

    await act(async () => void fireEvent.mouseMove(document));
    expect(result.current.me.status).toBe("online");
  });

  it("tells the API right away when the player goes idle and comes back", async () => {
    await renderSignedIn();
    await wait(IDLE_AFTER_MS - 1000);
    const before = heartbeats(fetch).length;
    await wait(1000);
    expect(heartbeats(fetch).slice(before)).toContainEqual({ idle: true });

    await act(async () => void fireEvent.mouseMove(document));
    expect(heartbeats(fetch).at(-1)).toEqual({ idle: false });
  });

  it("restarts the 5 minutes on every activity", async () => {
    const { result } = await renderSignedIn();
    await wait(IDLE_AFTER_MS - 1000);
    await act(async () => void fireEvent.keyDown(document, { key: "a" }));
    await wait(IDLE_AFTER_MS - 1000);
    expect(result.current.me.status).toBe("online");
  });

  it("leaves a status picked by hand alone", async () => {
    fetch = mockApi({ "POST /api/v1/me/heartbeat": presence("DND") });
    const { result } = await renderSignedIn();
    await wait(IDLE_AFTER_MS * 2);
    expect(result.current.me.status).toBe("dnd");
    expect(heartbeats(fetch)).not.toContainEqual({ idle: true });
  });

  it("does not go idle or send heartbeats while signed out", async () => {
    const { result } = renderHook(() => useMyStatus(), { wrapper });
    await wait(IDLE_AFTER_MS);
    expect(result.current.status).toBe("online");
    await act(async () => result.current.setStatus("dnd"));
    expect(result.current.status).toBe("online");
    expect(fetch).not.toHaveBeenCalled();
  });
});

describe("StatusProvider: heartbeat", () => {
  it("is sent at sign-in and then every minute", async () => {
    const fetch = mockApi();
    await renderSignedIn();
    expect(heartbeats(fetch)).toEqual([{ idle: false }]);
    await wait(PRESENCE_TIMING.heartbeatMs * 3);
    expect(heartbeats(fetch)).toHaveLength(4);
  });

  it("stops after signing out", async () => {
    const fetch = mockApi({ "POST /api/v1/auth/logout": () => jsonResponse(204) });
    const { result } = await renderSignedIn();
    await act(async () => result.current.auth.signOut());
    await wait(PRESENCE_TIMING.heartbeatMs * 3);
    expect(heartbeats(fetch)).toHaveLength(1);
  });

  it("isn't sent before the sign-up is finished", async () => {
    const fetch = mockApi();
    await renderSignedIn({ ...testUser, username: null, registrationComplete: false });
    await wait(PRESENCE_TIMING.heartbeatMs);
    expect(heartbeats(fetch)).toHaveLength(0);
  });

  it("keeps trying after an error, but not once the session is over", async () => {
    let status = 500;
    const fetch = mockApi({
      "POST /api/v1/me/heartbeat": () => jsonResponse(status, { error: "x", code: "x" }),
    });
    const { result } = await renderSignedIn();
    await wait(PRESENCE_TIMING.heartbeatMs);
    expect(heartbeats(fetch)).toHaveLength(2);
    expect(result.current.me.status).toBe("online");

    status = 401;
    await wait(PRESENCE_TIMING.heartbeatMs * 3);
    expect(heartbeats(fetch)).toHaveLength(3);
  });
});

describe("StatusProvider: the picked status", () => {
  it("is loaded from the API", async () => {
    mockApi({ "POST /api/v1/me/heartbeat": presence("INVISIBLE") });
    const { result } = await renderSignedIn();
    expect(result.current.me.selectedStatus).toBe("invisible");
    expect(result.current.me.status).toBe("invisible");
  });

  it.each([
    ["online", "ONLINE"],
    ["idle", "AWAY"],
    ["dnd", "DND"],
    ["invisible", "INVISIBLE"],
  ] as const)("saves %s as %s", async (picked, saved) => {
    const fetch = mockApi({ "PUT /api/v1/me/status": presence(saved) });
    const { result } = await renderSignedIn();
    await act(async () => result.current.me.setStatus(picked));
    expect(result.current.me.selectedStatus).toBe(picked);
    expect(saves(fetch)).toEqual([{ status: saved }]);
  });

  it("goes back to the previous one when it can't be saved", async () => {
    mockApi({ "PUT /api/v1/me/status": () => jsonResponse(500, { error: "x", code: "internal_error" }) });
    const { result } = await renderSignedIn();
    await act(async () => result.current.me.setStatus("dnd"));
    expect(result.current.me.selectedStatus).toBe("online");
  });

  it("keeps the last pick when an earlier one can't be saved", async () => {
    let calls = 0;
    mockApi({
      "PUT /api/v1/me/status": () =>
        ++calls === 1 ? jsonResponse(500, { error: "x", code: "internal_error" }) : presence("INVISIBLE")(),
    });
    const { result } = await renderSignedIn();
    await act(async () => {
      result.current.me.setStatus("dnd");
      result.current.me.setStatus("invisible");
    });
    expect(result.current.me.selectedStatus).toBe("invisible");
  });

  it("isn't overwritten by a heartbeat answered before it was saved", async () => {
    let save: (response: Response) => void = () => {};
    const saved = new Promise<Response>((resolve) => (save = resolve));
    const api = mockApi();
    vi.stubGlobal("fetch", (url: string, init?: RequestInit) =>
      String(url).endsWith("/me/status") ? saved : api(url, init),
    );
    const { result } = await renderSignedIn();
    act(() => void result.current.me.setStatus("dnd")); // not saved yet
    await wait(PRESENCE_TIMING.heartbeatMs); // answers ONLINE
    expect(result.current.me.selectedStatus).toBe("dnd");

    await act(async () => save(presence("DND")()));
    expect(result.current.me.selectedStatus).toBe("dnd");
  });

  it("isn't passed on to the next account", async () => {
    let next: PresenceStatus = "DND";
    mockApi({ "POST /api/v1/me/heartbeat": () => presence(next)() });
    const { result } = await renderSignedIn();
    expect(result.current.me.selectedStatus).toBe("dnd");

    await act(async () => result.current.auth.signOut());
    expect(result.current.me.selectedStatus).toBe("online");

    next = "AWAY";
    const user = { ...testUser, id: "u2" };
    await act(async () => result.current.auth.signIn({ accessToken: "t", accessTokenExpiresAt: "", user }));
    expect(result.current.me.selectedStatus).toBe("idle");
  });
});

it("useMyStatus throws outside the provider", () => {
  vi.spyOn(console, "error").mockImplementation(() => {});
  expect(() => renderHook(() => useMyStatus())).toThrow("useMyStatus must be used within a StatusProvider");
});
