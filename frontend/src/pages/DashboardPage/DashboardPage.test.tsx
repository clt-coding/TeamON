import { fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { players } from "../../data/players.mock";
import { renderWithProviders } from "../../test/renderWithProviders";
import { jsonResponse } from "../../lib/api/testUtils";
import { mockApi, testListing } from "../../test/session";
import { DashboardPage } from "./DashboardPage";

const cardHeadings = () =>
  screen
    .getAllByRole("heading", { level: 3 })
    .map((heading) => heading.textContent);

describe("DashboardPage", () => {
  it("shows every player listing", () => {
    renderWithProviders(<DashboardPage />);
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent(
      "Znajdź swój team.",
    );
    expect(cardHeadings()).toHaveLength(players.length);
    expect(screen.getByText(`${players.length} DOSTĘPNYCH GRACZY`)).toBeInTheDocument();
  });

  it("filters by position", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.click(screen.getByRole("button", { name: /Jungle/, pressed: false }));
    // Everyone who plays Jungle, as a main or extra role (Noir plays Fill).
    expect(cardHeadings().sort()).toEqual(["Noir", "Pixel", "Raven", "Rewen", "Vexon"]);
  });

  it("filters by game mode", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.click(screen.getByRole("button", { name: "Arena", pressed: false }));
    expect(cardHeadings().sort()).toEqual(["Kairos", "Lumi", "Soren"]);
  });

  it("filters by voice chat", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.click(screen.getByRole("button", { name: "Nie" }));
    expect(cardHeadings().sort()).toEqual(["Brix", "Raven", "Soren"]);
    await userEvent.click(screen.getByRole("button", { name: "Tak" }));
    expect(cardHeadings()).toHaveLength(players.length - 3);
    expect(cardHeadings()).not.toContain("Soren");
  });

  it("filters by language", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.selectOptions(screen.getByLabelText("JĘZYK"), "Niemiecki");
    expect(cardHeadings().sort()).toEqual(["Kairos", "Lumi"]);
    await userEvent.selectOptions(screen.getByLabelText("JĘZYK"), "Dowolny język");
    expect(cardHeadings()).toHaveLength(players.length);
  });

  it("switches between newest and oldest first", async () => {
    renderWithProviders(<DashboardPage />);
    expect(cardHeadings()[0]).toBe("Nyxie");
    await userEvent.click(screen.getByRole("button", { name: "Sortowanie: NAJNOWSZE" }));
    expect(screen.getByRole("button", { name: "Sortowanie: NAJSTARSZE" })).toBeInTheDocument();
    expect(cardHeadings()[0]).toBe("Pixel");
    expect(cardHeadings().at(-1)).toBe("Nyxie");
  });

  it("filters by search text", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.type(screen.getByPlaceholderText("Szukaj gracza..."), "pix");
    expect(cardHeadings()).toEqual(["Pixel"]);
  });

  it("filters by rank range", () => {
    renderWithProviders(<DashboardPage />);
    fireEvent.change(screen.getByLabelText("Najwyższa ranga"), { target: { value: "2" } });
    expect(cardHeadings().sort()).toEqual(["Brix", "Hexa", "Lumi"]);
    expect(screen.getByText("3 DOSTĘPNYCH GRACZY")).toBeInTheDocument();
  });

  it("filters by favourite champion", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.click(screen.getByRole("button", { name: /ULUBIENI BOHATEROWIE/ }));
    await userEvent.type(screen.getByLabelText("Szukaj bohatera..."), "lux");
    await userEvent.click(screen.getByRole("checkbox", { name: "Lux" }));
    expect(cardHeadings().sort()).toEqual(["Astra", "Lumi", "Nyxie"]);
  });

  it("stacks filters and clears them all", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.click(screen.getByRole("button", { name: /Support/, pressed: false }));
    await userEvent.selectOptions(screen.getByLabelText("JĘZYK"), "Niemiecki");
    expect(cardHeadings().sort()).toEqual(["Kairos", "Lumi"]);
    await userEvent.click(screen.getByRole("button", { name: "Nie" }));
    expect(screen.getByText("Brak dostępnych graczy :(")).toBeInTheDocument();
    expect(screen.getByText("0 DOSTĘPNYCH GRACZY")).toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: "Wyczyść filtry (03)" }));
    expect(cardHeadings()).toHaveLength(players.length);
    expect(screen.getByRole("button", { name: "Wyczyść filtry" })).toBeDisabled();
  });

  it("shows the empty state when nothing matches", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.type(screen.getByPlaceholderText("Szukaj gracza..."), "zzz");
    expect(screen.getByRole("status")).toHaveTextContent("Brak dostępnych graczy :(");
  });

  it("shows no tournament listings and keeps the filters when switching", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.click(screen.getByRole("button", { name: "Arena", pressed: false }));
    await userEvent.click(screen.getByRole("button", { name: "Turnieju" }));
    expect(screen.queryAllByRole("heading", { level: 3 })).toHaveLength(0);
    expect(screen.getByText("Brak ofert turniejowych :(")).toBeInTheDocument();
    expect(screen.getByText("0 DOSTĘPNYCH TURNIEJÓW")).toBeInTheDocument();
    // Clearing filters does not switch back to players.
    await userEvent.click(screen.getByRole("button", { name: "Wyczyść filtry (01)" }));
    expect(screen.getByRole("button", { name: "Turnieju" })).toHaveAttribute("aria-pressed", "true");
    await userEvent.click(screen.getByRole("button", { name: /Gracza/ }));
    expect(cardHeadings()).toHaveLength(players.length);
  });

  it("opens and closes the listing detail", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.click(screen.getByRole("button", { name: /Mori/ }));
    const dialog = screen.getByRole("dialog");
    expect(within(dialog).getByText(/ADC szuka supporta/)).toBeInTheDocument();
    await userEvent.click(within(dialog).getByRole("button", { name: "Zamknij" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("collapses the sidebar", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.click(screen.getByRole("button", { name: "Zwiń filtry" }));
    expect(screen.getByRole("button", { name: "Rozwiń filtry" })).toBeInTheDocument();
  });

  describe("with the API's listings", () => {
    afterEach(() => vi.unstubAllGlobals());

    function renderSignedIn(state?: unknown) {
      mockApi({
        "GET /api/v1/listings": () => jsonResponse(200, { listings: [testListing], nextCursor: null }),
      });
      renderWithProviders(<DashboardPage />, {
        restoreSession: true,
        initialEntries: [state ? { pathname: "/dashboard", state } : "/dashboard"],
      });
    }

    it("shows a published listing next to the mock players and filters it", async () => {
      renderSignedIn();
      expect(await screen.findByText(testListing.title)).toBeInTheDocument();
      expect(cardHeadings()).toHaveLength(players.length + 1);
      expect(cardHeadings()).toContain("kasia_top");

      // kasia_top plays Top / Mid and Solo/Duo.
      await userEvent.click(screen.getByRole("button", { name: /Jungle/, pressed: false }));
      expect(cardHeadings()).not.toContain("kasia_top");
      await userEvent.click(screen.getByRole("button", { name: /Jungle/, pressed: true }));
      await userEvent.click(screen.getByRole("button", { name: "Solo/Duo", pressed: false }));
      expect(cardHeadings()).toContain("kasia_top");
    });

    it("shows a success message after publishing, until dismissed", async () => {
      renderSignedIn({ published: true });
      expect(screen.getByRole("status")).toHaveTextContent("Ogłoszenie zostało opublikowane!");
      await userEvent.click(screen.getByRole("button", { name: "Zamknij komunikat" }));
      expect(screen.queryByRole("status")).not.toBeInTheDocument();
    });
  });
});

