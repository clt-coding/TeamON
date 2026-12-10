import type { PlayerEdits } from "../../lib/profile";

// TEMPORARY: the backend has no edit-profile endpoint yet, so edits are kept
// in localStorage per user. Replace with updateMyProfile() (PUT
// /api/v1/me/profile, body from toProfileUpdate(), avatarUrl included) once
// the endpoint exists.
const key = (userId: string) => `teamon.profileEdits.${userId}`;

export function saveEdits(userId: string, edits: PlayerEdits): void {
  try {
    localStorage.setItem(key(userId), JSON.stringify(edits));
  } catch {
    // Storage can be full or blocked; the edits then last until a reload.
  }
}

export function loadEdits(userId: string): PlayerEdits | null {
  try {
    const raw = localStorage.getItem(key(userId));
    return raw ? (JSON.parse(raw) as PlayerEdits) : null;
  } catch {
    return null;
  }
}
