import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { afterEach, describe, expect, it, vi } from "vitest";
import { API_URL, type Listing } from "../../lib/api";
import { jsonResponse } from "../../lib/api/testUtils";
import { renderWithProviders } from "../../test/renderWithProviders";
import { mockApi, testListing } from "../../test/session";
import type { Language } from "../../types";
import { DashboardPage } from "../DashboardPage";
import { NewListingPage } from "./NewListingPage";

function renderPage({ signedIn = true, language }: { signedIn?: boolean; language?: Language } = {}) {
  renderWithProviders(
    <Routes>
      <Route path="/listings/new" element={<NewListingPage />} />
      <Route path="/dashboard" element={<DashboardPage />} />
      <Route path="/auth" element={<p>Auth route</p>} />
    </Routes>,
    { initialEntries: ["/listings/new"], restoreSession: signedIn, language },
  );
}

/** Opens the player form and waits for the profile to fill it. */
async function openPlayerForm() {
  await userEvent.click(await screen.findByRole("button", { name: /Gracz/ }));
  return screen.findByLabelText("Tytuł");
}

/** Answers POST /listings with the posted listing and lists it on the dashboard afterwards. */
function mockPublishing(routes: Parameters<typeof mockApi>[0] = {}) {
  let created: Listing | null = null;
  return mockApi({
    "POST /api/v1/listings": (init) => {
      created = { ...testListing, ...JSON.parse(String(init.body)) };
      return jsonResponse(201, { listing: created });
    },
    "GET /api/v1/listings": () => jsonResponse(200, { listings: created ? [created] : [], nextCursor: null }),
    ...routes,
  });
}

const requestTo = (fetch: ReturnType<typeof mockApi>, method: string, path: string) =>
  fetch.mock.calls.find(([url, init]) => (init?.method ?? "GET") === method && String(url).startsWith(`${API_URL}${path}`));

afterEach(() => vi.unstubAllGlobals());

