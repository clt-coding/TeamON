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

/** Codes the API can return in ApiError.code. */
export type ApiErrorCode =
  | "invalid_json"
  | "invalid_field"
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
  | "not_owner"
  | "listing_closed"
  | "profile_required"
  | "too_many_listings"
  | "own_listing"
  | "discord_required"
  | "already_applied"
  | "not_applicant"
  | "already_answered"
  | "application_withdrawn"
  | "not_participant"
  | "not_accepted"
  | "image_too_large"
  | "unsupported_image"
  | "internal_error"
  | "network_error";

/** @deprecated Use ApiErrorCode: the codes are not only about auth. */
export type AuthErrorCode = ApiErrorCode;

/** Ranks from the lowest. IRON..DIAMOND have divisions (1-4 = I-IV). */
export const LOL_RANKS = [
  "IRON",
  "BRONZE",
  "SILVER",
  "GOLD",
  "PLATINUM",
  "EMERALD",
  "DIAMOND",
  "MASTER",
  "GRANDMASTER",
  "CHALLENGER",
] as const;
export const LOL_POSITIONS = ["TOP", "JUNGLE", "MID", "BOT", "SUPPORT"] as const;
export const GENDERS = ["FEMALE", "MALE", "OTHER", "UNSPECIFIED"] as const;
export const VOICE_CHAT_PREFS = ["VOICE", "TEXT_ONLY", "ANY"] as const;
export const PLAY_STYLES = ["TOURNAMENT", "RANKED_DUO", "TRYHARD", "CASUAL"] as const;

export type LolRank = (typeof LOL_RANKS)[number];
export type LolPosition = (typeof LOL_POSITIONS)[number];
export type Gender = (typeof GENDERS)[number];
export type VoiceChatPref = (typeof VOICE_CHAT_PREFS)[number];
export type PlayStyle = (typeof PLAY_STYLES)[number];

/** The statuses a player can pick. */
export const PRESENCE_STATUSES = ["ONLINE", "AWAY", "DND", "INVISIBLE"] as const;
/** The statuses other players see: someone INVISIBLE looks OFFLINE. */
export const PLAYER_STATUSES = ["ONLINE", "AWAY", "DND", "OFFLINE"] as const;

export type PresenceStatus = (typeof PRESENCE_STATUSES)[number];
export type PlayerStatus = (typeof PLAYER_STATUSES)[number];

/** The signed-in player's status (POST /api/v1/me/heartbeat, PUT /api/v1/me/status). */
export interface Presence {
  /** What others see now. */
  status: PlayerStatus;
  /** What the player picked: select this one in the status menu. */
  presenceStatus: PresenceStatus;
}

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
  /**
   * "YYYY-MM-DD" (the value of <input type="date">). Private: only in the
   * owner's own profile.
   */
  birthDate: string | null;
  /** Calculated by the API from birthDate; read-only. */
  age: number | null;
  yearsPlaying: number | null;
  voiceChat: VoiceChatPref;
  playStyle: PlayStyle;
  /** "Looking for someone to play with now". */
  lookingNow: boolean;
  bio: string | null;
  favoriteChampions: string[];
  interests: string[];
  /**
   * Full URL of a 512×512 JPEG for <img src>, or null without an avatar.
   * Changed with uploadAvatar / deleteAvatar, not with updateMyProfile.
   */
  avatarUrl: string | null;
  /** What others see now. Changed with sendHeartbeat / setPresenceStatus. */
  status: PlayerStatus;
  /** Private: the status the player picked, e.g. INVISIBLE. Only in the owner's own profile. */
  presenceStatus: PresenceStatus;
  /** ISO 8601. */
  createdAt: string;
  /** ISO 8601. */
  updatedAt: string;
}

/**
 * Another player's profile (GET /api/v1/players/{username}): never has their
 * Discord, birth date or the status they picked (`status` is what they show).
 */
export type PublicPlayerProfile = Omit<PlayerProfile, "discord" | "birthDate" | "presenceStatus">;

/**
 * The editable part of a profile (PUT /api/v1/me/profile). Saving replaces
 * every field, so send all of them: null / [] clears a field.
 */
export type ProfileInput = Pick<
  PlayerProfile,
  | "discord"
  | "riotId"
  | "countryCode"
  | "rank"
  | "rankDivision"
  | "positions"
  | "languages"
  | "gender"
  | "birthDate"
  | "yearsPlaying"
  | "voiceChat"
  | "playStyle"
  | "lookingNow"
  | "bio"
  | "favoriteChampions"
  | "interests"
>;

