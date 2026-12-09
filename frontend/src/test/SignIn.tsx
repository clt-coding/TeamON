import { useEffect } from "react";
import { useAuth } from "../context/AuthContext";
import type { User } from "../lib/api";
import { testUser } from "./session";

/** Signs `user` in on mount; render it next to the UI under test. */
export function SignIn({ user = testUser }: { user?: User }) {
  const { signIn } = useAuth();
  useEffect(() => {
    signIn({ accessToken: "t", accessTokenExpiresAt: "", user });
  }, []); // eslint-disable-line react-hooks/exhaustive-deps
  return null;
}
