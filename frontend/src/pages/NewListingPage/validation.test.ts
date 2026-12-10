import { describe, expect, it } from "vitest";
import { validateNewListing, type NewListingForm } from "./validation";

const valid: NewListingForm = {
  title: "Szukam duo",
  description: "Gram wieczorami.",
  positions: ["Mid"],
  rankTier: "gold",
  rankDivision: "2",
  languages: ["PL"],
  voiceChat: true,
  yearsPlaying: "4",
  champions: ["Ahri"],
  gameModes: [],
};

describe("validateNewListing", () => {
  it("accepts a valid form", () => {
    expect(validateNewListing(valid)).toEqual({});
  });

  it("requires a title, a description and a position", () => {
    expect(validateNewListing({ ...valid, title: "  ", description: "", positions: [] })).toEqual({
      title: "newListing.error.titleRequired",
      description: "newListing.error.descriptionRequired",
      positions: "newListing.error.positionRequired",
    });
  });

  it("checks the title and description length", () => {
    expect(validateNewListing({ ...valid, title: "ab" }).title).toBe("newListing.error.titleLength");
    expect(validateNewListing({ ...valid, title: "a".repeat(121) }).title).toBe("newListing.error.titleLength");
    expect(validateNewListing({ ...valid, title: "a".repeat(120) }).title).toBeUndefined();
    expect(validateNewListing({ ...valid, description: "a".repeat(2001) }).description).toBe(
      "newListing.error.descriptionLength",
    );
  });

  it("allows at most 3 champions", () => {
    expect(validateNewListing({ ...valid, champions: ["Ahri", "Lux", "Jinx", "Yasuo"] }).champions).toBe(
      "newListing.error.tooManyChampions",
    );
  });

  it("checks years playing and the division", () => {
    expect(validateNewListing({ ...valid, yearsPlaying: "31" }).yearsPlaying).toBe("newListing.error.yearsPlaying");
    expect(validateNewListing({ ...valid, yearsPlaying: "" }).yearsPlaying).toBeUndefined();
    expect(validateNewListing({ ...valid, rankDivision: "" }).rankDivision).toBe(
      "profile.editModal.error.divisionRequired",
    );
    expect(validateNewListing({ ...valid, rankTier: "master", rankDivision: "" }).rankDivision).toBeUndefined();
  });
});
