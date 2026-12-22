/**
 * Player profile endpoints. They need a finished registration: otherwise they
 * throw ApiError "registration_incomplete" (403).
 */
import { apiCall, apiUrl } from "./client";
import { LOL_RANKS } from "./types";
import type { LolRank, PlayerProfile, ProfileInput, PublicPlayerProfile } from "./types";

/** The API's limits (backend/internal/domain/profile.go), for form validation. */
export const PROFILE_LIMITS = {
  discord: { min: 2, max: 64 },
  /** Of the age on the day of saving, calculated from birthDate. */
  age: { min: 13, max: 100 },
  yearsPlaying: { min: 0, max: 30 },
  bioLength: 1000,
  languages: 10,
  favoriteChampions: 5,
  interests: 10,
  /** Characters of one favorite champion or interest. */
  tagLength: 32,
} as const;

/** IRON..DIAMOND have a division (1-4 = I-IV); MASTER and above don't. */
export function rankHasDivision(rank: LolRank | null): boolean {
  return rank !== null && LOL_RANKS.indexOf(rank) < LOL_RANKS.indexOf("MASTER");
}

/**
 * The signed-in player's profile, including their Discord and birth date.
 * null when they have never saved one: show an empty profile form.
 */
export async function getMyProfile(signal?: AbortSignal): Promise<PlayerProfile | null> {
  const res = await apiCall<{ profile: PlayerProfile | null }>("/api/v1/me/profile", { signal });
  return res.profile && withFullAvatarUrl(res.profile);
}

/**
 * Saves the signed-in player's profile and returns it as saved (trimmed,
 * codes uppercased, duplicates removed). The first save creates it.
 *
 * Every field is replaced, so pass the whole form, e.g. one started with
 * toProfileInput(await getMyProfile()). A full PlayerProfile works too: only
 * the editable fields are sent.
 *
 * An invalid field throws ApiError "invalid_field" (400) whose `field` names
 * it ("riotId", "birthDate"…) and whose message says what is wrong. A saved Discord
 * can be changed but not removed: sending it empty gives "invalid_field" for
 * "discord".
 */
export async function updateMyProfile(input: ProfileInput, signal?: AbortSignal): Promise<PlayerProfile> {
  const res = await apiCall<{ profile: PlayerProfile }>("/api/v1/me/profile", {
    method: "PUT",
    body: toProfileInput(input),
    signal,
  });
  return withFullAvatarUrl(res.profile);
}

/**
 * Another player's public profile (without Discord and birth date), by username in any case.
 * Throws ApiError "not_found" (404) when there is no such player or they
 * haven't saved a profile yet.
 */
export async function getPlayerProfile(username: string, signal?: AbortSignal): Promise<PublicPlayerProfile> {
  const res = await apiCall<{ profile: PublicPlayerProfile }>(
    `/api/v1/players/${encodeURIComponent(username)}`,
    { signal },
  );
  return withFullAvatarUrl(res.profile);
}

/** The API sends avatarUrl as a path; components get a full URL for <img src>. */
export function withFullAvatarUrl<T extends { avatarUrl: string | null }>(profile: T): T {
  return profile.avatarUrl ? { ...profile, avatarUrl: apiUrl(profile.avatarUrl) } : profile;
}

/**
 * The editable fields of a profile, as a new object the form may change
 * (lists are copied). null (never saved) gives an empty profile with the
 * API's defaults.
 */
export function toProfileInput(profile: ProfileInput | null): ProfileInput {
  if (!profile) {
    return {
      discord: null,
      riotId: null,
      countryCode: null,
      rank: null,
      rankDivision: null,
      positions: [],
      languages: [],
      gender: "UNSPECIFIED",
      birthDate: null,
      yearsPlaying: null,
      voiceChat: "ANY",
      playStyle: "CASUAL",
      lookingNow: false,
      bio: null,
      favoriteChampions: [],
      interests: [],
    };
  }
  return {
    discord: profile.discord,
    riotId: profile.riotId,
    countryCode: profile.countryCode,
    rank: profile.rank,
    rankDivision: profile.rankDivision,
    positions: [...profile.positions],
    languages: [...profile.languages],
    gender: profile.gender,
    birthDate: profile.birthDate,
    yearsPlaying: profile.yearsPlaying,
    voiceChat: profile.voiceChat,
    playStyle: profile.playStyle,
    lookingNow: profile.lookingNow,
    bio: profile.bio,
    favoriteChampions: [...profile.favoriteChampions],
    interests: [...profile.interests],
  };
}
