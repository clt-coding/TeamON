// Maps the API profile (uppercase enums, separate rank division) to the UI
// Player shape (title case, "Gold II") and back.
import { NO_VOICE_CHAT } from "../../data/voiceChat";
import type { LolPosition, LolRank, PlayerProfile, User, VoiceChatPref } from "../api";
import type { Player, Position } from "../../types";

/** Shown when the player has no photo yet. */
export const PLACEHOLDER_AVATAR = "/avatar-placeholder.svg";

/** Value of Player.voiceChat for players who use voice chat. */
export const VOICE_CHAT = "Discord";

const ROMAN = ["I", "II", "III", "IV"];

const title = (value: string) => value.charAt(0) + value.slice(1).toLowerCase();

export const positionFromApi = (position: LolPosition) => title(position) as Position;
export const positionToApi = (position: Position) => position.toUpperCase() as LolPosition;

/** ("GOLD", 2) -> "Gold II", ("MASTER", null) -> "Master", null -> "Unranked". */
export function formatRank(rank: LolRank | null, division: number | null): string {
  if (!rank) return "Unranked";
  const roman = division ? ROMAN[division - 1] : undefined;
  return roman ? `${title(rank)} ${roman}` : title(rank);
}

/** "Gold II" -> { rank: "GOLD", division: 2 }; anything unknown -> unranked. */
export function parseRank(value: string): { rank: LolRank | null; division: number | null } {
  const [tier = "", roman] = value.trim().split(/\s+/);
  if (!tier || tier.toLowerCase() === "unranked") return { rank: null, division: null };
  const index = roman ? ROMAN.indexOf(roman.toUpperCase()) : -1;
  return { rank: tier.toUpperCase() as LolRank, division: index >= 0 ? index + 1 : null };
}

export const voiceChatFromApi = (pref: VoiceChatPref) =>
  pref === "TEXT_ONLY" ? NO_VOICE_CHAT : VOICE_CHAT;

/** What the sign-up form saved locally (see context/AuthContext/profileStore). */
type Registration = { age: number; country: string; languages: string[] };

/**
 * The signed-in player as a UI Player. Uses the API profile when there is one,
 * else what the registration form saved locally.
 */
export function toPlayer(
  profile: PlayerProfile | null,
  user: User,
  registration: Registration | null = null,
): Player {
  const rank = formatRank(profile?.rank ?? null, profile?.rankDivision ?? null);
  return {
    // UI ids are numbers for the mock data; the signed-in player is never in that list.
    id: 0,
    username: profile?.username ?? user.username ?? "",
    age: profile?.age ?? registration?.age ?? 0,
    flag: profile?.countryCode ?? registration?.country ?? "",
    languages: profile?.languages.length ? profile.languages : (registration?.languages ?? []),
    positions: (profile?.positions ?? []).map(positionFromApi),
    gameModes: [],
    postedAt: profile?.updatedAt ?? user.createdAt,
    rank,
    title: "",
    description: "",
    image: PLACEHOLDER_AVATAR,
    online: true,
    yearsPlaying: profile?.yearsPlaying ?? 0,
    voiceChat: voiceChatFromApi(profile?.voiceChat ?? "ANY"),
    favouriteChampions: profile?.favoriteChampions ?? [],
    bio: profile?.bio ?? "",
    interests: profile?.interests ?? [],
    games: [{ name: "League of Legends", rank, hoursPlayed: 0 }],
  };
}

/** Fields of the profile the edit form can change. */
export type PlayerEdits = Pick<
  Player,
  "username" | "age" | "flag" | "bio" | "positions" | "languages" | "voiceChat" | "rank" | "image"
>;

/** The player with the edits on top; the games list follows the new rank. */
export function applyEdits(player: Player, edits: PlayerEdits | null): Player {
  if (!edits) return player;
  return {
    ...player,
    ...edits,
    games: player.games.map((game) =>
      game.name === "League of Legends" ? { ...game, rank: edits.rank } : game,
    ),
  };
}

/** The edits in API form, for PUT /api/v1/me/profile once the backend has it. */
export function toProfileUpdate(edits: PlayerEdits) {
  const { rank, division } = parseRank(edits.rank);
  return {
    username: edits.username,
    age: edits.age || null,
    countryCode: edits.flag || null,
    bio: edits.bio || null,
    positions: edits.positions.map(positionToApi),
    languages: edits.languages,
    voiceChat: (edits.voiceChat === NO_VOICE_CHAT ? "TEXT_ONLY" : "VOICE") as VoiceChatPref,
    rank,
    rankDivision: division,
    avatarUrl: edits.image === PLACEHOLDER_AVATAR ? null : edits.image,
  };
}
