import { useEffect, useState } from "react";
import type { ReactNode } from "react";
import { logout, refresh, register, toProfileInput, updateMyProfile } from "../../lib/api";
import type { AuthResponse, RegisterInput, User } from "../../lib/api";
import { AuthContext, type AuthStatus } from "./context";
import { loadProfile, saveProfile, type RegistrationProfile } from "./profileStore";

// Refresh tokens are single-use, so two parallel refresh() calls (React
// StrictMode mounts effects twice) would sign the user out. Share one call.
let restoring: Promise<User | null> | null = null;

function restoreSession(): Promise<User | null> {
  restoring ??= refresh()
    .then((res) => res.user)
    .catch(() => null)
    .finally(() => {
      restoring = null;
    });
  return restoring;
}

export function AuthProvider({
  children,
  restore = true,
}: {
  children: ReactNode;
  /** Restore the session from the refresh cookie on mount (off in tests). */
  restore?: boolean;
}) {
  const [status, setStatus] = useState<AuthStatus>(restore ? "loading" : "signedOut");
  const [user, setUser] = useState<User | null>(null);
  const [profile, setProfile] = useState<RegistrationProfile | null>(null);

  function setSignedIn(next: User) {
    setUser(next);
    setProfile(loadProfile(next.id));
    setStatus("signedIn");
  }

  useEffect(() => {
    if (!restore) return;
    let active = true;
    restoreSession().then((restored) => {
      if (!active) return;
      if (restored) {
        setUser(restored);
        setProfile(loadProfile(restored.id));
        setStatus("signedIn");
      } else {
        setStatus("signedOut");
      }
    });
    return () => {
      active = false;
    };
  }, [restore]);

  const signIn = (res: AuthResponse) => setSignedIn(res.user);

  async function completeRegistration(input: RegisterInput, playerProfile: RegistrationProfile) {
    const res = await register(input);
    await saveProfile(res.user.id, playerProfile);
    try {
      await updateMyProfile({
        ...toProfileInput(null),
        discord: playerProfile.discordTag,
        age: playerProfile.age,
        countryCode: playerProfile.country,
        languages: playerProfile.languages,
      });
    } catch {
      // The account exists either way; the local copy fills the profile until
      // the player saves it from the edit form.
    }
    setSignedIn(res.user);
  }

  async function signOut() {
    try {
      await logout();
    } catch {
      // Already signed out on the server, or offline: sign out here anyway.
    }
    setUser(null);
    setProfile(null);
    setStatus("signedOut");
  }

  return (
    <AuthContext.Provider
      value={{ status, user, profile, signIn, completeRegistration, signOut }}
    >
      {children}
    </AuthContext.Provider>
  );
}
