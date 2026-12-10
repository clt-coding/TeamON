// Limits come from the API (PROFILE_LIMITS, backend/internal/domain/profile.go).
import type { TranslationKey } from "../../../../i18n";
import type { RankTier } from "../../../../data/ranks";
import { PROFILE_LIMITS } from "../../../../lib/api";
import type { Position } from "../../../../types";

export type EditProfileForm = {
  /** "" = not given. */
  age: string;
  /** ISO country code; "" = not set. */
  country: string;
  bio: string;
  languages: string[];
  /** Up to 4 roles, or all 5 for Fill. */
  positions: Position[];
  /** "" = unranked. */
  rankTier: RankTier | "";
  /** "1".."4"; "" for Master and above or unranked. */
  rankDivision: string;
  voiceChat: boolean;
};

export type EditProfileErrors = Partial<Record<keyof EditProfileForm, TranslationKey>>;

export const MAX_BIO_LENGTH = PROFILE_LIMITS.bioLength;
/** More roles than this means Fill (all five). */
export const MAX_ROLES = 4;

/** Tiers without divisions. */
export const hasDivisions = (tier: RankTier | "") =>
  tier !== "" && tier !== "master" && tier !== "grandmaster" && tier !== "challenger";

export function validateEditProfile(form: EditProfileForm): EditProfileErrors {
  const errors: EditProfileErrors = {};
  const { min, max } = PROFILE_LIMITS.age;

  if (form.age.trim()) {
    const age = Number(form.age);
    if (!Number.isInteger(age) || age < min || age > max) errors.age = "profile.editModal.error.age";
  }

  if ([...form.bio].length > MAX_BIO_LENGTH) errors.bio = "profile.editModal.error.bioLength";

  if (form.languages.length === 0) errors.languages = "profile.editModal.error.languagesRequired";
  else if (form.languages.length > PROFILE_LIMITS.languages)
    errors.languages = "profile.editModal.error.languagesTooMany";

  const roles = form.positions.length;
  if (roles === 0 || (roles > MAX_ROLES && roles !== 5))
    errors.positions = "profile.editModal.error.rolesRequired";

  if (hasDivisions(form.rankTier) && !/^[1-4]$/.test(form.rankDivision))
    errors.rankDivision = "profile.editModal.error.divisionRequired";

  return errors;
}