describe("NewListingPage", () => {
  it("sends a signed-out visitor to sign in", () => {
    renderPage({ signedIn: false });
    expect(screen.getByText("Auth route")).toBeInTheDocument();
  });

  it("asks for the kind of listing first", async () => {
    mockApi();
    renderPage();
    expect(await screen.findByRole("button", { name: /Gracz/, pressed: false })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /Turniej/, pressed: false })).toBeInTheDocument();
    expect(screen.queryByLabelText("Tytuł")).not.toBeInTheDocument();
  });

  it("shows only a coming soon message for a tournament listing", async () => {
    mockApi();
    renderPage();
    await userEvent.click(await screen.findByRole("button", { name: /Turniej/ }));
    expect(screen.getByRole("status")).toHaveTextContent("Listingi turniejowe pojawią się wkrótce!");
    expect(screen.queryByRole("button", { name: "Opublikuj" })).not.toBeInTheDocument();
  });

  it("shows the coming soon message in English", async () => {
    mockApi();
    renderPage({ language: "EN" });
    await userEvent.click(await screen.findByRole("button", { name: /Tournament/ }));
    expect(screen.getByRole("status")).toHaveTextContent("Tournament listings will be added soon!");
  });

  it("shows the player form filled in from the profile", async () => {
    mockApi();
    renderPage();
    await openPlayerForm();
    expect(screen.getByRole("button", { name: "Top", pressed: true })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Mid", pressed: true })).toBeInTheDocument();
    expect(screen.getByLabelText("Lata gry")).toHaveValue(3);
    expect(screen.getByLabelText("Dywizja")).toHaveTextContent("II");
    // Username, age and country come from the profile, read-only, next to the card preview.
    const preview = within(screen.getByRole("complementary", { name: "Podgląd" }));
    expect(preview.getAllByText("kasia_top").length).toBeGreaterThan(0);
    expect(preview.getAllByText("21").length).toBeGreaterThan(0);
    expect(preview.getAllByText(/Polska/).length).toBeGreaterThan(0);
  });

  it("shows inline errors for the required fields", async () => {
    const fetch = mockApi();
    renderPage();
    await openPlayerForm();
    await userEvent.click(screen.getByRole("button", { name: "Top" }));
    await userEvent.click(screen.getByRole("button", { name: "Mid" }));
    await userEvent.click(screen.getByRole("button", { name: "Opublikuj" }));

    expect(screen.getByText("Podaj tytuł ogłoszenia")).toBeInTheDocument();
    expect(screen.getByText("Dodaj opis ogłoszenia")).toBeInTheDocument();
    expect(screen.getByText("Wybierz swoją pozycję")).toBeInTheDocument();
    expect(screen.getByLabelText("Tytuł")).toHaveAttribute("aria-invalid", "true");
    expect(requestTo(fetch, "POST", "/api/v1/listings")).toBeUndefined();
  });

  it("checks the title length", async () => {
    mockApi();
    renderPage();
    await userEvent.type(await openPlayerForm(), "ab");
    await userEvent.click(screen.getByRole("button", { name: "Opublikuj" }));
    expect(screen.getByText("Tytuł musi mieć od 3 do 120 znaków")).toBeInTheDocument();
    expect(screen.getByLabelText("Tytuł")).toHaveAttribute("maxLength", "120");
  });

  it("lets the player pick at most 3 champions", async () => {
    mockApi();
    renderPage();
    await openPlayerForm();
    await userEvent.click(screen.getByRole("button", { name: /Ulubione postacie/ }));
    for (const name of ["Ahri", "Lux", "Jinx"]) await userEvent.click(screen.getByRole("checkbox", { name }));
    await userEvent.click(screen.getByRole("checkbox", { name: "Yasuo" }));
    expect(screen.getByRole("checkbox", { name: "Yasuo" })).not.toBeChecked();
    expect(screen.getByText("Możesz wybrać maksymalnie 3 postacie")).toBeInTheDocument();
  });

  it("publishes the listing and shows it on the dashboard", async () => {
    const fetch = mockPublishing();
    renderPage();
    await userEvent.type(await openPlayerForm(), "Szukam duo na wieczór");
    await userEvent.type(screen.getByLabelText("Opis"), "Gram toplane, szukam junglera.");
    await userEvent.click(screen.getByRole("button", { name: "Solo/Duo" }));
    await userEvent.click(screen.getByRole("button", { name: "Opublikuj" }));

    expect(await screen.findByText("Ogłoszenie zostało opublikowane!")).toBeInTheDocument();
    expect(await screen.findByText("Szukam duo na wieczór")).toBeInTheDocument();

    const post = requestTo(fetch, "POST", "/api/v1/listings");
    expect(JSON.parse(String(post?.[1]?.body))).toMatchObject({
      type: "DUO",
      title: "Szukam duo na wieczór",
      description: "Gram toplane, szukam junglera.",
      roles: ["TOP", "MID"],
      languages: ["PL", "EN"],
      voiceRequired: true,
      gameModes: ["SOLO_DUO"],
      commitment: "ONE_DAY",
    });
    // Nothing on the profile changed, so it isn't saved again.
    expect(requestTo(fetch, "PUT", "/api/v1/me/profile")).toBeUndefined();
  });

  it("saves changed player details to the profile before publishing", async () => {
    const fetch = mockPublishing({
      "PUT /api/v1/me/profile": (init) => jsonResponse(200, { profile: { ...testListing.author, ...JSON.parse(String(init.body)) } }),
    });
    renderPage();
    await userEvent.type(await openPlayerForm(), "Szukam duo");
    await userEvent.type(screen.getByLabelText("Opis"), "Gram wieczorami.");
    await userEvent.clear(screen.getByLabelText("Lata gry"));
    await userEvent.type(screen.getByLabelText("Lata gry"), "5");
    await userEvent.click(screen.getByRole("button", { name: /Ulubione postacie/ }));
    await userEvent.click(screen.getByRole("checkbox", { name: "Ahri" }));
    await userEvent.click(screen.getByRole("button", { name: "Opublikuj" }));

    await screen.findByText("Ogłoszenie zostało opublikowane!");
    const put = requestTo(fetch, "PUT", "/api/v1/me/profile");
    expect(JSON.parse(String(put?.[1]?.body))).toMatchObject({
      yearsPlaying: 5,
      favoriteChampions: ["Ahri"],
      discord: "kasia",
      bio: "Toplanerka z Gdańska.",
    });
  });

  it("explains when the player already has too many listings", async () => {
    mockApi({
      "POST /api/v1/listings": () =>
        jsonResponse(409, { error: "too many active listings", code: "too_many_listings" }),
    });
    renderPage();
    await userEvent.type(await openPlayerForm(), "Szukam duo");
    await userEvent.type(screen.getByLabelText("Opis"), "Gram wieczorami.");
    await userEvent.click(screen.getByRole("button", { name: "Opublikuj" }));
    expect(await screen.findByText(/Masz już 5 aktywnych ogłoszeń/)).toBeInTheDocument();
    await waitFor(() => expect(screen.getByRole("button", { name: "Opublikuj" })).toBeEnabled());
  });

  it("goes back to the dashboard on cancel", async () => {
    mockApi({ "GET /api/v1/listings": () => jsonResponse(200, { listings: [], nextCursor: null }) });
    renderPage();
    await openPlayerForm();
    await userEvent.click(screen.getByRole("button", { name: "Anuluj" }));
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Znajdź swój team.");
    expect(screen.queryByText("Ogłoszenie zostało opublikowane!")).not.toBeInTheDocument();
  });
});
