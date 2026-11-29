import { renderHook } from "@testing-library/react";
import { DEFAULT_FILTERS, type Filters } from "../../data/filters";
import { players } from "../../data/players.mock";
import { filterPlayers, sortPlayers, useFilteredPlayers } from "./useFilteredPlayers";

const run = (changes: Partial<Filters>, search = "") =>
  filterPlayers(players, { ...DEFAULT_FILTERS, ...changes }, search);
const names = (changes: Partial<Filters>, search = "") =>
  run(changes, search)
    .map((p) => p.username)
    .sort();

describe("filterPlayers", () => {
  it("returns everyone with the default filters", () => {
    expect(run({})).toHaveLength(players.length);
  });

  it("filters by any of the selected positions", () => {
    const result = run({ positions: ["Top", "Mid"] });
    expect(result.length).toBeGreaterThan(0);
    expect(
      result.every((p) => p.positions.some((pos) => ["Top", "Mid"].includes(pos))),
    ).toBe(true);
  });

  it("searches username case-insensitively", () => {
    expect(names({}, "nyx")).toEqual(["Nyxie"]);
  });

  it("searches listing titles", () => {
    expect(names({}, "turnieje")).toContain("Rewen");
  });

  it("matches players by any of their roles", () => {
    expect(names({ positions: ["Jungle"] })).toEqual(
      expect.arrayContaining(["Vexon", "Rewen", "Pixel", "Raven"]),
    );
  });

  it("filters by any of the selected game modes", () => {
    const result = run({ gameModes: ["ARAM", "Arena"] });
    expect(result.length).toBeGreaterThan(0);
    expect(
      result.every((p) => p.gameModes.some((m) => ["ARAM", "Arena"].includes(m))),
    ).toBe(true);
  });

  it("filters by an inclusive rank range", () => {
    // Iron (0) to Silver (2).
    expect(names({ rankRange: [0, 2] })).toEqual(["Brix", "Hexa", "Lumi"]);
    // Grandmaster (8) to Challenger (9).
    expect(names({ rankRange: [8, 9] })).toEqual(["Kyo", "Raven"]);
    // A single tier.
    expect(names({ rankRange: [7, 7] })).toEqual(["Noir"]);
  });

  it("filters by language", () => {
    expect(names({ language: "DE" })).toEqual(["Kairos", "Lumi"]);
  });

  it("filters by voice chat", () => {
    expect(names({ voiceChat: "no" })).toEqual(["Brix", "Raven", "Soren"]);
    expect(run({ voiceChat: "yes" })).toHaveLength(players.length - 3);
  });

  it("filters by any of the selected favourite champions", () => {
    expect(names({ champions: ["Lux"] })).toEqual(["Astra", "Lumi", "Nyxie"]);
    expect(names({ champions: ["Lux", "Jinx"] })).toEqual(
      expect.arrayContaining(["Kyo", "Lumi", "Nyxie"]),
    );
  });

  it("stacks every filter with AND", () => {
    expect(names({ positions: ["Jungle"], gameModes: ["Flex"] })).toEqual([
      "Noir",
      "Pixel",
      "Raven",
      "Rewen",
      "Vexon",
    ]);
    expect(names({ positions: ["Jungle"], gameModes: ["Flex"], voiceChat: "no" })).toEqual([
      "Raven",
    ]);
    expect(names({ positions: ["Support"], language: "DE", champions: ["Lux"] })).toEqual([
      "Lumi",
    ]);
    expect(run({ positions: ["Support"], rankRange: [9, 9] })).toEqual([]);
  });

  it("combines filters and search", () => {
    expect(run({ positions: ["Jungle"] }, "nyx")).toEqual([]);
  });
});

describe("useFilteredPlayers", () => {
  it("returns the filtered list", () => {
    const { result } = renderHook(() =>
      useFilteredPlayers(players, { ...DEFAULT_FILTERS, positions: ["Support"] }, ""),
    );
    expect(result.current.every((p) => p.positions.includes("Support"))).toBe(true);
  });
});

describe("sortPlayers", () => {
  const a = { ...players[0], username: "A", postedAt: "2026-11-01" };
  const b = { ...players[0], username: "B", postedAt: "2026-11-20" };
  const c = { ...players[0], username: "C", postedAt: "2026-11-10" };

  it("puts the newest listing first", () => {
    expect(sortPlayers([a, b, c], "newest").map((p) => p.username)).toEqual(["B", "C", "A"]);
  });

  it("puts the oldest listing first", () => {
    expect(sortPlayers([a, b, c], "oldest").map((p) => p.username)).toEqual(["A", "C", "B"]);
  });

  it("does not change the input list", () => {
    const list = [a, b, c];
    sortPlayers(list, "newest");
    expect(list.map((p) => p.username)).toEqual(["A", "B", "C"]);
  });
});
