/**
 * Applications: a player applying to someone else's listing. Needs a
 * finished registration (otherwise ApiError "registration_incomplete", 403).
 */
import { apiCall } from "./client";
import type { Application } from "./types";

/** The API's limits (backend/internal/domain/application.go), for form validation. */
export const APPLICATION_LIMITS = {
  noteLength: 500,
} as const;

/**
 * Applies the signed-in player to an active listing and returns the saved
 * application (status "PENDING"). `note` is an optional message to the
 * author; an empty one is not sent. Throws ApiError:
 * - "invalid_field" (400, field "note"): the note is too long;
 * - "own_listing" (403): it's the player's own listing;
 * - "not_found" (404): unknown listing;
 * - "listing_closed" (409): the listing is closed;
 * - "discord_required" (409): save a Discord username in the profile first (updateMyProfile);
 * - "already_applied" (409): the player already applied and it's still pending or accepted.
 */
export async function applyToListing(listingId: string, note?: string, signal?: AbortSignal): Promise<Application> {
  const res = await apiCall<{ application: Application }>(
    `/api/v1/listings/${encodeURIComponent(listingId)}/applications`,
    { method: "POST", body: note?.trim() ? { note } : {}, signal },
  );
  return res.application;
}

/**
 * Withdraws the player's own pending application and returns it (status
 * "WITHDRAWN"); an already withdrawn one comes back unchanged. Throws ApiError:
 * - "not_found" (404): unknown application;
 * - "not_applicant" (403): someone else's application;
 * - "already_answered" (409): the author has already accepted or rejected it.
 */
export async function withdrawApplication(id: string, signal?: AbortSignal): Promise<Application> {
  const res = await apiCall<{ application: Application }>(
    `/api/v1/applications/${encodeURIComponent(id)}/withdraw`,
    { method: "POST", signal },
  );
  return res.application;
}
