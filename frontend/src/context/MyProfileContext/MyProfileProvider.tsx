import { useEffect, useMemo, useState } from "react";
import type { ReactNode } from "react";
import { useAuth } from "../AuthContext";
import { getMyProfile, type PlayerProfile } from "../../lib/api";
import { applyEdits, toPlayer, type PlayerEdits } from "../../lib/profile";
import { MyProfileContext, type MyProfileStatus } from "./context";
import { loadEdits, saveEdits as storeEdits } from "./editsStore";

type Loaded = { userId: string; profile: PlayerProfile | null; failed: boolean };

/** Loads the signed-in player's profile and keeps their edits. */
export function MyProfileProvider({ children }: { children: ReactNode }) {
  const { status: authStatus, user, profile: registration } = useAuth();
  const [loaded, setLoaded] = useState<Loaded | null>(null);
  const [edits, setEdits] = useState<Record<string, PlayerEdits>>({});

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
    return applyEdits(toPlayer(current.profile, user, registration), edits[userId] ?? loadEdits(userId));
  }, [userId, user, current, registration, edits]);

  const status: MyProfileStatus = !userId ? "signedOut" : !current ? "loading" : current.failed ? "error" : "ready";

  function saveEdits(next: PlayerEdits) {
    if (!userId) return;
    // TODO: call updateMyProfile(toProfileUpdate(next)) once PUT /api/v1/me/profile exists.
    storeEdits(userId, next);
    setEdits((prev) => ({ ...prev, [userId]: next }));
  }

  return (
    <MyProfileContext.Provider value={{ status, player, saveEdits }}>
      {children}
    </MyProfileContext.Provider>
  );
}
