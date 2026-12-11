import { createContext } from "react";
import type { Language, ResolvedTheme, Theme } from "../../types";

export const LANGUAGE_STORAGE_KEY = "teamon.language";
export const THEME_STORAGE_KEY = "teamon.theme";

export interface AppContextValue {
  language: Language;
  setLanguage: (language: Language) => void;
  /** The user's choice; "system" follows prefers-color-scheme. */
  theme: Theme;
  /** The theme actually shown. */
  resolvedTheme: ResolvedTheme;
  setTheme: (theme: Theme) => void;
  toggleTheme: () => void;
}

export const AppContext = createContext<AppContextValue | undefined>(
  undefined,
);