import { render } from "@testing-library/react";
import type { ReactElement } from "react";
import { MemoryRouter, type InitialEntry } from "react-router";
import { AppProvider } from "../context/AppContext";
import { AuthProvider } from "../context/AuthContext";
import { MyProfileProvider } from "../context/MyProfileContext";
import { StatusProvider } from "../context/StatusContext";
import type { Language, Theme } from "../types";

export function renderWithProviders(
  ui: ReactElement,
  {
    initialEntries = ["/"],
    language,
    theme = "dark",
    restoreSession = false,
  }: {
    /** Paths, or { pathname, state } for router state. */
    initialEntries?: InitialEntry[];
    language?: Language;
    theme?: Theme;
    restoreSession?: boolean;
  } = {},
) {
  return render(
    <AppProvider initialLanguage={language} initialTheme={theme}>
      <AuthProvider restore={restoreSession}>
        <MyProfileProvider>
          <StatusProvider>
            <MemoryRouter initialEntries={initialEntries}>{ui}</MemoryRouter>
          </StatusProvider>
        </MyProfileProvider>
      </AuthProvider>
    </AppProvider>,
  );
}