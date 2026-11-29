/** Ranked tiers from lowest to highest. Each one has an emblem in public/ranks. */
export const RANK_TIERS = [
  "iron",
  "bronze",
  "silver",
  "gold",
  "platinum",
  "emerald",
  "diamond",
  "master",
  "grandmaster",
  "challenger",
] as const;

export type RankTier = (typeof RANK_TIERS)[number];

/** "Gold II" -> "gold", "Master" -> "master". */
export function rankTier(rank: string): string {
  return rank.trim().split(/\s+/)[0]?.toLowerCase() ?? "";
}

/** Position of the rank's tier in RANK_TIERS (Iron = 0); -1 when unranked/unknown. */
export function rankIndex(rank: string): number {
  return RANK_TIERS.indexOf(rankTier(rank) as RankTier);
}

/** Path to the tier emblem; ranks without one fall back to the unranked emblem. */
export function rankEmblem(rank: string): string {
  const index = rankIndex(rank);
  return `/ranks/${index >= 0 ? RANK_TIERS[index] : "unranked"}.png`;
}
