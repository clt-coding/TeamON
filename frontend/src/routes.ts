export const ROUTES = {
  home: "/",
  auth: "/auth",
  dashboard: "/dashboard",
  profile: "/profile/:username",
  myProfile: "/profile/me",
  newListing: "/listings/new",
} as const;

export const profilePath = (username: string) =>
  `/profile/${encodeURIComponent(username)}`;
