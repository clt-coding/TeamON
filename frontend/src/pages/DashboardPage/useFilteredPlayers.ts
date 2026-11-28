import { useMemo } from "react";
import { matchesVoiceChat, type VoiceChatFilter } from "../../data/voiceChat";
import type { GameMode, Player, Position } from "../../types";

export function filterPlayers(
  players: Player[],
  positions: Position[],
  search: string,
  gameModes: GameMode[] = [],
  voiceChat: VoiceChatFilter = "any",
  language = "",
) {
  const query = search.trim().toLowerCase();
  return players.filter(
    (player) =>
      matchesVoiceChat(player, voiceChat) &&
      (!language || player.languages.includes(language)) &&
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
  voiceChat: VoiceChatFilter = "any",
  language = "",
) {
  return useMemo(
    () => filterPlayers(players, positions, search, gameModes, voiceChat, language),
    [players, positions, search, gameModes, voiceChat, language],
  );
}

export type SortOrder = "newest" | "oldest";

/** Returns a new list sorted by listing date; the input is not changed. */
export function sortPlayers(players: Player[], order: SortOrder) {
  const direction = order === "newest" ? -1 : 1;
  return [...players].sort(
    (a, b) => direction * (Date.parse(a.postedAt) - Date.parse(b.postedAt)),
  );
}
