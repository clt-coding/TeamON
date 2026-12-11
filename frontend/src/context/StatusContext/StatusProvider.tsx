import { useEffect, useRef, useState } from "react";
import type { ReactNode } from "react";
import { ApiError, PRESENCE_TIMING, sendHeartbeat, setPresenceStatus } from "../../lib/api";
import { statusFromApi, statusToApi } from "../../lib/status";
import type { UserStatus } from "../../types";
import { useAuth } from "../AuthContext";
import { IDLE_AFTER_MS, StatusContext } from "./context";

const ACTIVITY_EVENTS = ["mousemove", "mousedown", "keydown", "wheel", "scroll", "touchstart"];

/**
 * The signed-in user's own status: keeps them online for others with a
 * heartbeat every minute, and loads and saves the status they pick.
 */
export function StatusProvider({ children }: { children: ReactNode }) {
  const { user } = useAuth();
  // Kept with the user's id, so the next account to sign in starts afresh.
  const [picked, setPicked] = useState<{ userId: string; status: UserStatus } | null>(null);
  const [inactive, setInactive] = useState(false);
  const picks = useRef({ made: 0, saving: 0 });

  const userId = user?.id ?? null;
  const selectedStatus: UserStatus = picked && picked.userId === userId ? picked.status : "online";
  const watchActivity = Boolean(user) && selectedStatus === "online";
  const idle = watchActivity && inactive;
  // The API wants a finished sign-up.
  const onlineId = user?.registrationComplete ? user.id : null;

  // Online turns into idle after 5 min without activity (a hidden tab gets
  // none), and back on the next activity. Statuses picked by hand stay.
  useEffect(() => {
    if (!watchActivity) return;
    let timer = window.setTimeout(() => setInactive(true), IDLE_AFTER_MS);
    const onActivity = () => {
      setInactive(false);
      window.clearTimeout(timer);
      timer = window.setTimeout(() => setInactive(true), IDLE_AFTER_MS);
    };
    const onVisibility = () => {
      if (document.visibilityState === "visible") onActivity();
    };
    for (const name of ACTIVITY_EVENTS) {
      document.addEventListener(name, onActivity, { capture: true, passive: true });
    }
    document.addEventListener("visibilitychange", onVisibility);
    return () => {
      window.clearTimeout(timer);
      for (const name of ACTIVITY_EVENTS) {
        document.removeEventListener(name, onActivity, { capture: true });
      }
      document.removeEventListener("visibilitychange", onVisibility);
    };
  }, [watchActivity]);

  // A heartbeat at once, then every minute, and whenever idle changes.
  useEffect(() => {
    if (!onlineId) return;
    const controller = new AbortController();
    async function beat() {
      const { made, saving } = picks.current;
      try {
        const { presenceStatus } = await sendHeartbeat(idle, controller.signal);
        // The answer can be older than a pick made or saved meanwhile.
        if (controller.signal.aborted || saving > 0 || made !== picks.current.made) return;
        setPicked({ userId: onlineId!, status: statusFromApi(presenceStatus) });
      } catch (err) {
        // The session is over, e.g. signed out elsewhere. After any other
        // error (like no internet) the next heartbeat tries again.
        if (err instanceof ApiError && err.status === 401) window.clearInterval(timer);
      }
    }
    const timer = window.setInterval(beat, PRESENCE_TIMING.heartbeatMs);
    void beat();
    return () => {
      window.clearInterval(timer);
      controller.abort();
    };
  }, [onlineId, idle]);

  /** Shows the picked status at once; goes back to the previous one if it can't be saved. */
  async function setStatus(status: UserStatus) {
    if (!userId) return;
    setInactive(false);
    setPicked({ userId, status });
    const pick = ++picks.current.made;
    picks.current.saving++;
    try {
      await setPresenceStatus(statusToApi(status));
    } catch {
      if (pick === picks.current.made) setPicked({ userId, status: selectedStatus });
    } finally {
      picks.current.saving--;
    }
  }

  const status: UserStatus = idle ? "idle" : selectedStatus;

  return (
    <StatusContext.Provider value={{ status, selectedStatus, setStatus }}>
      {children}
    </StatusContext.Provider>
  );
}
