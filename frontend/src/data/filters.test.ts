import { CHAMPIONS } from "./champions";
import { countActiveFilters, DEFAULT_FILTERS, isFullRankRange } from "./filters";
import { players } from "../test/players";

describe("countActiveFilters", () => {
  it("is 0 for the defaults", () => {
    expect(countActiveFilters(DEFAULT_FILTERS)).toBe(0);
  });

  it("counts each narrowed filter once", () => {
    expect(
      countActiveFilters({
        gameModes: ["ARAM", "Flex"],
        positions: ["Top"],
        rankRange: [2, 5],
        language: "PL",
        voiceChat: "no",
        champions: ["Lux", "Ahri"],
      }),
    ).toBe(6);
    expect(countActiveFilters({ ...DEFAULT_FILTERS, rankRange: [0, 8] })).toBe(1);
  });
});

describe("isFullRankRange", () => {
  it("is true only for Iron to Challenger", () => {
    expect(isFullRankRange([0, 9])).toBe(true);
    expect(isFullRankRange([1, 9])).toBe(false);
  });
});

describe("CHAMPIONS", () => {
  it("is sorted with no duplicates", () => {
    expect(new Set(CHAMPIONS).size).toBe(CHAMPIONS.length);
    expect([...CHAMPIONS].sort((a, b) => a.localeCompare(b, "en"))).toEqual(CHAMPIONS);
  });

  it("contains every favourite champion used in the test players", () => {
    for (const name of players.flatMap((p) => p.favouriteChampions)) {
      expect(CHAMPIONS).toContain(name);
    }
  });
});
