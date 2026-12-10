import { useEffect, useMemo, useState } from "react";
import type { ReactNode } from "react";
import { useAuth } from "../AuthContext";
import {
  deleteAvatar,
  getMyProfile,
  toProfileInput,
  updateMyProfile,
  uploadAvatar,
  type PlayerProfile,
  type ProfileInput,
} from "../../lib/api";
import { mergeProfileEdits, toPlayer, type AvatarChange, type ProfileEdits } from "../../lib/profile";
import { MyProfileContext, type MyProfileStatus } from "./context";

type Loaded = { userId: string; profile: PlayerProfile | null; failed: boolean };

/** Loads the signed-in player's profile and saves their edits. */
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
    if (!user || !current) return null;
    return toPlayer(current.profile, user, registration);
  }, [user, current, registration]);

  const status: MyProfileStatus = !userId ? "signedOut" : !current ? "loading" : current.failed ? "error" : "ready";

  async function saveProfile(edits: ProfileEdits, avatar: AvatarChange) {
    if (!userId) return;
    const base: ProfileInput = current?.profile
      ? toProfileInput(current.profile)
      : { ...toProfileInput(null), discord: registration?.discordTag || null };

    const keep = (profile: PlayerProfile) => setLoaded({ userId, profile, failed: false });
    const saved = await updateMyProfile(mergeProfileEdits(base, edits));
    keep(saved);

    if (avatar.type === "upload") keep({ ...saved, avatarUrl: await uploadAvatar(avatar.file) });
    else if (avatar.type === "remove") {
      await deleteAvatar();
      keep({ ...saved, avatarUrl: null });
    }
  }

  return (
    <MyProfileContext.Provider value={{ status, player, profile: current?.profile ?? null, saveProfile }}>
      {children}
    </MyProfileContext.Provider>
  );
}
