import { createContext } from "react";
import type { Player } from "../../types";

export type MyProfileStatus = "signedOut" | "loading" | "ready" | "error";

export interface MyProfileContextValue {
  status: MyProfileStatus;
  /** The signed-in player; null while loading or signed out. */
  player: Player | null;
}

export const MyProfileContext = createContext<MyProfileContextValue | undefined>(undefined);
