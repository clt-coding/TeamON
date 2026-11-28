import type { Player } from "../types";

/** Voice chat filter: "any" shows everyone, "yes"/"no" keep players with/without voice chat. */
export type VoiceChatFilter = "any" | "yes" | "no";

/** Value of Player.voiceChat for players who don't use voice chat. */
export const NO_VOICE_CHAT = "Brak";

export const hasVoiceChat = (player: Player) =>
  Boolean(player.voiceChat) && player.voiceChat !== NO_VOICE_CHAT;

export function matchesVoiceChat(player: Player, filter: VoiceChatFilter) {
  return filter === "any" || (filter === "yes") === hasVoiceChat(player);
}
