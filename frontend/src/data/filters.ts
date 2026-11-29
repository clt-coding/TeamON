import type { GameMode, Position } from "../types";
import { RANK_TIERS } from "./ranks";
import type { VoiceChatFilter } from "./voiceChat";

/** Inclusive range of indexes into RANK_TIERS. */
export type RankRange = [number, number];

export type Filters = {
  gameModes: GameMode[];
  positions: Position[];
  rankRange: RankRange;
  /** Language code (e.g. "PL"); "" means any language. */
  language: string;
  voiceChat: VoiceChatFilter;
  champions: string[];
};

export const FULL_RANK_RANGE: RankRange = [0, RANK_TIERS.length - 1];

export const DEFAULT_FILTERS: Filters = {
  gameModes: [],
  positions: [],
  rankRange: FULL_RANK_RANGE,
  language: "",
  voiceChat: "any",
  champions: [],
};

export const isFullRankRange = ([min, max]: RankRange) =>
  min === FULL_RANK_RANGE[0] && max === FULL_RANK_RANGE[1];

/** How many filters narrow the results (each filter counts once). */
export function countActiveFilters(filters: Filters): number {
  return [
    filters.gameModes.length > 0,
    filters.positions.length > 0,
    !isFullRankRange(filters.rankRange),
    filters.language !== "",
    filters.voiceChat !== "any",
    filters.champions.length > 0,
  ].filter(Boolean).length;
}
