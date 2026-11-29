import { useMemo } from "react";
import { isFullRankRange, type Filters } from "../../data/filters";
import { rankIndex } from "../../data/ranks";
import { matchesVoiceChat } from "../../data/voiceChat";
import type { Player } from "../../types";

/** True when `selected` is empty (filter off) or shares an item with `values`. */
const matchesAny = <T,>(values: T[], selected: T[]) =>
  !selected.length || values.some((value) => selected.includes(value));

function matchesRank(player: Player, [min, max]: Filters["rankRange"]) {
  if (isFullRankRange([min, max])) return true;
  const index = rankIndex(player.rank);
  return index >= min && index <= max;
}

/** Keeps players that match every active filter and the search text. */
export function filterPlayers(players: Player[], filters: Filters, search: string) {
  const query = search.trim().toLowerCase();
  return players.filter(
    (player) =>
      matchesAny(player.gameModes, filters.gameModes) &&
      matchesAny(player.positions, filters.positions) &&
      matchesRank(player, filters.rankRange) &&
      (!filters.language || player.languages.includes(filters.language)) &&
      matchesVoiceChat(player, filters.voiceChat) &&
      matchesAny(player.favouriteChampions, filters.champions) &&
      (player.username.toLowerCase().includes(query) ||
        player.title.toLowerCase().includes(query)),
  );
}

export function useFilteredPlayers(players: Player[], filters: Filters, search: string) {
  return useMemo(() => filterPlayers(players, filters, search), [players, filters, search]);
}

export type SortOrder = "newest" | "oldest";

/** Returns a new list sorted by listing date; the input is not changed. */
export function sortPlayers(players: Player[], order: SortOrder) {
  const direction = order === "newest" ? -1 : 1;
  return [...players].sort(
    (a, b) => direction * (Date.parse(a.postedAt) - Date.parse(b.postedAt)),
  );
}
