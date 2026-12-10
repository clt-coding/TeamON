import { createContext } from "react";
import type { AuthResponse, RegisterInput, User } from "../../lib/api";
import type { RegistrationProfile } from "./profileStore";

export type AuthStatus = "loading" | "signedOut" | "signedIn";

export interface AuthContextValue {
  status: AuthStatus;
  /** The signed-in user; null while loading or signed out. */
  user: User | null;
  /** Player profile from the registration form (stored locally for now). */
  profile: RegistrationProfile | null;
  /** Keeps the user from a verify / login answer. */
  signIn: (res: AuthResponse) => void;
  /** Sends the register form, then saves the player profile. */
  completeRegistration: (input: RegisterInput, profile: RegistrationProfile) => Promise<void>;
  signOut: () => Promise<void>;
}

export const AuthContext = createContext<AuthContextValue | undefined>(undefined);
