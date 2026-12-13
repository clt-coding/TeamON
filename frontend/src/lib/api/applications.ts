/**
 * Applications: a player applying to someone else's listing. Needs a
 * finished registration (otherwise ApiError "registration_incomplete", 403).
 */
import { apiCall } from "./client";
import { withFullAvatarUrl } from "./profile";
import type {
  Application,
  ApplicationContact,
  ApplicationDecision,
  ApplicationFilters,
  MyApplication,
  ReceivedApplication,
} from "./types";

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

/**
 * The signed-in player's own applications, newest first, each with its
 * listing. Without `status` every status is listed (pending, accepted,
 * rejected, withdrawn). An unknown status throws ApiError "invalid_field" (400).
 */
export async function listMyApplications(filters: ApplicationFilters = {}, signal?: AbortSignal): Promise<MyApplication[]> {
  const res = await apiCall<{ applications: MyApplication[] }>(`/api/v1/me/applications${statusQuery(filters)}`, {
    signal,
  });
  return res.applications.map((a) => ({ ...a, listing: { ...a.listing, author: withFullAvatarUrl(a.listing.author) } }));
}

/**
 * The applications to the player's own listing, newest first, each with the
 * applicant's public profile (never their Discord). Without `status` withdrawn
 * ones are left out; `{ status: ["PENDING"] }` gives the incoming requests.
 * Throws ApiError "not_owner" (403) for someone else's listing and
 * "not_found" (404) for an unknown one.
 */
export async function listListingApplications(
  listingId: string,
  filters: ApplicationFilters = {},
  signal?: AbortSignal,
): Promise<ReceivedApplication[]> {
  const res = await apiCall<{ applications: ReceivedApplication[] }>(
    `/api/v1/listings/${encodeURIComponent(listingId)}/applications${statusQuery(filters)}`,
    { signal },
  );
  return res.applications.map((a) => ({ ...a, applicant: withFullAvatarUrl(a.applicant) }));
}

/**
 * The captain accepts or rejects a pending application to their listing and
 * gets it back with the decision time in respondedAt. Throws ApiError:
 * - "not_owner" (403): not the listing's author;
 * - "not_found" (404): unknown application;
 * - "application_withdrawn" (409): the player withdrew it;
 * - "already_answered" (409): it was already accepted or rejected (that answer stays).
 */
export async function decideApplication(
  id: string,
  status: ApplicationDecision,
  signal?: AbortSignal,
): Promise<Application> {
  const res = await apiCall<{ application: Application }>(`/api/v1/applications/${encodeURIComponent(id)}/decision`, {
    method: "PATCH",
    body: { status },
    signal,
  });
  return res.application;
}

/**
 * The other side's Discord username once an application is ACCEPTED: the
 * applicant's for the captain, the captain's for the applicant. `discord` is
 * null if they haven't saved one. Throws ApiError "not_participant" (403) for
 * anyone else, "not_accepted" (403) for any other status and "not_found" (404).
 */
export async function getApplicationContact(id: string, signal?: AbortSignal): Promise<ApplicationContact> {
  const res = await apiCall<{ contact: ApplicationContact }>(`/api/v1/applications/${encodeURIComponent(id)}/contact`, {
    signal,
  });
  return res.contact;
}

/** "?status=PENDING,ACCEPTED", or "" without a filter. */
function statusQuery({ status }: ApplicationFilters): string {
  return status && status.length > 0 ? `?status=${status.join(",")}` : "";
}
