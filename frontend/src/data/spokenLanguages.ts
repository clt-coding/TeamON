import type { Language } from "../types";

/** Language codes a player can pick (stored uppercase, like player_profiles.languages). */
export const SPOKEN_LANGUAGES = [
  "PL", "EN", "DE", "FR", "ES", "IT", "PT", "NL", "CS", "SK", "UK", "RU",
  "SV", "NO", "DA", "FI", "HU", "RO", "BG", "HR", "SR", "SL", "LT", "LV",
  "ET", "EL", "TR", "ZH", "JA", "KO",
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
