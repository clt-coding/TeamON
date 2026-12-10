import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { renderWithProviders } from "../../../test/renderWithProviders";
import { THEME_STORAGE_KEY } from "../../../context/AppContext/context";
import { ThemeToggle } from "./ThemeToggle";

describe("ThemeToggle", () => {
  it("reflects dark theme initially and switches to light on click", async () => {
    renderWithProviders(<ThemeToggle />);
    const darkBtn = screen.getByRole("button", { name: "Ciemny motyw" });
    const lightBtn = screen.getByRole("button", { name: "Jasny motyw" });

    expect(darkBtn).toHaveAttribute("aria-pressed", "true");
    expect(lightBtn).toHaveAttribute("aria-pressed", "false");
    expect(document.documentElement.dataset.theme).toBe("dark");

    await userEvent.click(lightBtn);

    expect(lightBtn).toHaveAttribute("aria-pressed", "true");
    expect(darkBtn).toHaveAttribute("aria-pressed", "false");
    expect(document.documentElement.dataset.theme).toBe("light");
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe("light");
  });
});