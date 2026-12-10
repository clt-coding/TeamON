import { render } from "@testing-library/react";
import type { ReactElement } from "react";
import { MemoryRouter } from "react-router";
import { AppProvider } from "../context/AppContext";
import { AuthProvider } from "../context/AuthContext";
import type { Language, Theme } from "../types";

export function renderWithProviders(
  ui: ReactElement,
  {
    initialEntries = ["/"],
    language,
    theme = "dark",
    restoreSession = false,
  }: {
    initialEntries?: string[];
    language?: Language;
    theme?: Theme;
    restoreSession?: boolean;
  } = {},
) {
  return render(
    <AppProvider initialLanguage={language} initialTheme={theme}>
      <AuthProvider restore={restoreSession}>
        <MemoryRouter initialEntries={initialEntries}>{ui}</MemoryRouter>
      </AuthProvider>
    </AppProvider>,
  );
}