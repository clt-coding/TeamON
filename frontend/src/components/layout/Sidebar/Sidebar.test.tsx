import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { DEFAULT_FILTERS, type Filters } from "../../../data/filters";
import { renderWithProviders } from "../../../test/renderWithProviders";
import { Sidebar, type SearchType } from "./Sidebar";

function setup(
  overrides: Partial<{ collapsed: boolean; searchType: SearchType; filters: Partial<Filters> }> = {},
) {
  const onCollapsedChange = vi.fn();
  const onSearchTypeChange = vi.fn();
  const onFiltersChange = vi.fn();
  const filters = { ...DEFAULT_FILTERS, ...overrides.filters };
  renderWithProviders(
    <Sidebar
      collapsed={overrides.collapsed ?? false}
      onCollapsedChange={onCollapsedChange}
      searchType={overrides.searchType ?? "player"}
      onSearchTypeChange={onSearchTypeChange}
      filters={filters}
      onFiltersChange={onFiltersChange}
    />,
  );
  return { filters, onCollapsedChange, onSearchTypeChange, onFiltersChange };
}

describe("Sidebar", () => {
  it("renders all positions as toggle buttons", () => {
    setup();
    for (const name of ["Top", "Jungle", "Mid", "Bot", "Support"]) {
      expect(screen.getByRole("button", { name: new RegExp(name) })).toBeInTheDocument();
    }
  });

  it("adds a position when an unselected one is clicked", async () => {
    const { filters, onFiltersChange } = setup({ filters: { positions: ["Top"] } });
    await userEvent.click(screen.getByRole("button", { name: /Mid/ }));
    expect(onFiltersChange).toHaveBeenCalledWith({ ...filters, positions: ["Top", "Mid"] });
  });

  it("removes a position when a selected one is clicked", async () => {
    const { filters, onFiltersChange } = setup({ filters: { positions: ["Top", "Mid"] } });
    await userEvent.click(screen.getByRole("button", { name: /Top/ }));
    expect(onFiltersChange).toHaveBeenCalledWith({ ...filters, positions: ["Mid"] });
  });

  it("lists game modes first, in order, with the same names in Polish", () => {
    setup();
    const labels = screen.getAllByText(/^(ROLA|TRYB GRY|JĘZYK)/).map((el) => el.textContent?.trim());
    expect(labels[0]).toMatch(/^TRYB GRY/);
    expect(labels[1]).toMatch(/^ROLA/);
    const modes = ["Solo/Duo", "Flex", "5v5 ranked", "Draft", "ARAM", "Arena", "Classic"];
    const buttons = modes.map((name) => screen.getByRole("button", { name }));
    for (let i = 1; i < buttons.length; i++) {
      expect(
        buttons[i - 1].compareDocumentPosition(buttons[i]) & Node.DOCUMENT_POSITION_FOLLOWING,
      ).toBeTruthy();
    }
  });

  it("labels the panel FILTRY and orders the filters", () => {
    setup();
    expect(screen.getByText("FILTRY")).toBeInTheDocument();
    expect(screen.queryByText("WYSZUKIWANIE")).not.toBeInTheDocument();
    const labels = screen
      .getAllByText(/^(TRYB GRY|ROLA|RANGA|ULUBIENI BOHATEROWIE|JĘZYK|VOICE CHAT)/)
      .map((el) => el.textContent?.replace(/\s*\d*$/, ""));
    expect(labels).toEqual([
      "TRYB GRY",
      "ROLA",
      "RANGA",
      "ULUBIENI BOHATEROWIE",
      "JĘZYK",
      "VOICE CHAT",
    ]);
  });

  it("toggles game modes", async () => {
    const { filters, onFiltersChange } = setup({ filters: { gameModes: ["Flex"] } });
    await userEvent.click(screen.getByRole("button", { name: "ARAM" }));
    expect(onFiltersChange).toHaveBeenCalledWith({ ...filters, gameModes: ["Flex", "ARAM"] });
    await userEvent.click(screen.getByRole("button", { name: "Flex" }));
    expect(onFiltersChange).toHaveBeenCalledWith({ ...filters, gameModes: [] });
  });

  it("sets the voice chat filter and turns it off on a second click", async () => {
    const { filters, onFiltersChange } = setup({ filters: { voiceChat: "yes" } });
    expect(screen.getByRole("button", { name: "Tak" })).toHaveAttribute("aria-pressed", "true");
    await userEvent.click(screen.getByRole("button", { name: "Nie" }));
    expect(onFiltersChange).toHaveBeenCalledWith({ ...filters, voiceChat: "no" });
    await userEvent.click(screen.getByRole("button", { name: "Tak" }));
    expect(onFiltersChange).toHaveBeenCalledWith({ ...filters, voiceChat: "any" });
  });

  it("reports the picked language code", async () => {
    const { filters, onFiltersChange } = setup();
    await userEvent.click(screen.getByRole("button", { name: "JĘZYK Dowolny język" }));
    await userEvent.click(screen.getByRole("button", { name: "Niemiecki" }));
    expect(onFiltersChange).toHaveBeenCalledWith({ ...filters, language: "DE" });
  });

  describe("rank range", () => {
    it("shows the full range by default with every tier emblem", () => {
      setup();
      expect(screen.getByText("Żelazo – Pretendent")).toBeInTheDocument();
      expect(screen.getByLabelText("Najniższa ranga")).toHaveValue("0");
      expect(screen.getByLabelText("Najwyższa ranga")).toHaveValue("9");
      expect(document.querySelectorAll('img[src^="/ranks/"]')).toHaveLength(10);
    });

    it("moves either end of the range", () => {
      const { filters, onFiltersChange } = setup();
      fireEvent.change(screen.getByLabelText("Najniższa ranga"), { target: { value: "3" } });
      expect(onFiltersChange).toHaveBeenLastCalledWith({ ...filters, rankRange: [3, 9] });
      fireEvent.change(screen.getByLabelText("Najwyższa ranga"), { target: { value: "6" } });
      expect(onFiltersChange).toHaveBeenLastCalledWith({ ...filters, rankRange: [0, 6] });
    });

    it("does not let the thumbs cross", () => {
      const { filters, onFiltersChange } = setup({ filters: { rankRange: [3, 5] } });
      expect(screen.getByText("Złoto – Szmaragd")).toBeInTheDocument();
      fireEvent.change(screen.getByLabelText("Najniższa ranga"), { target: { value: "8" } });
      expect(onFiltersChange).toHaveBeenLastCalledWith({ ...filters, rankRange: [5, 5] });
      fireEvent.change(screen.getByLabelText("Najwyższa ranga"), { target: { value: "1" } });
      expect(onFiltersChange).toHaveBeenLastCalledWith({ ...filters, rankRange: [3, 3] });
    });
  });

  describe("favourite champions", () => {
    const openPicker = () =>
      userEvent.click(screen.getByRole("button", { name: /ULUBIENI BOHATEROWIE/ }));

    it("searches the list and toggles a champion", async () => {
      const { filters, onFiltersChange } = setup();
      expect(screen.getByRole("button", { name: /Dowolny bohater/ })).toBeInTheDocument();
      await openPicker();
      expect(screen.getAllByRole("checkbox").length).toBeGreaterThan(150);
      await userEvent.type(screen.getByLabelText("Szukaj bohatera..."), "kha");
      expect(screen.getAllByRole("checkbox")).toHaveLength(1);
      await userEvent.click(screen.getByRole("checkbox", { name: "Kha'Zix" }));
      expect(onFiltersChange).toHaveBeenCalledWith({ ...filters, champions: ["Kha'Zix"] });
    });

    it("shows a note when no champion matches", async () => {
      setup();
      await openPicker();
      await userEvent.type(screen.getByLabelText("Szukaj bohatera..."), "zzz");
      expect(screen.getByText("Nie znaleziono bohatera")).toBeInTheDocument();
    });

    it("shows selected champions checked and first, and unchecks them", async () => {
      const { filters, onFiltersChange } = setup({ filters: { champions: ["Zed", "Lux"] } });
      expect(screen.getByRole("button", { name: /Wybrano: 2/ })).toBeInTheDocument();
      await openPicker();
      const boxes = screen.getAllByRole("checkbox");
      expect(boxes[0]).toBeChecked();
      expect(boxes[1]).toBeChecked();
      expect(boxes[2]).not.toBeChecked();
      await userEvent.click(screen.getByRole("checkbox", { name: "Zed" }));
      expect(onFiltersChange).toHaveBeenCalledWith({ ...filters, champions: ["Lux"] });
    });

    it("closes on Escape", async () => {
      setup();
      await openPicker();
      await userEvent.keyboard("{Escape}");
      expect(screen.queryByRole("checkbox")).not.toBeInTheDocument();
    });
  });

  describe("clear filters", () => {
    it("is disabled when no filter is active", () => {
      setup();
      expect(screen.getByRole("button", { name: "Wyczyść filtry" })).toBeDisabled();
    });

    it("shows the active count and resets every filter, but not the search type", async () => {
      const { onFiltersChange, onSearchTypeChange } = setup({
        searchType: "tournament",
        filters: {
          positions: ["Top"],
          gameModes: ["ARAM"],
          rankRange: [2, 4],
          language: "PL",
          voiceChat: "yes",
          champions: ["Lux"],
        },
      });
      await userEvent.click(screen.getByRole("button", { name: "Wyczyść filtry (06)" }));
      expect(onFiltersChange).toHaveBeenCalledWith(DEFAULT_FILTERS);
      expect(onSearchTypeChange).not.toHaveBeenCalled();
    });

    it("sits right under the player/tournament switch", () => {
      setup({ filters: { positions: ["Top"] } });
      const tournament = screen.getByRole("button", { name: "Turnieju" });
      const clear = screen.getByRole("button", { name: /Wyczyść filtry/ });
      const firstFilter = screen.getByRole("button", { name: "Solo/Duo" });
      expect(tournament.compareDocumentPosition(clear) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
      expect(clear.compareDocumentPosition(firstFilter) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    });
  });

  it("requests collapse", async () => {
    const { onCollapsedChange } = setup();
    await userEvent.click(screen.getByRole("button", { name: "Zwiń filtry" }));
    expect(onCollapsedChange).toHaveBeenCalledWith(true);
  });

  it("shows only the label and the active count when collapsed", () => {
    setup({ collapsed: true, filters: { positions: ["Top"], language: "PL" } });
    expect(screen.getByText("FILTRY")).toBeInTheDocument();
    expect(screen.getByText("02")).toBeInTheDocument();
    expect(screen.queryByText("Czego szukasz?")).not.toBeInTheDocument();
  });

  it("reports the player/tournament choice", async () => {
    const { onSearchTypeChange } = setup();
    expect(screen.getByRole("button", { name: "Gracza" })).toHaveAttribute("aria-pressed", "true");
    await userEvent.click(screen.getByRole("button", { name: "Turnieju" }));
    expect(onSearchTypeChange).toHaveBeenCalledWith("tournament");
  });
});
