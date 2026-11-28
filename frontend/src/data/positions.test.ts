import { displayRoles } from "./positions";

describe("displayRoles", () => {
  it("keeps the player's roles in order", () => {
    expect(displayRoles(["Mid", "Top"])).toEqual(["Mid", "Top"]);
  });

  it("shows Fill when every role is picked", () => {
    expect(displayRoles(["Support", "Bot", "Mid", "Jungle", "Top"])).toEqual(["Fill"]);
  });
});
