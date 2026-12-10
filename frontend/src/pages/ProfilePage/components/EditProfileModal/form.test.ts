import { players } from "../../../../data/players.mock";
import type { Player } from "../../../../types";
import { editsFromForm, formFromPlayer } from "./form";

describe("formFromPlayer / editsFromForm", () => {
  it("turns a player into the form and the form into API fields", () => {
    const player: Player = { ...players[0], positions: ["Mid", "Top"] };
    const form = formFromPlayer(player);
    expect(form).toMatchObject({
      age: "22",
      country: "PL",
      positions: ["Mid", "Top"],
      rankTier: "diamond",
      rankDivision: "4",
      voiceChat: true,
    });
    expect(editsFromForm(form)).toEqual({
      age: 22,
      countryCode: "PL",
      bio: player.bio,
      languages: player.languages,
      positions: ["MID", "TOP"],
      rank: "DIAMOND",
      rankDivision: 4,
      voiceChat: true,
    });
  });

  it("sends empty fields as null and Master without a division", () => {
    const form = { ...formFromPlayer(players[0]), age: "", country: "", bio: "  ", rankTier: "master" as const };
    expect(editsFromForm(form)).toMatchObject({ age: null, countryCode: null, bio: null, rank: "MASTER", rankDivision: null });
  });

  it("leaves an unknown age empty and treats an unknown rank as unranked", () => {
    expect(formFromPlayer({ ...players[0], age: 0, rank: "Unranked" })).toMatchObject({
      age: "",
      rankTier: "",
      rankDivision: "",
    });
  });
});
