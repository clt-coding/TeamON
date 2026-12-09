import type { TranslationKey } from "../../i18n";
import { ApiError } from "../../lib/api";

const MESSAGES: Record<string, TranslationKey> = {
  invalid_email: "auth.error.emailInvalid",
  invalid_code: "auth.api.invalidCode",
  too_many_attempts: "auth.api.tooManyAttempts",
  rate_limited: "auth.api.rateLimited",
  email_not_sent: "auth.api.emailNotSent",
  network_error: "auth.api.network",
  invalid_credentials: "auth.api.invalidCredentials",
  account_locked: "auth.api.accountLocked",
  username_taken: "auth.api.usernameTaken",
  invalid_username: "auth.error.usernameFormat",
  weak_password: "auth.error.passwordLength",
  password_mismatch: "auth.error.passwordMismatch",
  invalid_session: "auth.api.invalidSession",
  unauthorized: "auth.api.invalidSession",
};

/** Translation key of the message to show for an error thrown by lib/api. */
export function authErrorKey(error: unknown): TranslationKey {
  return (error instanceof ApiError && MESSAGES[error.code]) || "auth.api.generic";
}

/** The API error code, or undefined for other errors. */
export function apiErrorCode(error: unknown): string | undefined {
  return error instanceof ApiError ? error.code : undefined;
}
