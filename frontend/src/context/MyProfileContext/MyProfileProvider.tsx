import { useEffect, useMemo, useState } from "react";
import type { ReactNode } from "react";
import { useAuth } from "../AuthContext";
import { getMyProfile, type PlayerProfile } from "../../lib/api";
import { toPlayer } from "../../lib/profile";
import { MyProfileContext, type MyProfileStatus } from "./context";

type Loaded = { userId: string; profile: PlayerProfile | null; failed: boolean };

/** Loads the signed-in player's profile. */
export function MyProfileProvider({ children }: { children: ReactNode }) {
  const { status: authStatus, user, profile: registration } = useAuth();
  const [loaded, setLoaded] = useState<Loaded | null>(null);

  const userId = authStatus === "signedIn" && user?.registrationComplete ? user.id : null;

  useEffect(() => {
    if (!userId) return;
    const controller = new AbortController();
    getMyProfile(controller.signal)
      .then((profile) => setLoaded({ userId, profile, failed: false }))
      .catch(() => {
        // Show what we know from the account and the sign-up form instead.
        if (!controller.signal.aborted) setLoaded({ userId, profile: null, failed: true });
      });
    return () => controller.abort();
  }, [userId]);

  const current = userId && loaded?.userId === userId ? loaded : null;

  const player = useMemo(() => {
    if (!userId || !user || !current) return null;
    return toPlayer(current.profile, user, registration);
  }, [userId, user, current, registration]);

  const status: MyProfileStatus = !userId ? "signedOut" : !current ? "loading" : current.failed ? "error" : "ready";

  return (
    <MyProfileContext.Provider value={{ status, player }}>
      {children}
    </MyProfileContext.Provider>
  );
}
