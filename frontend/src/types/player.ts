export type Position = "Top" | "Jungle" | "Mid" | "Bot" | "Support";

export type GameMode =
  | "Solo/Duo"
  | "Flex"
  | "5v5 ranked"
  | "Draft"
  | "ARAM"
  | "Arena"
  | "Classic";

export type Language = "PL" | "EN";
export type Theme = "dark" | "light" | "system";
export type ResolvedTheme = "dark" | "light";

export type Game = {
  name: string;
  rank: string;
  hoursPlayed: number;
};

export type Player = {
  id: number;
  /** The API listing id; only on listings loaded from the API. */
  listingId?: string;
  username: string;
  age: number;
  /** ISO country code ("PL", "DE"…); the name is shown in the UI language via countryName(). */
  flag: string;
  languages: string[];
  /** Roles the player plays; the first one is their main role. */
  positions: Position[];
  /** Game modes the player wants to play. */
  gameModes: GameMode[];
  /** When the listing was posted (ISO date), used for newest/oldest sorting. */
  postedAt: string;
  rank: string;
  /** Short listing headline, e.g. "Szukam osoby do grania wieczorkami :)" */
  title: string;
  /** Longer listing description shown in the listing detail modal. */
  description: string;
  image: string;
  online: boolean;
  yearsPlaying: number;
  voiceChat: string;
  favouriteChampions: string[];
  bio: string;
  interests: string[];
  games: Game[];
};