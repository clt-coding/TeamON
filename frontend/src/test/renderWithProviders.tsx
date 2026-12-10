import { render } from "@testing-library/react";
import type { ReactElement } from "react";
import { MemoryRouter } from "react-router";
import { AppProvider } from "../context/AppContext";
import type { Language, Theme } from "../types";

export function renderWithProviders(
  ui: ReactElement,
  {
    initialEntries = ["/"],
    language,
    theme = "dark",
  }: { initialEntries?: string[]; language?: Language; theme?: Theme } = {},
) {
  return render(
    <AppProvider initialLanguage={language} initialTheme={theme}>
      <MemoryRouter initialEntries={initialEntries}>{ui}</MemoryRouter>
    </AppProvider>,
  );
}