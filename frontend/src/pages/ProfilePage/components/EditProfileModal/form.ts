import { NO_VOICE_CHAT } from "../../../../data/voiceChat";
import { RANK_TIERS, type RankTier } from "../../../../data/ranks";
import type { LolRank } from "../../../../lib/api";
import { formatRank, parseRank, VOICE_CHAT, type PlayerEdits } from "../../../../lib/profile";
import type { Player } from "../../../../types";
import { hasDivisions, type EditProfileForm } from "./validation";

/** The form filled in with the player's current profile. */
export function formFromPlayer(player: Player): EditProfileForm {
  const { rank, division } = parseRank(player.rank);
  const tier = rank ? (rank.toLowerCase() as RankTier) : "";
  return {
    username: player.username,
    age: player.age > 0 ? String(player.age) : "",
    country: player.flag,
    bio: player.bio,
    languages: player.languages,
    positions: player.positions,
    rankTier: RANK_TIERS.includes(tier as RankTier) ? tier : "",
    rankDivision: division ? String(division) : "",
    voiceChat: player.voiceChat !== NO_VOICE_CHAT && player.voiceChat !== "",
    image: player.image,
  };
}

/** A valid form as profile edits. */
export function editsFromForm(form: EditProfileForm): PlayerEdits {
  const rank = form.rankTier ? (form.rankTier.toUpperCase() as LolRank) : null;
  const division = hasDivisions(form.rankTier) ? Number(form.rankDivision) : null;
  return {
    username: form.username.trim(),
    age: Number(form.age),
    flag: form.country,
    bio: form.bio.trim(),
    positions: form.positions,
    languages: form.languages,
    voiceChat: form.voiceChat ? VOICE_CHAT : NO_VOICE_CHAT,
    rank: formatRank(rank, division),
    image: form.image,
  };
}
