import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { players } from "../../data/players.mock";
import { renderWithProviders } from "../../test/renderWithProviders";
import { API_URL } from "../../lib/api";
import { jsonResponse } from "../../lib/api/testUtils";
import { mockApi, mockSession, testListing, testProfile } from "../../test/session";
import { ProfilePage } from "./ProfilePage";

function renderAt(path: string, { signedIn = false } = {}) {
  renderWithProviders(
    <Routes>
      <Route path="/profile/:username" element={<ProfilePage />} />
      <Route path="/dashboard" element={<p>Dashboard route</p>} />
      <Route path="/auth" element={<p>Auth route</p>} />
    </Routes>,
    { initialEntries: [path], restoreSession: signedIn },
  );
}

async function renderMyProfile() {
  mockSession();
  renderAt("/profile/me", { signedIn: true });
  expect(screen.getByText("Wczytywanie profilu…")).toBeInTheDocument();
  await screen.findByRole("heading", { level: 1 });
}

afterEach(() => vi.unstubAllGlobals());

describe("ProfilePage", () => {
  it("shows another player's profile: about me, League of Legends, listings", () => {
    const player = players[1]; // Vexon: 24, PL, Jungle, Emerald II, Discord
    renderAt(`/profile/${player.username}`);
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent(player.username);

    const about = screen.getByRole("region", { name: "O mnie" });
    expect(within(about).getByText("24")).toBeInTheDocument();
    expect(within(about).getByText(/Polska/)).toBeInTheDocument();
    expect(within(about).getByText("Polski, Angielski")).toBeInTheDocument();
    expect(within(about).getByText(player.bio)).toBeInTheDocument();
    for (const interest of player.interests) {
      expect(within(about).getByText(interest)).toBeInTheDocument();
    }
    expect(within(about).getByText("League of Legends")).toBeInTheDocument();
    expect(within(about).queryByText(/3100/)).not.toBeInTheDocument();

    const lol = screen.getByRole("region", { name: "League of Legends" });
    expect(within(lol).getByText("Jungle")).toBeInTheDocument();
    expect(within(lol).getByText("Emerald II")).toBeInTheDocument();
    expect(within(lol).getByText("Tak")).toBeInTheDocument();

    expect(screen.getByRole("heading", { name: "Otwarte ogłoszenia" })).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Edytuj profil/ })).not.toBeInTheDocument();
  });

  it("sends a signed-out visitor of /profile/me to sign in", () => {
    renderAt("/profile/me");
    expect(screen.getByText("Auth route")).toBeInTheDocument();
  });

  it("shows the signed-in player's real profile, not the mock", async () => {
    await renderMyProfile();
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent(/^kasia_top$/);
    expect(screen.getByText("Toplanerka z Gdańska.")).toBeInTheDocument();
    expect(within(screen.getByRole("region", { name: "League of Legends" })).getByText("Gold II")).toBeInTheDocument();
    expect(screen.getByText("MÓJ PROFIL")).toBeInTheDocument();
    expect(screen.queryByText("Nyxie")).not.toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Twoje ogłoszenia" })).toBeInTheDocument();
    expect(screen.getByText("Nie masz jeszcze żadnych ogłoszeń.")).toBeInTheDocument();
  });

  it("lists my own active listings from the API", async () => {
    const fetch = mockApi({
      "GET /api/v1/me/listings": () => jsonResponse(200, { listings: [testListing], nextCursor: null }),
    });
    renderAt("/profile/me", { signedIn: true });
    expect(await screen.findByRole("heading", { name: testListing.title })).toBeInTheDocument();
    expect(screen.getByText(testListing.description)).toBeInTheDocument();
    expect(screen.queryByText("Nie masz jeszcze żadnych ogłoszeń.")).not.toBeInTheDocument();
    expect(fetch.mock.calls.some(([url]) => String(url) === `${API_URL}/api/v1/me/listings?status=ACTIVE`)).toBe(true);
  });

  it("shows the edit button only on my own profile", async () => {
    await renderMyProfile();
    expect(screen.getByRole("button", { name: /Edytuj profil/ })).toBeInTheDocument();
  });

  it("loads another player's profile from the API", async () => {
    const fetch = mockApi({
      "GET /api/v1/players/zoria": () =>
        jsonResponse(200, {
          profile: { ...testProfile, userId: "u2", username: "zoria", bio: "Jungle main.", rank: "MASTER", rankDivision: null },
        }),
    });
    renderAt("/profile/zoria", { signedIn: true });
    expect(await screen.findByRole("heading", { level: 1 })).toHaveTextContent(/^zoria$/);
    expect(screen.getByText("PROFIL GRACZA")).toBeInTheDocument();
    expect(screen.getByText("Jungle main.")).toBeInTheDocument();
    expect(within(screen.getByRole("region", { name: "League of Legends" })).getByText("Master")).toBeInTheDocument();
    expect(screen.getByText("Ten gracz nie ma jeszcze ogłoszeń.")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Edytuj profil/ })).not.toBeInTheDocument();
    expect(fetch.mock.calls.some(([url]) => String(url) === `${API_URL}/api/v1/players/zoria`)).toBe(true);
  });

  it("falls back to the mock player when the API has no such profile", async () => {
    mockApi();
    renderAt("/profile/Vexon", { signedIn: true });
    expect(await screen.findByRole("heading", { level: 1 })).toHaveTextContent("Vexon");
    expect(screen.queryByRole("button", { name: /Edytuj profil/ })).not.toBeInTheDocument();
  });

  it("saves edits to the API and shows them right away", async () => {
    const fetch = mockApi({
      "PUT /api/v1/me/profile": (init) => {
        const body = JSON.parse(String(init.body));
        return jsonResponse(200, { profile: { ...testProfile, ...body } });
      },
    });
    renderAt("/profile/me", { signedIn: true });
    await userEvent.click(await screen.findByRole("button", { name: /Edytuj profil/ }));
    const dialog = screen.getByRole("dialog", { name: "Edytuj profil" });
    await userEvent.clear(within(dialog).getByLabelText("Opis"));
    await userEvent.type(within(dialog).getByLabelText("Opis"), "Teraz gram mida.");
    await userEvent.click(within(dialog).getByRole("button", { name: "Zapisz zmiany" }));

    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(screen.getByText("Teraz gram mida.")).toBeInTheDocument();

    const put = fetch.mock.calls.find(([, init]) => init?.method === "PUT");
    expect(String(put?.[0])).toBe(`${API_URL}/api/v1/me/profile`);
    // The whole profile is sent, so fields the form doesn't show (Discord) stay.
    expect(JSON.parse(String(put?.[1]?.body))).toMatchObject({
      bio: "Teraz gram mida.",
      discord: "kasia",
      positions: ["TOP", "MID"],
      rank: "GOLD",
      rankDivision: 2,
      voiceChat: "VOICE",
    });
  });

  it("uploads a new photo and shows it", async () => {
    URL.createObjectURL = vi.fn(() => "blob:preview");
    URL.revokeObjectURL = vi.fn();
    const fetch = mockApi({
      "PUT /api/v1/me/profile": () => jsonResponse(200, { profile: testProfile }),
      "PUT /api/v1/me/avatar": () => jsonResponse(200, { avatarUrl: "/api/v1/avatars/a1" }),
    });
    renderAt("/profile/me", { signedIn: true });
    await userEvent.click(await screen.findByRole("button", { name: /Edytuj profil/ }));
    await userEvent.upload(
      screen.getByLabelText("Zmień zdjęcie", { selector: "input" }),
      new File(["x"], "me.png", { type: "image/png" }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Zapisz zmiany" }));

    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(screen.getByAltText("Zdjęcie profilowe kasia_top")).toHaveAttribute("src", `${API_URL}/api/v1/avatars/a1`);
    const upload = fetch.mock.calls.find(([url]) => String(url).endsWith("/api/v1/me/avatar"));
    expect(upload?.[1]?.body).toBeInstanceOf(FormData);
  });

  it("keeps the form open when the API refuses the save", async () => {
    mockApi({
      "PUT /api/v1/me/profile": () =>
        jsonResponse(400, { error: "bio too long", code: "invalid_field", field: "bio" }),
    });
    renderAt("/profile/me", { signedIn: true });
    await userEvent.click(await screen.findByRole("button", { name: /Edytuj profil/ }));
    await userEvent.type(screen.getByLabelText("Opis"), "!");
    await userEvent.click(screen.getByRole("button", { name: "Zapisz zmiany" }));

    expect(await screen.findByText("Popraw tę wartość")).toBeInTheDocument();
    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.getByText("Toplanerka z Gdańska.")).toBeInTheDocument();
  });

  it("throws changes away on cancel", async () => {
    await renderMyProfile();
    await userEvent.click(screen.getByRole("button", { name: /Edytuj profil/ }));
    await userEvent.clear(screen.getByLabelText("Opis"));
    await userEvent.type(screen.getByLabelText("Opis"), "Inny opis");
    await userEvent.click(screen.getByRole("button", { name: "Anuluj" }));

    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(screen.getByText("Toplanerka z Gdańska.")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: /Edytuj profil/ }));
    expect(screen.getByLabelText("Opis")).toHaveValue("Toplanerka z Gdańska.");
  });

  it("keeps the form open with errors for invalid input", async () => {
    await renderMyProfile();
    await userEvent.click(screen.getByRole("button", { name: /Edytuj profil/ }));
    await userEvent.type(screen.getByLabelText("Wiek"), "0");
    await userEvent.click(screen.getByRole("button", { name: "Zapisz zmiany" }));

    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.getByText("Podaj wiek od 13 do 100 lat")).toBeInTheDocument();
  });

  it("shows not found for an unknown user", () => {
    renderAt("/profile/nobody");
    expect(screen.getByText("Nie znaleziono strony")).toBeInTheDocument();
  });

  it("opens the listing detail from open listings", async () => {
    renderAt("/profile/Vexon");
    await userEvent.click(screen.getByRole("button", { name: /Zdjęcie profilowe Vexon/ }));
    expect(screen.getByRole("dialog")).toBeInTheDocument();
  });

  it("goes back to the dashboard", async () => {
    renderAt("/profile/Vexon");
    await userEvent.click(screen.getByRole("button", { name: /WRÓĆ DO OGŁOSZEŃ/ }));
    expect(screen.getByText("Dashboard route")).toBeInTheDocument();
  });
});
