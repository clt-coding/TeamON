export const ROUTES = {
  home: "/",
  getStarted: "/get-started",
  auth: "/auth",
  /** Old dashboard path, redirects to home. */
  legacyDashboard: "/dashboard",
  profile: "/profile/:username",
  myProfile: "/profile/me",
  newListing: "/listings/new",
  settings: "/settings",
} as const;

export const profilePath = (username: string) =>
  `/profile/${encodeURIComponent(username)}`;
