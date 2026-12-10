import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import * as api from "../../lib/api";
import { ApiError, type User } from "../../lib/api";
import { AuthProvider } from "./AuthProvider";
import { useAuth } from "./useAuth";

vi.mock("../../lib/api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../lib/api")>();
  return { ...actual, refresh: vi.fn(), logout: vi.fn(), register: vi.fn(), updateMyProfile: vi.fn() };
});

const user: User = {
  id: "u1",
  email: "nyxie@example.com",
  username: "Nyxie",
  role: "PLAYER",
  emailVerified: true,
  registrationComplete: true,
  createdAt: "2026-12-01T00:00:00Z",
};

function Probe() {
  const auth = useAuth();
  return (
    <>
      <p>{auth.status}:{auth.user?.username ?? "none"}</p>
      <button onClick={() => auth.signIn({ accessToken: "t", accessTokenExpiresAt: "", user })}>sign in</button>
      <button onClick={() => auth.signOut()}>sign out</button>
      <button
        onClick={() =>
          auth.completeRegistration(
            { username: "Nyxie", password: "secret123", passwordConfirm: "secret123" },
            { discordTag: "nyxie", age: 22, country: "PL", languages: ["PL", "EN"] },
          )
        }
      >
        register
      </button>
    </>
  );
}

afterEach(() => vi.clearAllMocks());

describe("AuthProvider", () => {
  it("restores the session from the refresh cookie", async () => {
    vi.mocked(api.refresh).mockResolvedValueOnce({
      accessToken: "t",
      accessTokenExpiresAt: "2026-12-09T12:00:00Z",
      user,
    });
    render(<AuthProvider><Probe /></AuthProvider>);

    expect(screen.getByText("loading:none")).toBeInTheDocument();
    expect(await screen.findByText("signedIn:Nyxie")).toBeInTheDocument();
    expect(api.refresh).toHaveBeenCalledTimes(1);
  });

  it("is signed out when there is no session", async () => {
    vi.mocked(api.refresh).mockRejectedValueOnce(new ApiError(401, "invalid_session", "x"));
    render(<AuthProvider><Probe /></AuthProvider>);

    expect(await screen.findByText("signedOut:none")).toBeInTheDocument();
  });

  it("signs out even when the logout call fails", async () => {
    vi.mocked(api.logout).mockRejectedValueOnce(new ApiError(0, "network_error", "x"));
    render(<AuthProvider restore={false}><Probe /></AuthProvider>);

    fireEvent.click(screen.getByRole("button", { name: "sign in" }));
    expect(screen.getByText("signedIn:Nyxie")).toBeInTheDocument();

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "sign out" }));
    });
    expect(api.logout).toHaveBeenCalled();
    await waitFor(() => expect(screen.getByText("signedOut:none")).toBeInTheDocument());
  });

  it("saves the sign-up profile to the API", async () => {
    vi.mocked(api.register).mockResolvedValueOnce({ accessToken: "t", accessTokenExpiresAt: "", user });
    vi.mocked(api.updateMyProfile).mockResolvedValueOnce({} as api.PlayerProfile);
    render(<AuthProvider restore={false}><Probe /></AuthProvider>);

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "register" }));
    });
    expect(api.updateMyProfile).toHaveBeenCalledWith(
      expect.objectContaining({ discord: "nyxie", age: 22, countryCode: "PL", languages: ["PL", "EN"] }),
    );
    expect(screen.getByText("signedIn:Nyxie")).toBeInTheDocument();
  });

  it("still signs in when saving the sign-up profile fails", async () => {
    vi.mocked(api.register).mockResolvedValueOnce({ accessToken: "t", accessTokenExpiresAt: "", user });
    vi.mocked(api.updateMyProfile).mockRejectedValueOnce(new ApiError(0, "network_error", "x"));
    render(<AuthProvider restore={false}><Probe /></AuthProvider>);

    await act(async () => {
      fireEvent.click(screen.getByRole("button", { name: "register" }));
    });
    expect(screen.getByText("signedIn:Nyxie")).toBeInTheDocument();
    expect(localStorage.getItem("teamon.profile.u1")).toContain("nyxie");
  });
});
