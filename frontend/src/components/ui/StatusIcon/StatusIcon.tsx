import { useId } from "react";
import type { UserStatus } from "../../../types";
import styles from "./StatusIcon.module.css";

/** Our own status shapes: dot, moon, minus-circle and ring. */
export function StatusIcon({ status, size = 12 }: { status: UserStatus; size?: number }) {
  const maskId = useId();
  return (
    <svg
      className={styles[status]}
      width={size}
      height={size}
      viewBox="0 0 12 12"
      aria-hidden="true"
      data-status={status}
    >
      {status !== "online" && (
        <mask id={maskId}>
          <circle cx="6" cy="6" r="6" fill="white" />
          {status === "idle" && <circle cx="3.2" cy="3.2" r="3.6" fill="black" />}
          {status === "dnd" && <rect x="2.6" y="5" width="6.8" height="2" rx="1" fill="black" />}
          {status === "invisible" && <circle cx="6" cy="6" r="2.6" fill="black" />}
        </mask>
      )}
      <circle
        cx="6"
        cy="6"
        r="6"
        fill="currentColor"
        mask={status === "online" ? undefined : `url(#${maskId})`}
      />
    </svg>
  );
}
