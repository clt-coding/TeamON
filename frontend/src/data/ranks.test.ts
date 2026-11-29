import { RANK_TIERS, rankEmblem, rankIndex, rankTier } from "./ranks";

describe("rankTier", () => {
  it("returns the lowercased tier name", () => {
    expect(rankTier("Gold II")).toBe("gold");
    expect(rankTier("Master")).toBe("master");
  });
});

describe("rankIndex", () => {
  it("orders tiers from Iron to Challenger", () => {
    expect(RANK_TIERS[0]).toBe("iron");
    expect(RANK_TIERS.at(-1)).toBe("challenger");
    expect(rankIndex("Iron IV")).toBe(0);
    expect(rankIndex("Emerald I")).toBe(5);
    expect(rankIndex("Grandmaster")).toBe(8);
    expect(rankIndex("Challenger")).toBe(9);
  });

  it("returns -1 for unranked or unknown ranks", () => {
    expect(rankIndex("Unranked")).toBe(-1);
    expect(rankIndex("")).toBe(-1);
  });
});

describe("rankEmblem", () => {
  it("points to the tier emblem", () => {
    expect(rankEmblem("Gold II")).toBe("/ranks/gold.png");
    expect(rankEmblem("Diamond IV")).toBe("/ranks/diamond.png");
    expect(rankEmblem("Emerald I")).toBe("/ranks/emerald.png");
  });

  it("falls back to the unranked emblem for unknown tiers", () => {
    expect(rankEmblem("Unranked")).toBe("/ranks/unranked.png");
    expect(rankEmblem("")).toBe("/ranks/unranked.png");
  });
});
