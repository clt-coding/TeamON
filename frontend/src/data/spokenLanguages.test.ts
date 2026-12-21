import { describe, expect, it } from "vitest";
import { languageName, SPOKEN_LANGUAGES, spokenLanguageOptions } from "./spokenLanguages";

describe("SPOKEN_LANGUAGES", () => {
  it("holds unique uppercase two-letter ISO 639-1 codes", () => {
    for (const code of SPOKEN_LANGUAGES) expect(code).toMatch(/^[A-Z]{2}$/);
    expect(new Set(SPOKEN_LANGUAGES).size).toBe(SPOKEN_LANGUAGES.length);
  });

  it("has a real name for every code in both PL and EN", () => {
    for (const code of SPOKEN_LANGUAGES) {
      for (const ui of ["PL", "EN"] as const) {
        const name = languageName(code, ui);
        expect(name, `${code} in ${ui}`).not.toBe(code);
        expect(name.charAt(0), `${code} in ${ui}`).toBe(name.charAt(0).toLocaleUpperCase());
      }
    }
  });
});

describe("languageName", () => {
  it("names languages in the UI language, capitalised", () => {
    expect(languageName("DE", "PL")).toBe("Niemiecki");
    expect(languageName("DE", "EN")).toBe("German");
    expect(languageName("HU", "PL")).toBe("Węgierski");
  });
});

describe("spokenLanguageOptions", () => {
  it("lists every language sorted by its name in the UI language", () => {
    const options = spokenLanguageOptions("PL");
    expect(options).toHaveLength(SPOKEN_LANGUAGES.length);
    const labels = options.map((option) => option.label);
    expect(labels).toEqual([...labels].sort((a, b) => a.localeCompare(b, "pl")));
  });
});
