import { createContext } from "react";
import type { Language, Theme } from "../../types";

export const LANGUAGE_STORAGE_KEY = "teamon.language";
export const THEME_STORAGE_KEY = "teamon.theme";

export interface AppContextValue {
  language: Language;
  setLanguage: (language: Language) => void;
  theme: Theme;
  setTheme: (theme: Theme) => void;
  toggleTheme: () => void;
}

export const AppContext = createContext<AppContextValue | undefined>(
  undefined,
);