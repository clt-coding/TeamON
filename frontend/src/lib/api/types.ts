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
