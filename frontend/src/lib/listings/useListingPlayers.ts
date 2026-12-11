import { useEffect, useMemo, useState } from "react";
import { useAuth } from "../../context/AuthContext";
import { useMyStatus } from "../../context/StatusContext";
import type { ListingPage } from "../api";
import { listingToPlayer } from "../profile";
import type { Player } from "../../types";

/**
 * Loads a page of API listings as UI Players while `enabled` (the API needs a
 * finished sign-up). A failed load shows no listings instead of an error.
 *
 * The signed-in player's own listings follow their current status: the loaded
 * one is from before the app's first heartbeat, so it would say offline.
 */
export function useListingPlayers(
  load: (signal: AbortSignal) => Promise<ListingPage>,
  enabled: boolean,
): Player[] {
  const [players, setPlayers] = useState<Player[]>([]);
  const myUsername = useAuth().user?.username;
  const online = useMyStatus().status !== "invisible";

  useEffect(() => {
    if (!enabled) return;
    const controller = new AbortController();
    load(controller.signal)
      .then((page) => setPlayers(page.listings.map((listing, index) => listingToPlayer(listing, -(index + 1)))))
      .catch(() => {
        if (!controller.signal.aborted) setPlayers([]);
      });
    return () => controller.abort();
    // `load` is a new function each render; reload only when `enabled` changes.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [enabled]);

  return useMemo(() => {
    if (!enabled) return [];
    return players.map((player) => (player.username === myUsername ? { ...player, online } : player));
  }, [enabled, players, myUsername, online]);
}
