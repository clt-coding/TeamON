import { players } from "../../../../data/players.mock";
import type { Player } from "../../../../types";
import { editsFromForm, formFromPlayer } from "./form";

describe("formFromPlayer / editsFromForm", () => {
  it("round-trips a player's editable fields", () => {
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
      username: player.username,
      age: 22,
      flag: "PL",
      bio: player.bio,
      positions: ["Mid", "Top"],
      languages: player.languages,
      voiceChat: "Discord",
      rank: "Diamond IV",
      image: player.image,
    });
  });

  it("leaves an unknown age empty and treats an unknown rank as unranked", () => {
    expect(formFromPlayer({ ...players[0], age: 0, rank: "Unranked" })).toMatchObject({
      age: "",
      rankTier: "",
      rankDivision: "",
    });
  });
});
