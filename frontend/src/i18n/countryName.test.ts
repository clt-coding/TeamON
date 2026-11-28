import { countryName } from "./countryName";

describe("countryName", () => {
  it("names the country in the selected language", () => {
    expect(countryName("PL", "PL")).toBe("Polska");
    expect(countryName("PL", "EN")).toBe("Poland");
    expect(countryName("DE", "EN")).toBe("Germany");
  });

  it("falls back to the code when it is not a valid country code", () => {
    expect(countryName("??", "EN")).toBe("??");
  });
});
