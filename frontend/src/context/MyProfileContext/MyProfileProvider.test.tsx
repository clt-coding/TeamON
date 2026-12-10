import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { API_URL } from "../../lib/api";
import { fetchCall, jsonResponse, mockFetch } from "../../lib/api/testUtils";
import { renderWithProviders } from "../../test/renderWithProviders";
import { SignIn } from "../../test/SignIn";
import { testProfile } from "../../test/session";
import { useMyProfile } from "./useMyProfile";

function Probe() {
  const { status, player, saveEdits } = useMyProfile();
  return (
    <>
      <p>
        {status}:{player?.username ?? "none"}:{player?.rank ?? "-"}
      </p>
      {player && (
        <button onClick={() => saveEdits({ ...player, username: "edited", rank: "Iron I" })}>save</button>
      )}
    </>
  );
}

async function renderSignedIn() {
  await act(async () =>
    renderWithProviders(
      <>
        <SignIn />
        <Probe />
      </>,
    ),
  );
}

afterEach(() => vi.unstubAllGlobals());

describe("MyProfileProvider", () => {
  it("has no player while signed out", () => {
    renderWithProviders(<Probe />);
    expect(screen.getByText("signedOut:none:-")).toBeInTheDocument();
  });

  it("loads the signed-in player's profile", async () => {
    const fetch = mockFetch(jsonResponse(200, { profile: testProfile }));
    await renderSignedIn();
    expect(await screen.findByText("ready:kasia_top:Gold II")).toBeInTheDocument();
    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/me/profile`);
  });

  it("falls back to the account when the profile can't be loaded", async () => {
    mockFetch(jsonResponse(500, { error: "x", code: "internal_error" }));
    await renderSignedIn();
    expect(await screen.findByText("error:kasia_top:Unranked")).toBeInTheDocument();
  });

  it("applies saved edits and keeps them after a reload", async () => {
    mockFetch(jsonResponse(200, { profile: testProfile }), jsonResponse(200, { profile: testProfile }));
    await renderSignedIn();
    await userEvent.click(await screen.findByRole("button", { name: "save" }));
    expect(screen.getByText("ready:edited:Iron I")).toBeInTheDocument();
    expect(localStorage.getItem("teamon.profileEdits.u1")).toContain("edited");
  });
});
