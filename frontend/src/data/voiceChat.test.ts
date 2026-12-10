import { players } from "../test/players";
import { matchesVoiceChat } from "./voiceChat";

const withVoice = { ...players[0], voiceChat: "Discord" };
const withoutVoice = { ...players[0], voiceChat: "Brak" };

describe("matchesVoiceChat", () => {
  it("keeps everyone when set to any", () => {
    expect(matchesVoiceChat(withVoice, "any")).toBe(true);
    expect(matchesVoiceChat(withoutVoice, "any")).toBe(true);
  });

  it("keeps only players with voice chat for yes", () => {
    expect(matchesVoiceChat(withVoice, "yes")).toBe(true);
    expect(matchesVoiceChat(withoutVoice, "yes")).toBe(false);
  });

  it("keeps only players without voice chat for no", () => {
    expect(matchesVoiceChat(withVoice, "no")).toBe(false);
    expect(matchesVoiceChat(withoutVoice, "no")).toBe(true);
  });
});
