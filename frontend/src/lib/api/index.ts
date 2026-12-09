export { API_URL, ApiError, apiCall, getAccessToken, setAccessToken } from "./client";
export type { ApiCallOptions, HttpMethod } from "./client";
export { getMe, loginWithPassword, logout, refresh, register, startEmailAuth, verifyEmailCode } from "./auth";
export type { RegisterInput } from "./auth";
export { getHealth } from "./health";
export { getMyProfile } from "./profile";
export type {
  AuthErrorCode,
  AuthResponse,
  Gender,
  HealthResponse,
  LolPosition,
  LolRank,
  PlayerProfile,
  PlayStyle,
  User,
  UserRole,
  VoiceChatPref,
} from "./types";
