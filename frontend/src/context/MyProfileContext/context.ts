import { createContext } from "react";
import type { PlayerEdits } from "../../lib/profile";
import type { Player } from "../../types";

export type MyProfileStatus = "signedOut" | "loading" | "ready" | "error";

export interface MyProfileContextValue {
  status: MyProfileStatus;
  /** The signed-in player with their saved edits; null while loading or signed out. */
  player: Player | null;
  /** Saves edits from the profile form. */
  saveEdits: (edits: PlayerEdits) => void;
}

export const MyProfileContext = createContext<MyProfileContextValue | undefined>(undefined);
