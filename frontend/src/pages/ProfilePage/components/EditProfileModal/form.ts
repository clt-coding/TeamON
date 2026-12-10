import { NO_VOICE_CHAT } from "../../../../data/voiceChat";
import { RANK_TIERS, type RankTier } from "../../../../data/ranks";
import type { LolRank } from "../../../../lib/api";
import { parseRank, positionToApi, type ProfileEdits } from "../../../../lib/profile";
import type { Player } from "../../../../types";
import { hasDivisions, type EditProfileForm } from "./validation";

/** The form filled in with the player's current profile. */
export function formFromPlayer(player: Player): EditProfileForm {
  const { rank, division } = parseRank(player.rank);
  const tier = rank ? (rank.toLowerCase() as RankTier) : "";
  return {
    age: player.age > 0 ? String(player.age) : "",
    country: player.flag,
    bio: player.bio,
    languages: player.languages,
    positions: player.positions,
    rankTier: RANK_TIERS.includes(tier as RankTier) ? tier : "",
    rankDivision: division ? String(division) : "",
    voiceChat: player.voiceChat !== NO_VOICE_CHAT && player.voiceChat !== "",
  };
}

/** A valid form as the API fields it changes. */
export function editsFromForm(form: EditProfileForm): ProfileEdits {
  const bio = form.bio.trim();
  return {
    age: form.age.trim() ? Number(form.age) : null,
    countryCode: form.country || null,
    bio: bio || null,
    languages: form.languages,
    positions: form.positions.map(positionToApi),
    rank: form.rankTier ? (form.rankTier.toUpperCase() as LolRank) : null,
    rankDivision: hasDivisions(form.rankTier) ? Number(form.rankDivision) : null,
    voiceChat: form.voiceChat,
  };
}
