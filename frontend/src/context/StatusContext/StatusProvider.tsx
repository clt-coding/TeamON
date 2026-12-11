import { useEffect, useState } from "react";
import type { ReactNode } from "react";
import type { UserStatus } from "../../types";
import { useAuth } from "../AuthContext";
import { IDLE_AFTER_MS, STATUS_STORAGE_KEY, StatusContext } from "./context";

const STATUSES: UserStatus[] = ["online", "idle", "dnd", "invisible"];
const ACTIVITY_EVENTS = ["mousemove", "mousedown", "keydown", "wheel", "scroll", "touchstart"];

function readStoredStatus(): UserStatus | undefined {
  try {
    const stored = localStorage.getItem(STATUS_STORAGE_KEY);
    return STATUSES.find((status) => status === stored);
  } catch {
    return undefined;
  }
}

/**
 * The signed-in user's own status.
 *
 * Mocked until the backend status endpoints exist: the pick is kept in
 * localStorage. TODO(#67): load it from the API, save picks with
 * PUT /api/v1/me/status and send POST /api/v1/me/heartbeat every minute
 * with the idle flag.
 */
export function StatusProvider({
  children,
  initialStatus,
}: {
  children: ReactNode;
  initialStatus?: UserStatus;
}) {
  const { user } = useAuth();
  const [selectedStatus, setSelectedStatus] = useState<UserStatus>(
    () => initialStatus ?? readStoredStatus() ?? "online",
  );
  const [inactive, setInactive] = useState(false);
  const watchActivity = Boolean(user) && selectedStatus === "online";

  useEffect(() => {
    try {
      localStorage.setItem(STATUS_STORAGE_KEY, selectedStatus);
    } catch {
      // Storage can be blocked (private mode); the pick just won't persist.
    }
  }, [selectedStatus]);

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

  function setStatus(status: UserStatus) {
    setInactive(false);
    setSelectedStatus(status);
  }

  const status: UserStatus = watchActivity && inactive ? "idle" : selectedStatus;

  return (
    <StatusContext.Provider value={{ status, selectedStatus, setStatus }}>
      {children}
    </StatusContext.Provider>
  );
}
