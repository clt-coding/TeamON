export const ROUTES = {
  home: "/",
  register: "/register",
  login: "/login",
  dashboard: "/dashboard",
  profile: "/profile/:username",
  myProfile: "/profile/me",
} as const;

export const profilePath = (username: string) =>
  `/profile/${encodeURIComponent(username)}`;
