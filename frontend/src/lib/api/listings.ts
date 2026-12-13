/**
 * Listings: posts looking for a duo or a team. Every endpoint needs a
 * finished registration (otherwise ApiError "registration_incomplete", 403).
 */
import { apiCall } from "./client";
import { withFullAvatarUrl } from "./profile";
import type { Listing, ListingFilters, ListingInput, ListingPage, ListingPatch, MyListingFilters } from "./types";

/** The API's limits (backend/internal/domain/listing.go), for form validation. */
export const LISTING_LIMITS = {
  title: { min: 3, max: 120 },
  descriptionLength: 2000,
  /** DUO listings always look for 1 player. */
  slots: { min: 1, max: 4 },
  /** Active listings per player; closed ones don't count. */
  activeListings: 5,
  pageSize: { default: 20, max: 50 },
  searchLength: 100,
  championFilters: 10,
} as const;

/**
 * Active listings matching the filters, newest first. For the next page pass
 * the returned nextCursor as `cursor` with the same filters.
 * An invalid filter throws ApiError "invalid_field" (400) naming it.
 */
export async function listListings(filters: ListingFilters = {}, signal?: AbortSignal): Promise<ListingPage> {
  return withFullAvatarUrls(await apiCall<ListingPage>(`/api/v1/listings${listingQuery(filters)}`, { signal }));
}

/** The signed-in player's own listings: active and closed unless `status` says otherwise. */
export async function listMyListings(filters: MyListingFilters = {}, signal?: AbortSignal): Promise<ListingPage> {
  return withFullAvatarUrls(await apiCall<ListingPage>(`/api/v1/me/listings${listingQuery(filters)}`, { signal }));
}

/** A listing, active or closed. Throws ApiError "not_found" (404) for an unknown id. */
export async function getListing(id: string, signal?: AbortSignal): Promise<Listing> {
  const res = await apiCall<{ listing: Listing }>(listingPath(id), { signal });
  return withFullAuthorAvatar(res.listing);
}

/**
 * Posts a listing and returns it as saved (trimmed, uppercased, defaults
 * filled in). Throws ApiError:
 * - "invalid_field" (400) naming the invalid field;
 * - "profile_required" (409): save a profile first (updateMyProfile);
 * - "discord_required" (409): add a Discord username to the profile first;
 * - "too_many_listings" (409): already LISTING_LIMITS.activeListings active ones.
 */
export async function createListing(input: ListingInput, signal?: AbortSignal): Promise<Listing> {
  const res = await apiCall<{ listing: Listing }>("/api/v1/listings", {
    method: "POST",
    body: toListingInput(input),
    signal,
  });
  return withFullAuthorAvatar(res.listing);
}

/**
 * Replaces every field of the player's own active listing. Besides
 * "invalid_field" it throws "not_owner" (403) for someone else's listing and
 * "listing_closed" (409) for a closed one.
 */
export async function updateListing(id: string, input: ListingInput, signal?: AbortSignal): Promise<Listing> {
  const res = await apiCall<{ listing: Listing }>(listingPath(id), {
    method: "PUT",
    body: toListingInput(input),
    signal,
  });
  return withFullAuthorAvatar(res.listing);
}

/**
 * Changes only the given fields of the player's own active listing; the
 * others keep their values. `{ maxRank: null }` removes a limit; null for any
 * other field is invalid. Fields other than the editable ones (id, author,
 * status…) are left out, because the API rejects them. Throws the same errors
 * as updateListing; "invalid_field" (400) also when the change doesn't fit the
 * fields that stay, e.g. type "DUO" on a listing with 2 slots needs `slots: 1`.
 */
export async function patchListing(id: string, changes: ListingPatch, signal?: AbortSignal): Promise<Listing> {
  const res = await apiCall<{ listing: Listing }>(listingPath(id), {
    method: "PATCH",
    body: editableFields(changes),
    signal,
  });
  return withFullAuthorAvatar(res.listing);
}

/** Closes the player's own listing (it stays visible, but can't be changed). */
export async function closeListing(id: string, signal?: AbortSignal): Promise<Listing> {
  const res = await apiCall<{ listing: Listing }>(`${listingPath(id)}/close`, { method: "POST", signal });
  return withFullAuthorAvatar(res.listing);
}

/**
 * Deletes a listing for good, with its applications. Works for the author
 * and for an admin (`me.role === "ADMIN"`); anyone else gets ApiError 403
 * `not_owner`. Ask for a confirmation first: there is no way back.
 */
export async function deleteListing(id: string, signal?: AbortSignal): Promise<void> {
  await apiCall<void>(listingPath(id), { method: "DELETE", signal });
}

/**
 * The editable fields of a listing, as a new object the form may change
 * (lists are copied). null gives an empty listing with the API's defaults.
 */
export function toListingInput(listing: ListingInput | null): ListingInput {
  if (!listing) {
    return {
      type: "DUO",
      title: "",
      description: "",
      roles: [],
      slots: 1,
      gameModes: [],
      minRank: null,
      maxRank: null,
      languages: [],
      commitment: "ONE_DAY",
      voiceRequired: false,
    };
  }
  return {
    type: listing.type,
    title: listing.title,
    description: listing.description,
    roles: [...listing.roles],
    slots: listing.slots,
    gameModes: [...listing.gameModes],
    minRank: listing.minRank,
    maxRank: listing.maxRank,
    languages: [...listing.languages],
    commitment: listing.commitment,
    voiceRequired: listing.voiceRequired,
  };
}

const EDITABLE_FIELDS = [
  "type",
  "title",
  "description",
  "roles",
  "slots",
  "gameModes",
  "minRank",
  "maxRank",
  "languages",
  "commitment",
  "voiceRequired",
] as const satisfies ReadonlyArray<keyof ListingInput>;

/** Only the editable fields that are set (undefined ones are left out). */
function editableFields(changes: ListingPatch): ListingPatch {
  const out: Record<string, unknown> = {};
  for (const key of EDITABLE_FIELDS) {
    if (changes[key] !== undefined) out[key] = changes[key];
  }
  return out as ListingPatch;
}

function listingPath(id: string) {
  return `/api/v1/listings/${encodeURIComponent(id)}`;
}

/** "?type=DUO&roles=MID,TOP…"; empty filters are left out. */
function listingQuery(filters: MyListingFilters & { author?: string }): string {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(filters)) {
    if (value === undefined || value === null || value === "") continue;
    if (Array.isArray(value)) {
      if (value.length > 0) params.set(key, value.join(","));
    } else {
      params.set(key, String(value));
    }
  }
  const query = params.toString();
  return query ? `?${query}` : "";
}

function withFullAuthorAvatar(listing: Listing): Listing {
  return { ...listing, author: withFullAvatarUrl(listing.author) };
}

function withFullAvatarUrls(page: ListingPage): ListingPage {
  return { ...page, listings: page.listings.map(withFullAuthorAvatar) };
}
