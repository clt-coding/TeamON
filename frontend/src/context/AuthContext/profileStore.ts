/** Player fields of the registration form. */
export interface RegistrationProfile {
  discordTag: string;
  age: number;
  /** ISO country code, e.g. "PL". */
  country: string;
  /** Language codes, e.g. ["PL", "EN"]. */
  languages: string[];
}

// TEMPORARY: the backend has no player profile endpoint yet, so the profile
// is kept in localStorage per user. Replace these two functions with API
// calls once it exists; nothing else needs to change.
const key = (userId: string) => `teamon.profile.${userId}`;

export async function saveProfile(userId: string, profile: RegistrationProfile): Promise<void> {
  try {
    localStorage.setItem(key(userId), JSON.stringify(profile));
  } catch {
    // Storage can be blocked (private mode); the profile just won't persist.
  }
}

export function loadProfile(userId: string): RegistrationProfile | null {
  try {
    const raw = localStorage.getItem(key(userId));
    return raw ? (JSON.parse(raw) as RegistrationProfile) : null;
  } catch {
    return null;
  }
}
