import { NO_VOICE_CHAT } from "../../data/voiceChat";
import { testProfile, testUser } from "../../test/session";
import { formatRank, parseRank, PLACEHOLDER_AVATAR, toPlayer } from "./toPlayer";

describe("formatRank / parseRank", () => {
  it("formats tiers with and without a division", () => {
    expect(formatRank("GOLD", 2)).toBe("Gold II");
    expect(formatRank("MASTER", null)).toBe("Master");
    expect(formatRank(null, null)).toBe("Unranked");
  });

  it("parses them back", () => {
    expect(parseRank("Gold II")).toEqual({ rank: "GOLD", division: 2 });
    expect(parseRank("Grandmaster")).toEqual({ rank: "GRANDMASTER", division: null });
    expect(parseRank("Unranked")).toEqual({ rank: null, division: null });
  });
});

describe("toPlayer", () => {
  it("maps the API profile to a UI player", () => {
    const player = toPlayer(testProfile, testUser);
    expect(player).toMatchObject({
      username: "kasia_top",
      age: 21,
      flag: "PL",
      positions: ["Top", "Mid"],
      languages: ["PL", "EN"],
      rank: "Gold II",
      voiceChat: "Discord",
      bio: "Toplanerka z Gdańska.",
      image: PLACEHOLDER_AVATAR,
    });
    expect(player.games[0].rank).toBe("Gold II");
  });

  it("falls back to the account and sign-up data without a profile", () => {
    const player = toPlayer(null, testUser, { age: 19, country: "DE", languages: ["DE"] });
    expect(player).toMatchObject({
      username: "kasia_top",
      age: 19,
      flag: "DE",
      languages: ["DE"],
      positions: [],
      rank: "Unranked",
      bio: "",
    });
  });

  it("maps text-only voice chat to 'no voice chat'", () => {
    expect(toPlayer({ ...testProfile, voiceChat: "TEXT_ONLY" }, testUser).voiceChat).toBe(NO_VOICE_CHAT);
  });
});
