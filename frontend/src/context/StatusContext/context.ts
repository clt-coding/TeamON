import { createContext } from "react";
import type { UserStatus } from "../../types";

export const STATUS_STORAGE_KEY = "teamon.status";
/** Online switches to idle after this long without activity. */
export const IDLE_AFTER_MS = 5 * 60 * 1000;

export interface StatusContextValue {
  /** What others see: the picked status, or idle after inactivity. */
  status: UserStatus;
  /** The status the user picked by hand. */
  selectedStatus: UserStatus;
  setStatus: (status: UserStatus) => void;
}

export const StatusContext = createContext<StatusContextValue | undefined>(undefined);
