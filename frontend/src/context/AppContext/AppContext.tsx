import { useEffect, useState, useSyncExternalStore } from "react";
import type { ReactNode } from "react";
import type { Language, ResolvedTheme, Theme } from "../../types";
import { AppContext, LANGUAGE_STORAGE_KEY, THEME_STORAGE_KEY } from "./context";

const LIGHT_QUERY = "(prefers-color-scheme: light)";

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
    return stored === "dark" || stored === "light" || stored === "system" ? stored : undefined;
  } catch {
    return undefined;
  }
}

function getMediaQuery(): MediaQueryList | undefined {
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") {
    return undefined;
  }
  return window.matchMedia(LIGHT_QUERY);
}

function getSystemTheme(): ResolvedTheme {
  return getMediaQuery()?.matches ? "light" : "dark";
}

/** Follows live changes to the browser/OS theme. */
function subscribeToSystemTheme(onChange: () => void) {
  const query = getMediaQuery();
  query?.addEventListener("change", onChange);
  return () => query?.removeEventListener("change", onChange);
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
    () => initialTheme ?? readStoredTheme() ?? "system",
  );
  const systemTheme = useSyncExternalStore(subscribeToSystemTheme, getSystemTheme);
  const resolvedTheme: ResolvedTheme = theme === "system" ? systemTheme : theme;

  useEffect(() => {
    document.documentElement.lang = language.toLowerCase();
    try {
      localStorage.setItem(LANGUAGE_STORAGE_KEY, language);
    } catch {
      // Storage can be blocked (private mode); the choice just won't persist.
    }
  }, [language]);

  useEffect(() => {
    try {
      localStorage.setItem(THEME_STORAGE_KEY, theme);
    } catch {
      // Storage can be blocked (private mode); the choice just won't persist.
    }
  }, [theme]);

  useEffect(() => {
    document.documentElement.dataset.theme = resolvedTheme;
  }, [resolvedTheme]);

  const toggleTheme = () => setTheme(resolvedTheme === "dark" ? "light" : "dark");

  return (
    <AppContext.Provider
      value={{ language, setLanguage, theme, resolvedTheme, setTheme, toggleTheme }}
    >
      {children}
    </AppContext.Provider>
  );
}
