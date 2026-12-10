import { useContext } from "react";
import { MyProfileContext } from "./context";

export function useMyProfile() {
  const context = useContext(MyProfileContext);
  if (!context) throw new Error("useMyProfile must be used inside MyProfileProvider");
  return context;
}
