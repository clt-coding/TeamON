import { NO_VOICE_CHAT } from "../../data/voiceChat";
import { toListingInput, toProfileInput, type ListingInput, type PlayerProfile } from "../../lib/api";
import {
  formatRank,
  gameModeToApi,
  mergeProfileEdits,
  positionToApi,
  VOICE_CHAT,
  type ProfileEdits,
} from "../../lib/profile";
import type { LolRank } from "../../lib/api";
import type { Player } from "../../types";
import { editsFromForm, formFromPlayer } from "../ProfilePage/components/EditProfileModal/form";
import { hasDivisions } from "../ProfilePage/components/EditProfileModal/validation";
import { MAX_CHAMPIONS, type NewListingForm } from "./validation";

/** An empty listing with the player's profile filled in. */
export function newListingFormFromPlayer(player: Player): NewListingForm {
  const profile = formFromPlayer(player);
  return {
    title: "",
    description: "",
    positions: profile.positions,
    rankTier: profile.rankTier,
    rankDivision: profile.rankDivision,
    languages: profile.languages,
    voiceChat: profile.voiceChat,
    yearsPlaying: player.yearsPlaying > 0 ? String(player.yearsPlaying) : "",
    champions: player.favouriteChampions.slice(0, MAX_CHAMPIONS),
    gameModes: [],
  };
}

/** The profile fields of a valid form; age, country and bio stay as they are. */
export function profileEditsFromForm(player: Player, form: NewListingForm): ProfileEdits {
  return {
    ...editsFromForm({
      ...formFromPlayer(player),
      positions: form.positions,
      rankTier: form.rankTier,
      rankDivision: form.rankDivision,
      languages: form.languages,
      voiceChat: form.voiceChat,
    }),
    yearsPlaying: form.yearsPlaying.trim() ? Number(form.yearsPlaying) : null,
    favoriteChampions: form.champions,
  };
}

/** Whether saving `edits` would change the saved profile (always true without one). */
export function profileChanged(profile: PlayerProfile | null, edits: ProfileEdits): boolean {
  if (!profile) return true;
  const saved = toProfileInput(profile);
  return JSON.stringify(mergeProfileEdits(saved, edits)) !== JSON.stringify(saved);
}

/** The listing to post for a valid form. */
export function listingInputFromForm(form: NewListingForm): ListingInput {
  return {
    ...toListingInput(null),
    type: "DUO",
    title: form.title.trim(),
    description: form.description.trim(),
    roles: form.positions.map(positionToApi),
    languages: form.languages,
    voiceRequired: form.voiceChat,
    gameModes: form.gameModes.map(gameModeToApi),
    commitment: "ONE_DAY",
  };
}

/** The player's card as it will look with this listing. */
export function previewPlayer(player: Player, form: NewListingForm, fallbackTitle: string): Player {
  const rank = form.rankTier ? (form.rankTier.toUpperCase() as LolRank) : null;
  const division = hasDivisions(form.rankTier) && form.rankDivision ? Number(form.rankDivision) : null;
  return {
    ...player,
    title: form.title.trim() || fallbackTitle,
    description: form.description.trim(),
    positions: form.positions,
    rank: formatRank(rank, division),
    languages: form.languages,
    voiceChat: form.voiceChat ? VOICE_CHAT : NO_VOICE_CHAT,
    yearsPlaying: Number(form.yearsPlaying) || 0,
    favouriteChampions: form.champions,
    gameModes: form.gameModes,
  };
}
