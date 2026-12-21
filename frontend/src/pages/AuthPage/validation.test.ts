import { describe, expect, it } from "vitest";
import { validateCode, validateEmail, validateProfile, type ProfileFormData } from "./validation";

const valid: ProfileFormData = {
  username: "Nyxie_01",
  password: "password123",
  repeatPassword: "password123",
  discordTag: "nyxie",
  age: "20",
  country: "PL",
  languages: ["PL", "EN"],
};

describe("validateEmail", () => {
  it("requires an email", () => {
    expect(validateEmail("  ")).toBe("auth.error.emailRequired");
  });

  it("rejects a malformed email", () => {
    expect(validateEmail("nyxie@")).toBe("auth.error.emailInvalid");
    expect(validateEmail("nyxie.example.com")).toBe("auth.error.emailInvalid");
  });

  it("accepts a valid email", () => {
    expect(validateEmail(" nyxie@example.com ")).toBeUndefined();
  });
});

describe("validateCode", () => {
  it("needs exactly 6 digits", () => {
    expect(validateCode("12345")).toBe("auth.error.codeFormat");
    expect(validateCode("12345a")).toBe("auth.error.codeFormat");
    expect(validateCode("123456")).toBeUndefined();
  });
});

describe("validateProfile", () => {
  it("accepts valid data", () => {
    expect(validateProfile(valid)).toEqual({});
  });

  it("reports every required field when empty", () => {
    const errors = validateProfile({
      username: "",
      password: "",
      repeatPassword: "",
      discordTag: "",
      age: "",
      country: "",
      languages: [],
    });
    expect(errors).toEqual({
      username: "auth.error.usernameRequired",
      password: "auth.error.passwordRequired",
      repeatPassword: "auth.error.repeatRequired",
      discordTag: "auth.error.discordRequired",
      age: "auth.error.age",
      country: "auth.error.countryRequired",
      languages: "auth.error.languagesRequired",
    });
  });

  it("allows at most 10 spoken languages", () => {
    const eleven = ["PL", "EN", "DE", "FR", "ES", "IT", "PT", "NL", "CS", "SK", "UK"];
    expect(validateProfile({ ...valid, languages: eleven.slice(0, 10) }).languages).toBeUndefined();
    expect(validateProfile({ ...valid, languages: eleven }).languages).toBe("profile.editModal.error.languagesTooMany");
  });

  it("checks the username like the backend: 3-32 of letters, digits, _ . -", () => {
    expect(validateProfile({ ...valid, username: "ab" }).username).toBe("auth.error.usernameFormat");
    expect(validateProfile({ ...valid, username: "a".repeat(33) }).username).toBe("auth.error.usernameFormat");
    expect(validateProfile({ ...valid, username: "has space" }).username).toBe("auth.error.usernameFormat");
    expect(validateProfile({ ...valid, username: "a".repeat(32) }).username).toBeUndefined();
  });

  it("checks password length and that both passwords match", () => {
    expect(validateProfile({ ...valid, password: "short", repeatPassword: "short" }).password).toBe(
      "auth.error.passwordLength",
    );
    const long = "a".repeat(129);
    expect(validateProfile({ ...valid, password: long, repeatPassword: long }).password).toBe(
      "auth.error.passwordLength",
    );
    expect(validateProfile({ ...valid, repeatPassword: "different1" }).repeatPassword).toBe(
      "auth.error.passwordMismatch",
    );
  });

  it("checks age range and Discord tag length", () => {
    expect(validateProfile({ ...valid, age: "12" }).age).toBe("auth.error.age");
    expect(validateProfile({ ...valid, age: "101" }).age).toBe("auth.error.age");
    expect(validateProfile({ ...valid, age: "20.5" }).age).toBe("auth.error.age");
    expect(validateProfile({ ...valid, discordTag: "a" }).discordTag).toBe("auth.error.discordLength");
  });

});
