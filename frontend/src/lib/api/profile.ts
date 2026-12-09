/**
 * Player profile endpoints. Need a finished registration: otherwise they
 * throw ApiError "registration_incomplete" (403).
 */
import { apiCall } from "./client";
import type { PlayerProfile } from "./types";

/**
 * The signed-in player's profile, including their Discord.
 * null when they have never saved one: show an empty profile form.
 */
export async function getMyProfile(signal?: AbortSignal): Promise<PlayerProfile | null> {
  const res = await apiCall<{ profile: PlayerProfile | null }>("/api/v1/me/profile", { signal });
  return res.profile;
}
