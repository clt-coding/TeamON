import { describe, expect, it } from "vitest";
import { validateRegistration } from "./registerValidation";

const validForm = {
  email: "player@example.com",
  password: "password123",
  repeatPassword: "password123",
  username: "Player123",
  discordTag: "player123",
  age: "21",
  country: "Poland",
  languages: "Polish, English",
  position: "Mid",
  rank: "",
};

describe("validateRegistration", () => {
  it("rejects an empty form", () => {
    const errors = validateRegistration({
      email: "",
      password: "",
      repeatPassword: "",
      username: "",
      discordTag: "",
      age: "",
      country: "",
      languages: "",
      position: "",
      rank: "",
    });

    expect(errors.email).toBeDefined();
    expect(errors.password).toBeDefined();
    expect(errors.username).toBeDefined();
    expect(errors.discordTag).toBeDefined();
    expect(errors.age).toBeDefined();
    expect(errors.country).toBeDefined();
    expect(errors.languages).toBeDefined();
    expect(errors.position).toBeDefined();
  });

  it("accepts valid registration data", () => {
    expect(validateRegistration(validForm)).toEqual({});
  });

  it("rejects an invalid email", () => {
    const errors = validateRegistration({
      ...validForm,
      email: "invalid-email",
    });

    expect(errors.email).toBeDefined();
  });

  it("rejects passwords shorter than 8 characters", () => {
    const errors = validateRegistration({
      ...validForm,
      password: "123",
      repeatPassword: "123",
    });

    expect(errors.password).toBeDefined();
  });

  it("rejects passwords that do not match", () => {
    const errors = validateRegistration({
      ...validForm,
      repeatPassword: "different123",
    });

    expect(errors.repeatPassword).toBeDefined();
  });

  it("rejects usernames that are too short", () => {
    const errors = validateRegistration({
      ...validForm,
      username: "ab",
    });

    expect(errors.username).toBeDefined();
  });

  it("allows rank to be empty", () => {
    const errors = validateRegistration({
      ...validForm,
      rank: "",
    });

    expect(errors.rank).toBeUndefined();
  });
});