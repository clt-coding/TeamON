/** Types of the API's JSON bodies (backend/internal/http/handler). */

export type UserRole = "PLAYER" | "ADMIN";

export interface User {
  id: string;
  email: string;
  /** null until the register form is finished. */
  username: string | null;
  role: UserRole;
  emailVerified: boolean;
  /** false → show the register form (username + password). */
  registrationComplete: boolean;
  /** ISO 8601. */
  createdAt: string;
}

/** Answer of verify / login / register / refresh. */
export interface AuthResponse {
  accessToken: string;
  /** ISO 8601. */
  accessTokenExpiresAt: string;
  user: User;
}

export interface HealthResponse {
  status: "ok" | "error";
  database: "ok" | "unreachable";
}

/** Codes the auth endpoints can return in ApiError.code. */
export type AuthErrorCode =
  | "invalid_json"
  | "invalid_email"
  | "invalid_username"
  | "weak_password"
  | "password_mismatch"
  | "invalid_code"
  | "too_many_attempts"
  | "rate_limited"
  | "email_not_sent"
  | "username_taken"
  | "registration_complete"
  | "invalid_session"
  | "invalid_credentials"
  | "account_locked"
  | "unauthorized"
  | "invalid_token"
  | "registration_incomplete"
  | "not_found"
  | "internal_error"
  | "network_error";

export type LolRank =
  | "IRON"
  | "BRONZE"
  | "SILVER"
  | "GOLD"
  | "PLATINUM"
  | "EMERALD"
  | "DIAMOND"
  | "MASTER"
  | "GRANDMASTER"
  | "CHALLENGER";
export type LolPosition = "TOP" | "JUNGLE" | "MID" | "BOT" | "SUPPORT";
export type Gender = "FEMALE" | "MALE" | "OTHER" | "UNSPECIFIED";
export type VoiceChatPref = "VOICE" | "TEXT_ONLY" | "ANY";
export type PlayStyle = "TOURNAMENT" | "RANKED_DUO" | "TRYHARD" | "CASUAL";

/** The signed-in player's own profile (GET /api/v1/me/profile). */
export interface PlayerProfile {
  userId: string;
  username: string | null;
  /** Private: only in the owner's own profile. */
  discord: string | null;
  /** "GameName#TAG". */
  riotId: string | null;
  /** ISO 3166-1 alpha-2, e.g. "PL". */
  countryCode: string | null;
  rank: LolRank | null;
  /** 1-4 for IRON..DIAMOND, null for MASTER+ and unranked. */
  rankDivision: number | null;
  /** Ordered: the first one is the main role. */
  positions: LolPosition[];
  /** ISO 639-1, uppercase, e.g. ["PL", "EN"]. */
  languages: string[];
  gender: Gender;
  age: number | null;
  yearsPlaying: number | null;
  voiceChat: VoiceChatPref;
  playStyle: PlayStyle;
  bio: string | null;
  favoriteChampions: string[];
  interests: string[];
  /** ISO 8601. */
  createdAt: string;
  /** ISO 8601. */
  updatedAt: string;
}
