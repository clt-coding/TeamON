// Rules match the backend / database (users.username, player_profiles).
import type { TranslationKey } from "../../../../i18n";
import type { RankTier } from "../../../../data/ranks";
import type { Position } from "../../../../types";

export type EditProfileForm = {
  username: string;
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
  image: string;
};

export type EditProfileErrors = Partial<Record<keyof EditProfileForm, TranslationKey>>;

const USERNAME_PATTERN = /^[A-Za-z0-9_.-]{3,32}$/;
export const MAX_BIO_LENGTH = 1000;
/** More roles than this means Fill (all five). */
export const MAX_ROLES = 4;

/** Tiers without divisions. */
export const hasDivisions = (tier: RankTier | "") =>
  tier !== "" && tier !== "master" && tier !== "grandmaster" && tier !== "challenger";

export function validateEditProfile(form: EditProfileForm): EditProfileErrors {
  const errors: EditProfileErrors = {};

  const username = form.username.trim();
  if (!username) errors.username = "profile.editModal.error.nicknameRequired";
  else if (!USERNAME_PATTERN.test(username)) errors.username = "profile.editModal.error.nicknameFormat";

  const age = Number(form.age);
  if (!form.age.trim() || !Number.isInteger(age) || age < 13 || age > 100)
    errors.age = "profile.editModal.error.age";

  if ([...form.bio].length > MAX_BIO_LENGTH) errors.bio = "profile.editModal.error.bioLength";

  if (form.languages.length === 0) errors.languages = "profile.editModal.error.languagesRequired";

  const roles = form.positions.length;
  if (roles === 0 || (roles > MAX_ROLES && roles !== 5))
    errors.positions = "profile.editModal.error.rolesRequired";

  if (hasDivisions(form.rankTier) && !/^[1-4]$/.test(form.rankDivision))
    errors.rankDivision = "profile.editModal.error.divisionRequired";

  return errors;
}
