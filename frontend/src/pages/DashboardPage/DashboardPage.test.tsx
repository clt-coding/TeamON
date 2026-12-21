import { fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import type { Listing } from "../../lib/api";
import { renderWithProviders } from "../../test/renderWithProviders";
import { jsonResponse } from "../../lib/api/testUtils";
import { mockApi, testListing, testProfile } from "../../test/session";
import { DashboardPage } from "./DashboardPage";

// kasia_top: Top / Mid, Gold II, voice, PL / EN, Solo/Duo, newest.
const kasia = testListing;
// zoria: Jungle, Master, text only, DE, Arena, oldest, plays Lux.
const zoria: Listing = {
  ...testListing,
  id: "22222222-2222-3333-4444-555555555555",
  title: "Jungler na arenę",
  gameModes: ["ARENA"],
  createdAt: "2026-12-08T10:00:00Z",
  author: {
    ...testProfile,
    userId: "u2",
    username: "zoria",
    positions: ["JUNGLE"],
    rank: "MASTER",
    rankDivision: null,
    languages: ["DE"],
    voiceChat: "TEXT_ONLY",
    favoriteChampions: ["Lux"],
  },
};
// brix: Support, Iron IV, voice, EN, ARAM, in between.
const brix: Listing = {
  ...testListing,
  id: "33333333-2222-3333-4444-555555555555",
  title: "Support szuka ADC",
  gameModes: ["ARAM"],
  createdAt: "2026-12-09T10:00:00Z",
  author: {
    ...testProfile,
    userId: "u3",
    username: "brix",
    positions: ["SUPPORT"],
    rank: "IRON",
    rankDivision: 4,
    languages: ["EN"],
  },
};
const listings = [kasia, zoria, brix];

const cardHeadings = () =>
  screen
    .getAllByRole("heading", { level: 3 })
    .map((heading) => heading.textContent);

afterEach(() => vi.unstubAllGlobals());

async function renderDashboard(
  state?: unknown,
  shown: Listing[] = listings,
  routes: Parameters<typeof mockApi>[0] = {},
) {
  const fetch = mockApi({
    "GET /api/v1/listings": () => jsonResponse(200, { listings: shown, nextCursor: null }),
    ...routes,
  });
  renderWithProviders(<DashboardPage />, {
    restoreSession: true,
    initialEntries: [state ? { pathname: "/", state } : "/"],
  });
  if (shown.length) await screen.findByText(shown[0].title);
  return fetch;
}

describe("DashboardPage", () => {
  it("shows the API's player listings", async () => {
    const fetch = await renderDashboard();
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Znajdź swój team.");
    expect(cardHeadings().sort()).toEqual(["brix", "kasia_top", "zoria"]);
    expect(screen.getByText("3 DOSTĘPNYCH GRACZY")).toBeInTheDocument();
    expect(fetch.mock.calls.some(([url]) => String(url).includes("/api/v1/listings?"))).toBe(true);
  });

  it("shows who is online", async () => {
    await renderDashboard(undefined, [
      { ...brix, author: { ...brix.author, status: "DND" } },
      { ...zoria, author: { ...zoria.author, status: "OFFLINE" } },
    ]);
    const card = (name: string) => within(screen.getByRole("button", { name: new RegExp(name) }));
    expect(card("brix").getByRole("img", { name: "Online" })).toBeInTheDocument();
    expect(card("zoria").getByRole("img", { name: "Offline" })).toBeInTheDocument();
  });

  it.each([
    ["ONLINE", "Online"],
    ["INVISIBLE", "Offline"],
  ] as const)("shows my own listing by my current status: %s as %s", async (presenceStatus, label) => {
    // The listing was loaded before the first heartbeat, so it still says offline.
    const mine = { ...kasia, author: { ...kasia.author, status: "OFFLINE" as const } };
    await renderDashboard(undefined, [mine], {
      "POST /api/v1/me/heartbeat": () => jsonResponse(200, { status: "ONLINE", presenceStatus }),
    });
    expect(await screen.findByRole("img", { name: label })).toBeInTheDocument();
  });

  it("sends a signed-out visitor to the landing page", () => {
    renderWithProviders(
      <Routes>
        <Route path="/" element={<DashboardPage />} />
        <Route path="/get-started" element={<p>Landing route</p>} />
      </Routes>,
    );
    expect(screen.getByText("Landing route")).toBeInTheDocument();
  });

  it("filters by position", async () => {
    await renderDashboard();
    await userEvent.click(screen.getByRole("button", { name: /Jungle/, pressed: false }));
    expect(cardHeadings()).toEqual(["zoria"]);
  });

  it("filters by game mode", async () => {
    await renderDashboard();
    await userEvent.click(screen.getByRole("button", { name: "Arena", pressed: false }));
    expect(cardHeadings()).toEqual(["zoria"]);
  });

  it("filters by voice chat", async () => {
    await renderDashboard();
    await userEvent.click(screen.getByRole("button", { name: "Nie" }));
    expect(cardHeadings()).toEqual(["zoria"]);
    await userEvent.click(screen.getByRole("button", { name: "Tak" }));
    expect(cardHeadings().sort()).toEqual(["brix", "kasia_top"]);
  });

  async function pickLanguage(name: string) {
    await userEvent.click(screen.getByRole("button", { name: /^JĘZYK/ }));
    await userEvent.click(screen.getByRole("button", { name }));
  }

  it("filters by language", async () => {
    await renderDashboard();
    await pickLanguage("Niemiecki");
    expect(cardHeadings()).toEqual(["zoria"]);
    await pickLanguage("Dowolny język");
    expect(cardHeadings()).toHaveLength(3);
  });

  it("switches between newest and oldest first", async () => {
    await renderDashboard();
    expect(cardHeadings()).toEqual(["kasia_top", "brix", "zoria"]);
    await userEvent.click(screen.getByRole("button", { name: "Sortowanie: NAJNOWSZE" }));
    expect(screen.getByRole("button", { name: "Sortowanie: NAJSTARSZE" })).toBeInTheDocument();
    expect(cardHeadings()).toEqual(["zoria", "brix", "kasia_top"]);
  });

  it("filters by search text", async () => {
    await renderDashboard();
    await userEvent.type(screen.getByPlaceholderText("Szukaj gracza..."), "BRI");
    expect(cardHeadings()).toEqual(["brix"]);
  });

  it("filters by rank range", async () => {
    await renderDashboard();
    fireEvent.change(screen.getByLabelText("Najwyższa ranga"), { target: { value: "2" } });
    expect(cardHeadings()).toEqual(["brix"]);
    expect(screen.getByText("1 DOSTĘPNYCH GRACZY")).toBeInTheDocument();
  });

  it("filters by favourite champion", async () => {
    await renderDashboard();
    await userEvent.click(screen.getByRole("button", { name: /ULUBIENI BOHATEROWIE/ }));
    await userEvent.type(screen.getByLabelText("Szukaj bohatera..."), "lux");
    await userEvent.click(screen.getByRole("checkbox", { name: "Lux" }));
    expect(cardHeadings()).toEqual(["zoria"]);
  });

  it("stacks filters and clears them all", async () => {
    await renderDashboard();
    await userEvent.click(screen.getByRole("button", { name: /Jungle/, pressed: false }));
    await pickLanguage("Niemiecki");
    expect(cardHeadings()).toEqual(["zoria"]);
    await userEvent.click(screen.getByRole("button", { name: "Tak" }));
    expect(screen.getByText("Brak dostępnych graczy :(")).toBeInTheDocument();
    expect(screen.getByText("0 DOSTĘPNYCH GRACZY")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Wyczyść filtry (03)" }));
    expect(cardHeadings()).toHaveLength(3);
    expect(screen.getByRole("button", { name: "Wyczyść filtry" })).toBeDisabled();
  });

  it("shows the empty state when nothing matches", async () => {
    await renderDashboard();
    await userEvent.type(screen.getByPlaceholderText("Szukaj gracza..."), "zzz");
    expect(screen.getByRole("status")).toHaveTextContent("Brak dostępnych graczy :(");
  });

  it("shows no tournament listings and keeps the filters when switching", async () => {
    await renderDashboard();
    await userEvent.click(screen.getByRole("button", { name: "Arena", pressed: false }));
    await userEvent.click(screen.getByRole("button", { name: "Turnieju" }));
    expect(screen.queryAllByRole("heading", { level: 3 })).toHaveLength(0);
    expect(screen.getByText("Brak ofert turniejowych :(")).toBeInTheDocument();
    expect(screen.getByText("0 DOSTĘPNYCH TURNIEJÓW")).toBeInTheDocument();
    // Clearing filters does not switch back to players.
    await userEvent.click(screen.getByRole("button", { name: "Wyczyść filtry (01)" }));
    expect(screen.getByRole("button", { name: "Turnieju" })).toHaveAttribute("aria-pressed", "true");
    await userEvent.click(screen.getByRole("button", { name: /Gracza/ }));
    expect(cardHeadings()).toHaveLength(3);
  });

  it("opens and closes the listing detail", async () => {
    await renderDashboard();
    await userEvent.click(screen.getByRole("button", { name: /Zdjęcie profilowe brix/ }));
    const dialog = screen.getByRole("dialog");
    expect(within(dialog).getByText(brix.description)).toBeInTheDocument();
    expect(within(dialog).getByText(/brix/)).toBeInTheDocument();
    await userEvent.click(within(dialog).getByRole("button", { name: "Zamknij" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("collapses the sidebar", async () => {
    await renderDashboard();
    await userEvent.click(screen.getByRole("button", { name: "Zwiń filtry" }));
    expect(screen.getByRole("button", { name: "Rozwiń filtry" })).toBeInTheDocument();
  });

  it("shows a success message after publishing, until dismissed", async () => {
    await renderDashboard({ published: true });
    expect(screen.getByRole("status")).toHaveTextContent("Ogłoszenie zostało opublikowane!");
    await userEvent.click(screen.getByRole("button", { name: "Zamknij komunikat" }));
    expect(screen.queryByRole("status")).not.toBeInTheDocument();
  });
});
