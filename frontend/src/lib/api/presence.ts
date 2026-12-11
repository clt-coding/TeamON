/**
 * Player status (online, away, do not disturb, invisible). Needs a finished
 * registration (otherwise ApiError "registration_incomplete", 403).
 *
 * While the app is open and the player is signed in, send a heartbeat every
 * PRESENCE_TIMING.heartbeatMs and right when they become idle or active
 * again. Signing out (logout) shows them offline at once; closing the app,
 * after PRESENCE_TIMING.offlineAfterMs.
 */
import { apiCall } from "./client";
import type { Presence, PresenceStatus } from "./types";

export const PRESENCE_TIMING = {
  /** How often to send a heartbeat. */
  heartbeatMs: 60_000,
  /** Without any activity for this long, send heartbeats with idle = true. */
  idleAfterMs: 5 * 60_000,
  /** The API shows a player offline this long after their last heartbeat. */
  offlineAfterMs: 150_000,
} as const;

/**
 * Keeps the signed-in player online. idle = they haven't done anything for
 * PRESENCE_TIMING.idleAfterMs: an ONLINE player is then shown as AWAY (a
 * status picked by hand stays as it is).
 *
 * Returns the player's status, so the first heartbeat also tells which one
 * they picked last time, even without a saved profile.
 */
export async function sendHeartbeat(idle: boolean, signal?: AbortSignal): Promise<Presence> {
  return apiCall<Presence>("/api/v1/me/heartbeat", { method: "POST", body: { idle }, signal });
}

/** Saves the status the signed-in player picked; it stays until they change it. */
export async function setPresenceStatus(status: PresenceStatus, signal?: AbortSignal): Promise<Presence> {
  return apiCall<Presence>("/api/v1/me/status", { method: "PUT", body: { status }, signal });
}
