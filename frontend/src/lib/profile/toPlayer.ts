// Maps API profiles (uppercase enums, separate rank division) to the UI
// Player shape (title case, "Gold II"), and the edit form's values back to
// the API's ProfileInput.
import { NO_VOICE_CHAT } from "../../data/voiceChat";
import type {
  GameMode as ApiGameMode,
  Listing,
  LolPosition,
  LolRank,
  ProfileInput,
  PublicPlayerProfile,
  VoiceChatPref,
} from "../api";
import type { GameMode, Player, Position } from "../../types";

/** Shown when the player has no photo yet. */
export const PLACEHOLDER_AVATAR = "/avatar-placeholder.svg";

/** Value of Player.voiceChat for players who use voice chat. */
export const VOICE_CHAT = "Discord";

const ROMAN = ["I", "II", "III", "IV"];

const title = (value: string) => value.charAt(0) + value.slice(1).toLowerCase();

export const positionFromApi = (position: LolPosition) => title(position) as Position;
export const positionToApi = (position: Position) => position.toUpperCase() as LolPosition;

const GAME_MODE_LABELS: Record<ApiGameMode, GameMode> = {
  SOLO_DUO: "Solo/Duo",
  FLEX: "Flex",
  RANKED_5V5: "5v5 ranked",
  DRAFT: "Draft",
  ARAM: "ARAM",
  ARENA: "Arena",
  CLASSIC: "Classic",
};

export const gameModeFromApi = (mode: ApiGameMode) => GAME_MODE_LABELS[mode];
export const gameModeToApi = (mode: GameMode) =>
  (Object.keys(GAME_MODE_LABELS) as ApiGameMode[]).find((key) => GAME_MODE_LABELS[key] === mode)!;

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

/** "ANY" (no preference) counts as voice chat, like on listings. */
export const usesVoiceChat = (pref: VoiceChatPref) => pref !== "TEXT_ONLY";

export const voiceChatFromApi = (pref: VoiceChatPref) => (usesVoiceChat(pref) ? VOICE_CHAT : NO_VOICE_CHAT);

/** What the sign-up form saved on this device (see context/AuthContext/profileStore). */
export type Registration = { discordTag: string; age: number; country: string; languages: string[] };

/**
 * A player's profile as a UI Player. Without a saved profile it uses the
 * account (username) and what the sign-up form kept on this device.
 */
export function toPlayer(
  profile: PublicPlayerProfile | null,
  account: { username: string | null; createdAt: string } | null = null,
  registration: Registration | null = null,
): Player {
  const rank = formatRank(profile?.rank ?? null, profile?.rankDivision ?? null);
  return {
    // UI ids are numbers for the mock data; API players are never in that list.
    id: 0,
    username: profile?.username ?? account?.username ?? "",
    age: profile?.age ?? registration?.age ?? 0,
    flag: profile?.countryCode ?? registration?.country ?? "",
    languages: profile?.languages.length ? profile.languages : (registration?.languages ?? []),
    positions: (profile?.positions ?? []).map(positionFromApi),
    gameModes: [],
    postedAt: profile?.updatedAt ?? account?.createdAt ?? "",
    rank,
    title: "",
    description: "",
    image: profile?.avatarUrl ?? PLACEHOLDER_AVATAR,
    online: true,
    // 0 = not given: the card and the listing details then leave it out.
    yearsPlaying: profile?.yearsPlaying ?? 0,
    voiceChat: voiceChatFromApi(profile?.voiceChat ?? "ANY"),
    favouriteChampions: profile?.favoriteChampions ?? [],
    bio: profile?.bio ?? "",
    interests: profile?.interests ?? [],
    games: [{ name: "League of Legends", rank, hoursPlayed: 0 }],
  };
}

/**
 * An API listing as a UI Player: the author's profile with the listing's
 * headline, description, game modes and date. `id` must be unique among the
 * shown cards and must not clash with the mock players' positive ids.
 */
export function listingToPlayer(listing: Listing, id: number): Player {
  return {
    ...toPlayer(listing.author),
    id,
    listingId: listing.id,
    title: listing.title,
    description: listing.description,
    gameModes: listing.gameModes.map(gameModeFromApi),
    postedAt: listing.createdAt,
  };
}

/** A new photo, no photo, or the current one. */
export type AvatarChange = { type: "keep" } | { type: "upload"; file: File } | { type: "remove" };

/** The fields the edit form changes, in API form. */
export type ProfileEdits = Pick<
  ProfileInput,
  "age" | "countryCode" | "bio" | "languages" | "positions" | "rank" | "rankDivision"
> &
  // Set by the new listing form; the profile edit form keeps the saved values.
  Partial<Pick<ProfileInput, "yearsPlaying" | "favoriteChampions">> & {
    /** Yes / no; see mergeProfileEdits for how it maps to VoiceChatPref. */
    voiceChat: boolean;
  };

/**
 * The whole ProfileInput to save: `base` (the saved profile, so fields the
 * form doesn't show, like Discord, stay as they are) with the edits on top.
 * An unchanged voice chat answer keeps the saved preference (e.g. ANY).
 */
export function mergeProfileEdits(base: ProfileInput, edits: ProfileEdits): ProfileInput {
  const { voiceChat, ...fields } = edits;
  return {
    ...base,
    ...fields,
    voiceChat: voiceChat === usesVoiceChat(base.voiceChat) ? base.voiceChat : voiceChat ? "VOICE" : "TEXT_ONLY",
  };
}
