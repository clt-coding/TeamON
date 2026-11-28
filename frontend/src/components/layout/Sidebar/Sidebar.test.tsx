import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { GameMode, Position } from "../../../types";
import { Sidebar } from "./Sidebar";
import { renderWithProviders } from "../../../test/renderWithProviders";

function setup(
  overrides: Partial<{
    collapsed: boolean;
    positions: Position[];
    gameModes: GameMode[];
  }> = {},
) {
  const onCollapsedChange = vi.fn();
  const onPositionsChange = vi.fn();
  const onGameModesChange = vi.fn();
  renderWithProviders(
    <Sidebar
      collapsed={overrides.collapsed ?? false}
      onCollapsedChange={onCollapsedChange}
      positions={overrides.positions ?? []}
      onPositionsChange={onPositionsChange}
      gameModes={overrides.gameModes ?? []}
      onGameModesChange={onGameModesChange}
    />,
  );
  return {
    onCollapsedChange,
    onPositionsChange,
    onGameModesChange,
  };
}

describe("Sidebar", () => {
  it("renders all positions as toggle buttons", () => {
    setup();
    for (const name of ["Top", "Jungle", "Mid", "Bot", "Support"]) {
      expect(screen.getByRole("button", { name: new RegExp(name) })).toBeInTheDocument();
    }
  });

  it("adds a position when an unselected one is clicked", async () => {
    const { onPositionsChange } = setup({ positions: ["Top"] });
    await userEvent.click(screen.getByRole("button", { name: /Mid/ }));
    expect(onPositionsChange).toHaveBeenCalledWith(["Top", "Mid"]);
  });

  it("removes a position when a selected one is clicked", async () => {
    const { onPositionsChange } = setup({ positions: ["Top", "Mid"] });
    await userEvent.click(screen.getByRole("button", { name: /Top/ }));
    expect(onPositionsChange).toHaveBeenCalledWith(["Mid"]);
  });

  it("clears roles and game modes", async () => {
    const { onPositionsChange, onGameModesChange } = setup({
      positions: ["Top"],
      gameModes: ["ARAM"],
    });
    await userEvent.click(screen.getByRole("button", { name: "Wyczyść filtry" }));
    expect(onPositionsChange).toHaveBeenCalledWith([]);
    expect(onGameModesChange).toHaveBeenCalledWith([]);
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

  it("toggles game modes", async () => {
    const { onGameModesChange } = setup({ gameModes: ["Flex"] });
    await userEvent.click(screen.getByRole("button", { name: "ARAM" }));
    expect(onGameModesChange).toHaveBeenCalledWith(["Flex", "ARAM"]);
    await userEvent.click(screen.getByRole("button", { name: "Flex" }));
    expect(onGameModesChange).toHaveBeenCalledWith([]);
  });

  it("requests collapse and hides filters when collapsed", async () => {
    const { onCollapsedChange } = setup();
    await userEvent.click(screen.getByRole("button", { name: "Zwiń filtry" }));
    expect(onCollapsedChange).toHaveBeenCalledWith(true);
  });

  it("shows only the label when collapsed", () => {
    setup({ collapsed: true });
    expect(screen.getByText("FILTRY")).toBeInTheDocument();
    expect(screen.queryByText("Czego szukasz?")).not.toBeInTheDocument();
  });

  it("switches between player and tournament search", async () => {
    setup();
    const tournament = screen.getByRole("button", { name: "Turnieju" });
    await userEvent.click(tournament);
    expect(tournament).toHaveAttribute("aria-pressed", "true");
  });
});
