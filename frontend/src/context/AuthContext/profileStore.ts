/** Player fields of the registration form. */
export interface RegistrationProfile {
  discordTag: string;
  age: number;
  /** ISO country code, e.g. "PL". */
  country: string;
  /** Language codes, e.g. ["PL", "EN"]. */
  languages: string[];
}

// A copy of the sign-up form on this device. completeRegistration also saves
// it to the API; this copy fills the profile when that save failed.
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
