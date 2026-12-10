// Limits come from the API (LISTING_LIMITS, PROFILE_LIMITS; see
// backend/internal/domain/listing.go and profile.go).
import type { RankTier } from "../../data/ranks";
import type { TranslationKey } from "../../i18n";
import { LISTING_LIMITS, PROFILE_LIMITS } from "../../lib/api";
import type { GameMode, Position } from "../../types";
import { hasDivisions, MAX_ROLES } from "../ProfilePage/components/EditProfileModal/validation";

export type NewListingForm = {
  /** Short headline shown on the card. */
  title: string;
  description: string;
  /** Up to 4 roles, or all 5 for Fill; the first one is the main role. */
  positions: Position[];
  /** "" = unranked. */
  rankTier: RankTier | "";
  /** "1".."4"; "" for Master and above or unranked. */
  rankDivision: string;
  languages: string[];
  voiceChat: boolean;
  /** "" = not given. */
  yearsPlaying: string;
  champions: string[];
  gameModes: GameMode[];
};

export type NewListingErrors = Partial<Record<keyof NewListingForm, TranslationKey>>;

export const TITLE_LIMITS = LISTING_LIMITS.title;
export const MAX_DESCRIPTION_LENGTH = LISTING_LIMITS.descriptionLength;
/** The card shows three favourite champions. */
export const MAX_CHAMPIONS = 3;

const length = (text: string) => [...text.trim()].length;

export function validateNewListing(form: NewListingForm): NewListingErrors {
  const errors: NewListingErrors = {};

  const title = length(form.title);
  if (title === 0) errors.title = "newListing.error.titleRequired";
  else if (title < TITLE_LIMITS.min || title > TITLE_LIMITS.max) errors.title = "newListing.error.titleLength";

  const description = length(form.description);
  if (description === 0) errors.description = "newListing.error.descriptionRequired";
  else if (description > MAX_DESCRIPTION_LENGTH) errors.description = "newListing.error.descriptionLength";

  const roles = form.positions.length;
  if (roles === 0 || (roles > MAX_ROLES && roles !== 5)) errors.positions = "newListing.error.positionRequired";

  if (hasDivisions(form.rankTier) && !/^[1-4]$/.test(form.rankDivision))
    errors.rankDivision = "profile.editModal.error.divisionRequired";

  if (form.languages.length > PROFILE_LIMITS.languages) errors.languages = "profile.editModal.error.languagesTooMany";

  if (form.yearsPlaying.trim()) {
    const years = Number(form.yearsPlaying);
    const { min, max } = PROFILE_LIMITS.yearsPlaying;
    if (!Number.isInteger(years) || years < min || years > max) errors.yearsPlaying = "newListing.error.yearsPlaying";
  }

  if (form.champions.length > MAX_CHAMPIONS) errors.champions = "newListing.error.tooManyChampions";

  return errors;
}
