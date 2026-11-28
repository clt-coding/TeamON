import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { players } from "../../data/players.mock";
import { renderWithProviders } from "../../test/renderWithProviders";
import { DashboardPage } from "./DashboardPage";

const cardHeadings = () =>
  screen
    .getAllByRole("heading", { level: 3 })
    .map((heading) => heading.textContent);

describe("DashboardPage", () => {
  it("shows all 9 player listings", () => {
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
    expect(cardHeadings().sort()).toEqual(["Noir", "Pixel", "Rewen", "Vexon"]);
  });

  it("filters by game mode", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.click(screen.getByRole("button", { name: "Arena", pressed: false }));
    expect(cardHeadings().sort()).toEqual(["Kairos", "Soren"]);
  });

  it("filters by voice chat", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.click(screen.getByRole("button", { name: "Nie" }));
    expect(cardHeadings()).toEqual(["Soren"]);
    await userEvent.click(screen.getByRole("button", { name: "Tak" }));
    expect(cardHeadings()).toHaveLength(players.length - 1);
    expect(cardHeadings()).not.toContain("Soren");
  });

  it("filters by language", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.selectOptions(screen.getByLabelText("JĘZYK"), "Niemiecki");
    expect(cardHeadings()).toEqual(["Kairos"]);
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

  it("shows the empty state when nothing matches", async () => {
    renderWithProviders(<DashboardPage />);
    await userEvent.type(screen.getByPlaceholderText("Szukaj gracza..."), "zzz");
    expect(screen.getByText("Brak graczy")).toBeInTheDocument();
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
});
