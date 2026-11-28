import type { Position } from "../types";

export const POSITIONS: Position[] = ["Top", "Jungle", "Mid", "Bot", "Support"];

/** A role as shown in the UI: a position, or "Fill" for someone who plays every one. */
export type RoleName = Position | "Fill";

export const roleIcons: Record<RoleName, string> = {
  Top: "/roles/top.png",
  Jungle: "/roles/jungle.png",
  Mid: "/roles/mid.png",
  Bot: "/roles/bot.png",
  Support: "/roles/support.png",
  Fill: "/roles/fill.png",
};

/** Roles to display: ["Fill"] when the player picked every position. */
export function displayRoles(positions: Position[]): RoleName[] {
  return POSITIONS.every((position) => positions.includes(position))
    ? ["Fill"]
    : positions;
}
