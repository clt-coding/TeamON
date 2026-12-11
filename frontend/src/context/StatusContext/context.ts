import { createContext } from "react";
import { PRESENCE_TIMING } from "../../lib/api";
import type { UserStatus } from "../../types";

/** Online switches to idle after this long without activity. */
export const IDLE_AFTER_MS = PRESENCE_TIMING.idleAfterMs;

export interface StatusContextValue {
  /** The picked status, or idle after inactivity. Others see invisible as offline. */
  status: UserStatus;
  /** The status the user picked by hand. */
  selectedStatus: UserStatus;
  /** Picks a status and saves it. */
  setStatus: (status: UserStatus) => void;
}

export const StatusContext = createContext<StatusContextValue | undefined>(undefined);
