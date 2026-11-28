import { useMemo } from "react";
import type { GameMode, Player, Position } from "../../types";

export function filterPlayers(
  players: Player[],
  positions: Position[],
  search: string,
  gameModes: GameMode[] = [],
) {
  const query = search.trim().toLowerCase();
  return players.filter(
    (player) =>
      (!gameModes.length || player.gameModes.some((mode) => gameModes.includes(mode))) &&
      (!positions.length || player.positions.some((position) => positions.includes(position))) &&
      (player.username.toLowerCase().includes(query) ||
        player.title.toLowerCase().includes(query)),
  );
}

export function useFilteredPlayers(
  players: Player[],
  positions: Position[],
  search: string,
  gameModes: GameMode[] = [],
) {
  return useMemo(
    () => filterPlayers(players, positions, search, gameModes),
    [players, positions, search, gameModes],
  );
}
