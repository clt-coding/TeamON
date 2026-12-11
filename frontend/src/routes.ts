export const ROUTES = {
  home: "/",
  auth: "/auth",
  dashboard: "/dashboard",
  profile: "/profile/:username",
  myProfile: "/profile/me",
  newListing: "/listings/new",
  settings: "/settings",
} as const;

export const profilePath = (username: string) =>
  `/profile/${encodeURIComponent(username)}`;
