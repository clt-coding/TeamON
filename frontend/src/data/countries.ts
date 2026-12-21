import { countryName } from "../i18n/countryName";
import type { Language } from "../types";

/**
 * ISO 3166-1 alpha-2 country codes a player can pick; names come from countryName().
 * Grouped by region only for readability: pickers sort them by name.
 */
export const COUNTRY_CODES = [
  // Western & Northern Europe
  "GB", "IE", "FR", "BE", "NL", "LU", "DE", "AT", "CH", "LI", "MC", "AD", "ES", "PT", "IT", "SM", "MT", "CY",
  "IS", "DK", "SE", "NO", "FI",
  // Central & Eastern Europe
  "PL", "CZ", "SK", "HU", "SI", "HR", "BA", "RS", "ME", "MK", "AL", "XK", "GR", "BG", "RO", "MD",
  "EE", "LV", "LT", "BY", "UA", "RU",
  // Caucasus, Middle East & Central Asia
  "TR", "GE", "AM", "AZ", "KZ", "UZ", "IL", "AE", "SA", "QA", "KW", "JO", "LB", "IR",
  // Asia & Oceania
  "IN", "PK", "BD", "LK", "CN", "HK", "TW", "JP", "KR", "MN", "TH", "VN", "MY", "SG", "ID", "PH", "AU", "NZ",
  // Americas
  "US", "CA", "MX", "GT", "CR", "PA", "CU", "DO", "PR", "CO", "VE", "EC", "PE", "BO", "CL", "AR", "UY", "PY", "BR",
  // Africa
  "EG", "MA", "DZ", "TN", "NG", "GH", "KE", "ZA",
] as const;

/** Picker options for every country, named and sorted in the UI language. */
export function countryOptions(uiLanguage: Language): { value: string; label: string }[] {
  const locale = uiLanguage.toLowerCase();
  return COUNTRY_CODES.map((code) => ({ value: code, label: countryName(code, uiLanguage) })).sort((a, b) =>
    a.label.localeCompare(b.label, locale),
  );
}
