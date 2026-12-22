/**
 * Auth endpoints. Sign-in flow:
 *
 *   startEmailAuth(email) → user gets a code → verifyEmailCode(email, code)
 *     → user.registrationComplete ? signed in : show register(...) form
 *   or loginWithPassword(email, password) for users who set a password.
 *
 * Every call that returns AuthResponse stores the new access token, and the
 * refresh token arrives as an httpOnly cookie, so callers only keep `user`.
 */
import type { Language } from "../../types";
import { apiCall, setAccessToken, setRefreshHandler } from "./client";
import type { AuthResponse, User } from "./types";

const AUTH = "/api/v1/auth";

function signedIn(res: AuthResponse) {
  setAccessToken(res.accessToken);
  return res;
}

/** Sends a sign-in code to the email (202). Same answer for new and existing users. */
export async function startEmailAuth(email: string, language: Language = "PL"): Promise<void> {
  await apiCall(`${AUTH}/email/start`, {
    method: "POST",
    body: { email, language: language.toLowerCase() },
    auth: false,
  });
}

/** Checks the code; signs the user in, creating the account on first use. */
export async function verifyEmailCode(email: string, code: string): Promise<AuthResponse> {
  return signedIn(
    await apiCall<AuthResponse>(`${AUTH}/email/verify`, {
      method: "POST",
      body: { email, code },
      auth: false,
    }),
  );
}

/** Signs in with email + password. */
export async function loginWithPassword(email: string, password: string): Promise<AuthResponse> {
  return signedIn(
    await apiCall<AuthResponse>(`${AUTH}/login`, {
      method: "POST",
      body: { email, password },
      auth: false,
    }),
  );
}

export interface RegisterInput {
  username: string;
  password: string;
  passwordConfirm: string;
  /**
   * "YYYY-MM-DD", saved in the new profile. A wrong date or someone under 13
   * throws ApiError "invalid_field" with field "birthDate", and the sign-up
   * isn't finished. Send it in updateMyProfile too: that replaces every field.
   */
  birthDate?: string;
}

/** Finishes sign-up for a signed-in user whose registration isn't complete. */
export async function register(input: RegisterInput): Promise<AuthResponse> {
  return signedIn(await apiCall<AuthResponse>(`${AUTH}/register`, { method: "POST", body: input }));
}

/**
 * Gets a new access token from the refresh cookie. Call it on app start to
 * restore the session; it throws ApiError "invalid_session" when signed out.
 */
export async function refresh(): Promise<AuthResponse> {
  return signedIn(await apiCall<AuthResponse>(`${AUTH}/refresh`, { method: "POST", auth: false }));
}

/** Ends the session and clears the refresh cookie. */
export async function logout(): Promise<void> {
  try {
    await apiCall(`${AUTH}/logout`, { method: "POST", auth: false });
  } finally {
    setAccessToken(null);
  }
}

/** The signed-in user. */
export async function getMe(): Promise<User> {
  const res = await apiCall<{ user: User }>("/api/v1/me");
  return res.user;
}

/**
 * Deletes the signed-in user's account and all their data (profile, avatar,
 * listings, messages…) for good, and signs them out on every device. Ask
 * them to confirm first. When it fails, nothing is deleted and they stay
 * signed in.
 */
export async function deleteAccount(): Promise<void> {
  await apiCall("/api/v1/me", { method: "DELETE" });
  setAccessToken(null);
}

// apiCall refreshes expired access tokens with this.
setRefreshHandler(refresh);