export const LISTING_TYPES = ["DUO", "TEAM", "TOURNAMENT"] as const;
export const GAME_MODES = ["SOLO_DUO", "FLEX", "RANKED_5V5", "DRAFT", "ARAM", "ARENA", "CLASSIC"] as const;
/** ONE_DAY: just for today; PERMANENT: a steady duo / team. */
export const COMMITMENTS = ["ONE_DAY", "PERMANENT"] as const;
export const LISTING_STATUSES = ["ACTIVE", "CLOSED"] as const;

export type ListingType = (typeof LISTING_TYPES)[number];
export type GameMode = (typeof GAME_MODES)[number];
export type Commitment = (typeof COMMITMENTS)[number];
export type ListingStatus = (typeof LISTING_STATUSES)[number];

/** A post looking for players (GET /api/v1/listings/{id}). */
export interface Listing {
  id: string;
  type: ListingType;
  title: string;
  description: string;
  /** Roles the author is looking for. */
  roles: LolPosition[];
  /** How many players: 1 for DUO, 1-4 otherwise. */
  slots: number;
  gameModes: GameMode[];
  /** Rank range wanted; null = no limit. */
  minRank: LolRank | null;
  maxRank: LolRank | null;
  /** Languages players must speak, e.g. ["PL"]. */
  languages: string[];
  commitment: Commitment;
  voiceRequired: boolean;
  status: ListingStatus;
  /** ISO 8601, set when CLOSED. */
  closedAt: string | null;
  /** ISO 8601. */
  createdAt: string;
  /** ISO 8601. */
  updatedAt: string;
  /** The author's public profile (never their Discord). */
  author: PublicPlayerProfile;
}

export const APPLICATION_STATUSES = ["PENDING", "ACCEPTED", "REJECTED", "WITHDRAWN"] as const;
export type ApplicationStatus = (typeof APPLICATION_STATUSES)[number];

/** A player's application to a listing (POST /api/v1/listings/{id}/applications). */
export interface Application {
  id: string;
  listingId: string;
  applicantId: string;
  /** Optional message to the listing's author. */
  note: string | null;
  status: ApplicationStatus;
  /** ISO 8601: when it left PENDING (answered or withdrawn); null while pending. */
  respondedAt: string | null;
  /** ISO 8601: when it was sent. */
  createdAt: string;
}

/** The player's own application, with its listing (GET /api/v1/me/applications). */
export interface MyApplication extends Application {
  listing: Listing;
}

/** An application to the captain's listing, with the applicant (never their Discord). */
export interface ReceivedApplication extends Application {
  applicant: PublicPlayerProfile;
}

/** The captain's answer to a pending application. */
export type ApplicationDecision = Extract<ApplicationStatus, "ACCEPTED" | "REJECTED">;

/** The other side of an accepted application (GET /api/v1/applications/{id}/contact). */
export interface ApplicationContact {
  userId: string;
  username: string | null;
  /** Their Discord username; null if they haven't saved one. */
  discord: string | null;
}

/** Filter of the application lists; empty: every status for the player, all but WITHDRAWN for the captain. */
export interface ApplicationFilters {
  status?: ApplicationStatus[];
}

/**
 * What the author writes (POST /api/v1/listings, PUT /api/v1/listings/{id}).
 * Saving replaces every field.
 */
export type ListingInput = Pick<
  Listing,
  | "type"
  | "title"
  | "description"
  | "roles"
  | "slots"
  | "gameModes"
  | "minRank"
  | "maxRank"
  | "languages"
  | "commitment"
  | "voiceRequired"
>;

/** A partial update of a listing (patchListing): only the fields to change. */
export type ListingPatch = Partial<ListingInput>;

/** One page of listings. Pass nextCursor as `cursor` for the next one; null on the last page. */
export interface ListingPage {
  listings: Listing[];
  nextCursor: string | null;
}

/** Search of GET /api/v1/listings. Every filter is optional; lists match any of their values. */
export interface ListingFilters {
  type?: ListingType;
  /** Listings for any of these modes. */
  gameModes?: GameMode[];
  /** Listings looking for any of these roles. */
  roles?: LolPosition[];
  /** The author's rank, from / up to (inclusive). Unranked authors are left out. */
  minRank?: LolRank;
  maxRank?: LolRank;
  /** Spoken by the author or required by the listing, e.g. "PL". */
  language?: string;
  voiceRequired?: boolean;
  /** Any of the author's favorite champions (any case). */
  champions?: string[];
  /** Words in the title, description or the author's username. */
  q?: string;
  /** The author's username. */
  author?: string;
  /** Default NEWEST. */
  sort?: "NEWEST" | "OLDEST";
  /** 1-50, default 20. */
  limit?: number;
  /** nextCursor of the previous page. */
  cursor?: string;
}

/** Search of GET /api/v1/me/listings: the player's own listings, active and closed by default. */
export type MyListingFilters = Omit<ListingFilters, "author"> & { status?: ListingStatus[] };
