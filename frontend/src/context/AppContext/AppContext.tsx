import { useEffect, useState } from "react";
import type { ReactNode } from "react";
import type { Language, Theme } from "../../types";
import { AppContext, LANGUAGE_STORAGE_KEY, THEME_STORAGE_KEY } from "./context";

function readStoredLanguage(): Language | undefined {
  try {
    const stored = localStorage.getItem(LANGUAGE_STORAGE_KEY);
    return stored === "PL" || stored === "EN" ? stored : undefined;
  } catch {
    return undefined;
  }
}

function readStoredTheme(): Theme | undefined {
  try {
    const stored = localStorage.getItem(THEME_STORAGE_KEY);
    return stored === "dark" || stored === "light" ? stored : undefined;
  } catch {
    return undefined;
  }
}

function getSystemTheme(): Theme {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return "dark";
  }
  return window.matchMedia("(prefers-color-scheme: light)").matches ? "light" : "dark";
}

export function AppProvider({
  children,
  initialLanguage,
  initialTheme,
}: {
  children: ReactNode;
  initialLanguage?: Language;
  initialTheme?: Theme;
}) {
  const [language, setLanguage] = useState<Language>(
    () => initialLanguage ?? readStoredLanguage() ?? "PL",
  );
  const [theme, setTheme] = useState<Theme>(
    () => initialTheme ?? readStoredTheme() ?? getSystemTheme(),
  );

  useEffect(() => {
    document.documentElement.lang = language.toLowerCase();
    try {
      localStorage.setItem(LANGUAGE_STORAGE_KEY, language);
    } catch {
      // Storage can be blocked (private mode); the choice just won't persist.
    }
  }, [language]);

  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    try {
      localStorage.setItem(THEME_STORAGE_KEY, theme);
    } catch {
      // Storage can be blocked (private mode); the choice just won't persist.
    }
  }, [theme]);

  const toggleTheme = () => setTheme((prev) => (prev === "dark" ? "light" : "dark"));

  return (
    <AppContext.Provider value={{ language, setLanguage, theme, setTheme, toggleTheme }}>
      {children}
    </AppContext.Provider>
  );
}