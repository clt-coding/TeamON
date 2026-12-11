import { useContext } from "react";
import { StatusContext } from "./context";

export function useMyStatus() {
  const context = useContext(StatusContext);
  if (!context) throw new Error("useMyStatus must be used within a StatusProvider");
  return context;
}
