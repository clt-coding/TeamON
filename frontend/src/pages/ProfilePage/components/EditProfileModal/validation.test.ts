import { validateEditProfile, type EditProfileForm } from "./validation";

const valid: EditProfileForm = {
  age: "21",
  country: "PL",
  bio: "Hej",
  languages: ["PL"],
  positions: ["Top", "Mid"],
  rankTier: "gold",
  rankDivision: "2",
  voiceChat: true,
};

describe("validateEditProfile", () => {
  it("accepts a valid form", () => {
    expect(validateEditProfile(valid)).toEqual({});
  });

  it("takes no age, or an age from 13 to 100", () => {
    expect(validateEditProfile({ ...valid, age: "" }).age).toBeUndefined();
    expect(validateEditProfile({ ...valid, age: "13" }).age).toBeUndefined();
    for (const age of ["12", "101", "20.5"]) {
      expect(validateEditProfile({ ...valid, age }).age).toBe("profile.editModal.error.age");
    }
  });

  it("limits the bio to 1000 characters", () => {
    expect(validateEditProfile({ ...valid, bio: "a".repeat(1000) }).bio).toBeUndefined();
    expect(validateEditProfile({ ...valid, bio: "a".repeat(1001) }).bio).toBe("profile.editModal.error.bioLength");
  });

  it("takes 1 to 10 languages", () => {
    expect(validateEditProfile({ ...valid, languages: [] }).languages).toBe("profile.editModal.error.languagesRequired");
    const eleven = ["PL", "EN", "DE", "FR", "ES", "IT", "PT", "NL", "CS", "SK", "UK"];
    expect(validateEditProfile({ ...valid, languages: eleven }).languages).toBe("profile.editModal.error.languagesTooMany");
  });

  it("takes 1 to 4 roles, or all five (Fill)", () => {
    expect(validateEditProfile({ ...valid, positions: [] }).positions).toBe("profile.editModal.error.rolesRequired");
    expect(validateEditProfile({ ...valid, positions: ["Top", "Mid", "Bot", "Support"] }).positions).toBeUndefined();
    expect(validateEditProfile({ ...valid, positions: ["Top", "Jungle", "Mid", "Bot", "Support"] }).positions).toBeUndefined();
  });

  it("requires a division below Master only", () => {
    expect(validateEditProfile({ ...valid, rankDivision: "" }).rankDivision).toBe("profile.editModal.error.divisionRequired");
    expect(validateEditProfile({ ...valid, rankTier: "master", rankDivision: "" })).toEqual({});
    expect(validateEditProfile({ ...valid, rankTier: "", rankDivision: "" })).toEqual({});
  });
});
