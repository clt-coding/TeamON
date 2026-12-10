import { RoleIcon } from "../../../../components/ui/RoleIcon";
import { POSITIONS } from "../../../../data/positions";
import type { Position } from "../../../../types";
import { cx } from "../../../../utils/cx";
import { MAX_ROLES } from "./validation";
import styles from "./EditProfileModal.module.css";

export interface RolePickerProps {
  /** Picked roles; all five means Fill. */
  value: Position[];
  onChange: (value: Position[]) => void;
  labelledBy: string;
  describedBy?: string;
  fillLabel: string;
}

/**
 * Role chips with icons, like the dashboard filter. Up to 4 roles, or Fill:
 * Fill picks all five and locks the single roles.
 */
export function RolePicker({ value, onChange, labelledBy, describedBy, fillLabel }: RolePickerProps) {
  const fill = value.length === POSITIONS.length;

  function toggle(position: Position) {
    onChange(value.includes(position) ? value.filter((p) => p !== position) : [...value, position]);
  }

  return (
    <div className={styles.roleList} role="group" aria-labelledby={labelledBy} aria-describedby={describedBy}>
      {POSITIONS.map((position) => {
        const picked = !fill && value.includes(position);
        return (
          <button
            type="button"
            key={position}
            aria-pressed={picked}
            disabled={fill || (!picked && value.length >= MAX_ROLES)}
            className={cx(picked && styles.selected)}
            onClick={() => toggle(position)}
          >
            <RoleIcon role={position} className={styles.roleIcon} />
            {position}
          </button>
        );
      })}
      <button
        type="button"
        aria-pressed={fill}
        className={cx(fill && styles.selected)}
        onClick={() => onChange(fill ? [] : [...POSITIONS])}
      >
        <RoleIcon role="Fill" className={styles.roleIcon} />
        {fillLabel}
      </button>
    </div>
  );
}
