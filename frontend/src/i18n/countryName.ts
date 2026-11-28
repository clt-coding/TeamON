import type { Language } from "../types";

/**
 * Country name for an ISO country code ("PL", "DE"…) in the selected UI language,
 * e.g. "PL" -> "Polska" (PL) / "Poland" (EN). Falls back to the code itself.
 */
export function countryName(code: string, language: Language): string {
  try {
    return new Intl.DisplayNames([language.toLowerCase()], { type: "region" }).of(code) ?? code;
  } catch {
    return code;
  }
}
