import type { Language } from "../types";

/**
 * Language codes a player can pick (ISO 639-1, stored uppercase like player_profiles.languages).
 * Grouped by region only for readability: pickers sort them by name.
 */
export const SPOKEN_LANGUAGES = [
  // Western & Northern Europe
  "EN", "DE", "FR", "ES", "IT", "PT", "NL", "LB", "GA", "CY", "IS", "SV", "NO", "DA", "FI", "CA", "EU", "GL", "MT",
  // Central & Eastern Europe
  "PL", "CS", "SK", "HU", "RO", "BG", "HR", "SR", "BS", "SL", "MK", "SQ", "EL", "LT", "LV", "ET", "UK", "BE", "RU",
  // Caucasus, Middle East & Central Asia
  "TR", "AZ", "KA", "HY", "KK", "UZ", "AR", "HE", "FA",
  // South & East Asia
  "HI", "BN", "UR", "TA", "ZH", "JA", "KO", "MN", "TH", "VI", "ID", "MS", "TL",
  // Africa
  "SW", "AF",
] as const;

/** "DE" -> "Niemiecki" (PL) / "German" (EN). Falls back to the code itself. */
export function languageName(code: string, uiLanguage: Language): string {
  const locale = uiLanguage.toLowerCase();
  try {
    const name = new Intl.DisplayNames([locale], { type: "language" }).of(code.toLowerCase()) ?? code;
    // Polish writes language names lowercase; capitalise them like country names.
    return name.charAt(0).toLocaleUpperCase(locale) + name.slice(1);
  } catch {
    return code;
  }
}

/** Picker options for every spoken language, named and sorted in the UI language. */
export function spokenLanguageOptions(uiLanguage: Language): { value: string; label: string }[] {
  const locale = uiLanguage.toLowerCase();
  return SPOKEN_LANGUAGES.map((code) => ({ value: code, label: languageName(code, uiLanguage) })).sort((a, b) =>
    a.label.localeCompare(b.label, locale),
  );
}
