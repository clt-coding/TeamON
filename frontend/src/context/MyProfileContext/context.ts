import { createContext } from "react";
import type { PlayerProfile } from "../../lib/api";
import type { AvatarChange, ProfileEdits } from "../../lib/profile";
import type { Player } from "../../types";

export type MyProfileStatus = "signedOut" | "loading" | "ready" | "error";

export interface MyProfileContextValue {
  status: MyProfileStatus;
  /** The signed-in player for the UI; null while loading or signed out. */
  player: Player | null;
  /** The saved profile as the API returned it; null when never saved. */
  profile: PlayerProfile | null;
  /**
   * Saves the edit form to the API (profile, then photo). Throws the
   * ApiError when a save fails; what did save is kept.
   */
  saveProfile: (edits: ProfileEdits, avatar: AvatarChange) => Promise<void>;
}

export const MyProfileContext = createContext<MyProfileContextValue | undefined>(undefined);
