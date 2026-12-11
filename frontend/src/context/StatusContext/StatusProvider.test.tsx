import { act, fireEvent, renderHook } from "@testing-library/react";
import type { ReactNode } from "react";
import { AuthProvider, useAuth } from "../AuthContext";
import { testUser } from "../../test/session";
import { IDLE_AFTER_MS, STATUS_STORAGE_KEY } from "./context";
import { StatusProvider } from "./StatusProvider";
import { useMyStatus } from "./useMyStatus";

const wrapper = ({ children }: { children: ReactNode }) => (
  <AuthProvider restore={false}>
    <StatusProvider>{children}</StatusProvider>
  </AuthProvider>
);

function renderSignedIn() {
  const hook = renderHook(() => ({ auth: useAuth(), me: useMyStatus() }), { wrapper });
  act(() => hook.result.current.auth.signIn({ accessToken: "t", accessTokenExpiresAt: "", user: testUser }));
  return hook;
}

describe("StatusProvider", () => {
  beforeEach(() => vi.useFakeTimers());
  afterEach(() => vi.useRealTimers());

  it("starts online", () => {
    const { result } = renderSignedIn();
    expect(result.current.me.status).toBe("online");
    expect(result.current.me.selectedStatus).toBe("online");
  });

  it("switches to idle after 5 minutes without activity and back on activity", () => {
    const { result } = renderSignedIn();
    act(() => vi.advanceTimersByTime(IDLE_AFTER_MS - 1000));
    expect(result.current.me.status).toBe("online");

    act(() => vi.advanceTimersByTime(1000));
    expect(result.current.me.status).toBe("idle");
    expect(result.current.me.selectedStatus).toBe("online");

    act(() => void fireEvent.mouseMove(document));
    expect(result.current.me.status).toBe("online");
  });

  it("restarts the 5 minutes on every activity", () => {
    const { result } = renderSignedIn();
    act(() => vi.advanceTimersByTime(IDLE_AFTER_MS - 1000));
    act(() => void fireEvent.keyDown(document, { key: "a" }));
    act(() => vi.advanceTimersByTime(IDLE_AFTER_MS - 1000));
    expect(result.current.me.status).toBe("online");
  });

  it("leaves a status picked by hand alone", () => {
    const { result } = renderSignedIn();
    act(() => result.current.me.setStatus("dnd"));
    act(() => vi.advanceTimersByTime(IDLE_AFTER_MS * 2));
    expect(result.current.me.status).toBe("dnd");
  });

  it("does not go idle while signed out", () => {
    const { result } = renderHook(() => useMyStatus(), { wrapper });
    act(() => vi.advanceTimersByTime(IDLE_AFTER_MS));
    expect(result.current.status).toBe("online");
  });

  it("remembers the picked status (mocked until the backend saves it)", () => {
    const first = renderSignedIn();
    act(() => first.result.current.me.setStatus("invisible"));
    expect(localStorage.getItem(STATUS_STORAGE_KEY)).toBe("invisible");
    first.unmount();

    const { result } = renderSignedIn();
    expect(result.current.me.status).toBe("invisible");
  });

  it("throws outside the provider", () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    expect(() => renderHook(() => useMyStatus())).toThrow(
      "useMyStatus must be used within a StatusProvider",
    );
  });
});
