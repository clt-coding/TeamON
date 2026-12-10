import { useEffect, useState } from "react";
import type { ListingPage } from "../api";
import { listingToPlayer } from "../profile";
import type { Player } from "../../types";

/**
 * Loads a page of API listings as UI Players while `enabled` (the API needs a
 * finished sign-up). Ids are negative so they never clash with mock players.
 * A failed load shows no listings instead of an error.
 */
export function useListingPlayers(
  load: (signal: AbortSignal) => Promise<ListingPage>,
  enabled: boolean,
): Player[] {
  const [players, setPlayers] = useState<Player[]>([]);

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

  return enabled ? players : [];
}
