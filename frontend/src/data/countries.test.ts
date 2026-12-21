import { describe, expect, it } from "vitest";
import { countryName } from "../i18n/countryName";
import { COUNTRY_CODES, countryOptions } from "./countries";

describe("COUNTRY_CODES", () => {
  it("holds unique uppercase two-letter codes", () => {
    for (const code of COUNTRY_CODES) expect(code).toMatch(/^[A-Z]{2}$/);
    expect(new Set(COUNTRY_CODES).size).toBe(COUNTRY_CODES.length);
  });

  it("has a real name for every code in both PL and EN", () => {
    for (const code of COUNTRY_CODES) {
      for (const ui of ["PL", "EN"] as const) expect(countryName(code, ui), `${code} in ${ui}`).not.toBe(code);
    }
  });
});

describe("countryOptions", () => {
  it("lists every country sorted by its name in the UI language", () => {
    const options = countryOptions("PL");
    expect(options).toHaveLength(COUNTRY_CODES.length);
    const labels = options.map((option) => option.label);
    expect(labels).toEqual([...labels].sort((a, b) => a.localeCompare(b, "pl")));
  });
});
