import { render } from "@testing-library/react";
import type { ReactElement } from "react";
import { MemoryRouter } from "react-router";
import { AppProvider } from "../context/AppContext";
import { AuthProvider } from "../context/AuthContext";
import { MyProfileProvider } from "../context/MyProfileContext";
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
        <MyProfileProvider>
          <MemoryRouter initialEntries={initialEntries}>{ui}</MemoryRouter>
        </MyProfileProvider>
      </AuthProvider>
    </AppProvider>,
  );
}