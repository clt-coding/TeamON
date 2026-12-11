import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { THEME_STORAGE_KEY } from "../../context/AppContext/context";
import { renderWithProviders } from "../../test/renderWithProviders";
import { SettingsPage } from "./SettingsPage";

describe("SettingsPage", () => {
  it("marks System when the theme follows the browser", () => {
    renderWithProviders(<SettingsPage />, { theme: "system" });
    expect(screen.getByRole("heading", { level: 1, name: "Ustawienia" })).toBeInTheDocument();
    expect(screen.getByRole("radiogroup", { name: "Motyw" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "System" })).toBeChecked();
    expect(screen.getByRole("radio", { name: "Jasny" })).not.toBeChecked();
    expect(screen.getByRole("radio", { name: "Ciemny" })).not.toBeChecked();
  });

  it("switches and remembers the theme", async () => {
    renderWithProviders(<SettingsPage />, { theme: "system" });
    await userEvent.click(screen.getByRole("radio", { name: "Jasny" }));
    expect(screen.getByRole("radio", { name: "Jasny" })).toBeChecked();
    expect(document.documentElement.dataset.theme).toBe("light");
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe("light");

    await userEvent.click(screen.getByRole("radio", { name: "Ciemny" }));
    expect(document.documentElement.dataset.theme).toBe("dark");
    expect(localStorage.getItem(THEME_STORAGE_KEY)).toBe("dark");
  });

  it("switches the language", async () => {
    renderWithProviders(<SettingsPage />);
    await userEvent.click(screen.getByRole("button", { name: "EN" }));
    expect(screen.getByRole("heading", { level: 1, name: "Settings" })).toBeInTheDocument();
    expect(screen.getByRole("radio", { name: "Light" })).toBeInTheDocument();
  });
});
