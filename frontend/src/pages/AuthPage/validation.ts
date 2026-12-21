// Validation is kept apart from the page so it can be tested on its own.
// Validators return translation keys; the page translates them.
// Username, password and Discord rules match the backend / database.
import type { TranslationKey } from "../../i18n";
import { PROFILE_LIMITS } from "../../lib/api";

export type ProfileFormData = {
  username: string;
  password: string;
  repeatPassword: string;
  discordTag: string;
  age: string;
  country: string;
  languages: string[];
};

export type FormErrors<T> = Partial<Record<keyof T, TranslationKey>>;

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const USERNAME_PATTERN = /^[A-Za-z0-9_.-]{3,32}$/;
const CODE_PATTERN = /^\d{6}$/;

export const MIN_PASSWORD_LENGTH = 8;
export const MAX_PASSWORD_LENGTH = 128;

export function validateEmail(email: string): TranslationKey | undefined {
  const value = email.trim();
  if (!value) return "auth.error.emailRequired";
  if (!EMAIL_PATTERN.test(value)) return "auth.error.emailInvalid";
  return undefined;
}

export function validateCode(code: string): TranslationKey | undefined {
  return CODE_PATTERN.test(code.trim()) ? undefined : "auth.error.codeFormat";
}

export function validateProfile(data: ProfileFormData): FormErrors<ProfileFormData> {
  const errors: FormErrors<ProfileFormData> = {};

  const username = data.username.trim();
  if (!username) errors.username = "auth.error.usernameRequired";
  else if (!USERNAME_PATTERN.test(username)) errors.username = "auth.error.usernameFormat";

  const passwordLength = [...data.password].length;
  if (!data.password) errors.password = "auth.error.passwordRequired";
  else if (passwordLength < MIN_PASSWORD_LENGTH || passwordLength > MAX_PASSWORD_LENGTH)
    errors.password = "auth.error.passwordLength";

  if (!data.repeatPassword) errors.repeatPassword = "auth.error.repeatRequired";
  else if (data.password !== data.repeatPassword) errors.repeatPassword = "auth.error.passwordMismatch";

  const discord = data.discordTag.trim();
  if (!discord) errors.discordTag = "auth.error.discordRequired";
  else if (discord.length < 2 || discord.length > 64) errors.discordTag = "auth.error.discordLength";

  const age = Number(data.age);
  if (!data.age.trim() || !Number.isInteger(age) || age < 13 || age > 100) errors.age = "auth.error.age";

  if (!data.country) errors.country = "auth.error.countryRequired";

  if (data.languages.length === 0) errors.languages = "auth.error.languagesRequired";
  else if (data.languages.length > PROFILE_LIMITS.languages) errors.languages = "profile.editModal.error.languagesTooMany";

  return errors;
}
