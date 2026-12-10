import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { players } from "../../data/players.mock";
import { renderWithProviders } from "../../test/renderWithProviders";
import { mockSession } from "../../test/session";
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

  it("shows the edit button only on my own profile", async () => {
    await renderMyProfile();
    expect(screen.getByRole("button", { name: /Edytuj profil/ })).toBeInTheDocument();
  });

  it("hides the edit button on someone else's profile when signed in", async () => {
    const fetch = mockSession();
    renderAt("/profile/Vexon", { signedIn: true });
    await waitFor(() => expect(fetch).toHaveBeenCalledTimes(2));
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Vexon");
    expect(screen.queryByRole("button", { name: /Edytuj profil/ })).not.toBeInTheDocument();
  });

  it("opens the edit form and shows saved changes right away", async () => {
    await renderMyProfile();
    await userEvent.click(screen.getByRole("button", { name: /Edytuj profil/ }));
    const dialog = screen.getByRole("dialog", { name: "Edytuj profil" });

    const nick = within(dialog).getByLabelText("Nick");
    await userEvent.clear(nick);
    await userEvent.type(nick, "kasia_mid");
    await userEvent.clear(within(dialog).getByLabelText("Opis"));
    await userEvent.type(within(dialog).getByLabelText("Opis"), "Teraz gram mida.");
    await userEvent.click(within(dialog).getByRole("button", { name: "Zapisz zmiany" }));

    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("kasia_mid");
    expect(screen.getByText("Teraz gram mida.")).toBeInTheDocument();
  });

  it("throws changes away on cancel", async () => {
    await renderMyProfile();
    await userEvent.click(screen.getByRole("button", { name: /Edytuj profil/ }));
    await userEvent.type(screen.getByLabelText("Nick"), "_zmiana");
    await userEvent.click(screen.getByRole("button", { name: "Anuluj" }));

    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("kasia_top");

    await userEvent.click(screen.getByRole("button", { name: /Edytuj profil/ }));
    expect(screen.getByLabelText("Nick")).toHaveValue("kasia_top");
  });

  it("keeps the form open with errors for invalid input", async () => {
    await renderMyProfile();
    await userEvent.click(screen.getByRole("button", { name: /Edytuj profil/ }));
    await userEvent.clear(screen.getByLabelText("Nick"));
    await userEvent.click(screen.getByRole("button", { name: "Zapisz zmiany" }));

    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.getByText("Nick jest wymagany")).toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("kasia_top");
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
