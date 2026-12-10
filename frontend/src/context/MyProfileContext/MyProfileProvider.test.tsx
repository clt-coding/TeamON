import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { API_URL } from "../../lib/api";
import { fetchCall, jsonResponse, mockFetch } from "../../lib/api/testUtils";
import { renderWithProviders } from "../../test/renderWithProviders";
import { SignIn } from "../../test/SignIn";
import { testProfile } from "../../test/session";
import type { ProfileEdits } from "../../lib/profile";
import { useMyProfile } from "./useMyProfile";

function Probe() {
  const { status, player, saveProfile } = useMyProfile();
  const edits: ProfileEdits = {
    age: 21,
    countryCode: "PL",
    bio: "Nowy opis",
    languages: ["PL"],
    positions: ["SUPPORT"],
    rank: "IRON",
    rankDivision: 1,
    voiceChat: true,
  };
  return (
    <>
      <p>
        {status}:{player?.username ?? "none"}:{player?.rank ?? "-"}:{player?.image ?? "-"}
      </p>
      {player && (
        <>
          <button onClick={() => saveProfile(edits, { type: "keep" }).catch(() => {})}>save</button>
          <button onClick={() => saveProfile(edits, { type: "remove" }).catch(() => {})}>remove photo</button>
        </>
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
    expect(screen.getByText("signedOut:none:-:-")).toBeInTheDocument();
  });

  it("loads the signed-in player's profile", async () => {
    const fetch = mockFetch(jsonResponse(200, { profile: testProfile }));
    await renderSignedIn();
    expect(await screen.findByText("ready:kasia_top:Gold II:/avatar-placeholder.svg")).toBeInTheDocument();
    expect(fetchCall(fetch).url).toBe(`${API_URL}/api/v1/me/profile`);
  });

  it("falls back to the account when the profile can't be loaded", async () => {
    mockFetch(jsonResponse(500, { error: "x", code: "internal_error" }));
    await renderSignedIn();
    expect(await screen.findByText("error:kasia_top:Unranked:/avatar-placeholder.svg")).toBeInTheDocument();
  });

  it("saves the edits to the API and shows the saved profile", async () => {
    const saved = { ...testProfile, bio: "Nowy opis", rank: "IRON", rankDivision: 1, positions: ["SUPPORT"] };
    const fetch = mockFetch(jsonResponse(200, { profile: testProfile }), jsonResponse(200, { profile: saved }));
    await renderSignedIn();
    await userEvent.click(await screen.findByRole("button", { name: "save" }));
    expect(await screen.findByText(/^ready:kasia_top:Iron I:/)).toBeInTheDocument();

    const put = fetchCall(fetch, 1);
    expect(put.url).toBe(`${API_URL}/api/v1/me/profile`);
    expect(put.method).toBe("PUT");
    expect(put.body).toMatchObject({ discord: "kasia", bio: "Nowy opis", voiceChat: "VOICE" });
  });

  it("removes the photo through the API", async () => {
    const withPhoto = { ...testProfile, avatarUrl: "/api/v1/avatars/a1" };
    const fetch = mockFetch(
      jsonResponse(200, { profile: withPhoto }),
      jsonResponse(200, { profile: withPhoto }),
      jsonResponse(204),
    );
    await renderSignedIn();
    expect(await screen.findByText(`ready:kasia_top:Gold II:${API_URL}/api/v1/avatars/a1`)).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "remove photo" }));
    expect(await screen.findByText("ready:kasia_top:Gold II:/avatar-placeholder.svg")).toBeInTheDocument();
    expect(fetchCall(fetch, 2)).toMatchObject({ url: `${API_URL}/api/v1/me/avatar`, method: "DELETE" });
  });
});
