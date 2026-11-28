import { renderHook } from "@testing-library/react";
import { players } from "../../data/players.mock";
import { filterPlayers, sortPlayers, useFilteredPlayers } from "./useFilteredPlayers";

describe("filterPlayers", () => {
  it("returns everyone with no filters", () => {
    expect(filterPlayers(players, [], "")).toHaveLength(players.length);
  });

  it("filters by any of the selected positions", () => {
    const result = filterPlayers(players, ["Top", "Mid"], "");
    expect(result.length).toBeGreaterThan(0);
    expect(
      result.every((p) => p.positions.some((pos) => ["Top", "Mid"].includes(pos))),
    ).toBe(true);
  });

  it("searches username case-insensitively", () => {
    expect(filterPlayers(players, [], "nyx").map((p) => p.username)).toEqual([
      "Nyxie",
    ]);
  });

  it("searches listing titles", () => {
    expect(
      filterPlayers(players, [], "turnieje").map((p) => p.username),
    ).toContain("Rewen");
  });

  it("matches players by any of their roles", () => {
    const result = filterPlayers(players, ["Jungle"], "").map((p) => p.username);
    expect(result).toEqual(expect.arrayContaining(["Vexon", "Rewen", "Pixel"]));
  });

  it("filters by any of the selected game modes", () => {
    const result = filterPlayers(players, [], "", ["ARAM", "Arena"]);
    expect(result.length).toBeGreaterThan(0);
    expect(
      result.every((p) => p.gameModes.some((m) => ["ARAM", "Arena"].includes(m))),
    ).toBe(true);
  });

  it("combines game mode and role", () => {
    expect(
      filterPlayers(players, ["Jungle"], "", ["Flex"]).map((p) => p.username).sort(),
    ).toEqual(["Noir", "Pixel", "Rewen", "Vexon"]);
  });

  it("combines position and search", () => {
    expect(filterPlayers(players, ["Jungle"], "nyx")).toEqual([]);
  });
});

describe("useFilteredPlayers", () => {
  it("returns the filtered list", () => {
    const { result } = renderHook(() =>
      useFilteredPlayers(players, ["Support"], ""),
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
