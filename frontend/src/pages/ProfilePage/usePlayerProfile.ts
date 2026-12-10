import { useEffect, useState } from "react";
import { getPlayerProfile } from "../../lib/api";
import { toPlayer } from "../../lib/profile";
import type { Player } from "../../types";

type Result = { username: string; player: Player | null };

/**
 * Another player's public profile from the API. `player` is null when they
 * have none (or it can't be loaded); `loading` until the answer comes.
 * Pass enabled=false when the API can't be asked (signed out).
 */
export function usePlayerProfile(username: string, enabled: boolean) {
  const [result, setResult] = useState<Result | null>(null);

  useEffect(() => {
    if (!enabled || !username) return;
    const controller = new AbortController();
    getPlayerProfile(username, controller.signal)
      .then((profile) => setResult({ username, player: toPlayer(profile) }))
      .catch(() => {
        if (!controller.signal.aborted) setResult({ username, player: null });
      });
    return () => controller.abort();
  }, [username, enabled]);

  const current = enabled && result?.username === username ? result : null;
  return { loading: enabled && !current, player: current?.player ?? null };
}
