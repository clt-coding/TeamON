import { toProfileInput } from "../api";
import { NO_VOICE_CHAT } from "../../data/voiceChat";
import { testListing, testProfile, testUser } from "../../test/session";
import {
  formatRank,
  gameModeFromApi,
  gameModeToApi,
  listingToPlayer,
  mergeProfileEdits,
  parseRank,
  PLACEHOLDER_AVATAR,
  toPlayer,
  type ProfileEdits,
} from "./toPlayer";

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

  it("uses the avatar URL as the photo", () => {
    const url = "http://localhost:8080/api/v1/avatars/a1";
    expect(toPlayer({ ...testProfile, avatarUrl: url }).image).toBe(url);
  });

  it("falls back to the account and sign-up data without a profile", () => {
    const player = toPlayer(null, testUser, { discordTag: "k", age: 19, country: "DE", languages: ["DE"] });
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

  it.each([
    ["ONLINE", true],
    ["AWAY", true],
    ["DND", true],
    ["OFFLINE", false],
  ] as const)("shows a player who is %s as online: %s", (status, online) => {
    expect(toPlayer({ ...testProfile, status }).online).toBe(online);
    expect(listingToPlayer({ ...testListing, author: { ...testProfile, status } }, -1).online).toBe(online);
  });

  it("maps text-only voice chat to 'no voice chat' and ANY to voice chat", () => {
    expect(toPlayer({ ...testProfile, voiceChat: "TEXT_ONLY" }).voiceChat).toBe(NO_VOICE_CHAT);
    expect(toPlayer({ ...testProfile, voiceChat: "ANY" }).voiceChat).toBe("Discord");
  });
});

describe("mergeProfileEdits", () => {
  const edits: ProfileEdits = {
    age: 25,
    countryCode: "DE",
    bio: null,
    languages: ["EN"],
    positions: ["SUPPORT", "BOT"],
    rank: "DIAMOND",
    rankDivision: 4,
    voiceChat: false,
  };

  it("keeps the fields the form doesn't show and replaces the rest", () => {
    const merged = mergeProfileEdits(toProfileInput(testProfile), edits);
    expect(merged).toEqual({
      ...toProfileInput(testProfile),
      age: 25,
      countryCode: "DE",
      bio: null,
      languages: ["EN"],
      positions: ["SUPPORT", "BOT"],
      rank: "DIAMOND",
      rankDivision: 4,
      voiceChat: "TEXT_ONLY",
    });
    expect(merged.discord).toBe("kasia");
  });

  it("keeps the saved voice chat preference when the answer didn't change", () => {
    const base = { ...toProfileInput(testProfile), voiceChat: "ANY" as const };
    expect(mergeProfileEdits(base, { ...edits, voiceChat: true }).voiceChat).toBe("ANY");
    expect(mergeProfileEdits(base, { ...edits, voiceChat: false }).voiceChat).toBe("TEXT_ONLY");
    const textOnly = { ...base, voiceChat: "TEXT_ONLY" as const };
    expect(mergeProfileEdits(textOnly, { ...edits, voiceChat: true }).voiceChat).toBe("VOICE");
  });
});

describe("listingToPlayer", () => {
  it("shows the author's profile with the listing's headline, modes and date", () => {
    const player = listingToPlayer({ ...testListing, gameModes: ["SOLO_DUO", "RANKED_5V5"] }, -1);
    expect(player).toMatchObject({
      id: -1,
      listingId: testListing.id,
      username: "kasia_top",
      title: testListing.title,
      description: testListing.description,
      postedAt: testListing.createdAt,
      gameModes: ["Solo/Duo", "5v5 ranked"],
      rank: "Gold II",
      positions: ["Top", "Mid"],
    });
  });

  it("maps game modes both ways", () => {
    expect(gameModeFromApi("ARAM")).toBe("ARAM");
    expect(gameModeToApi("5v5 ranked")).toBe("RANKED_5V5");
    expect(gameModeToApi("Solo/Duo")).toBe("SOLO_DUO");
  });
});
