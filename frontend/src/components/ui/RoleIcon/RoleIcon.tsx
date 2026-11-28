import { roleIcons, type RoleName } from "../../../data/positions";
import { cx } from "../../../utils/cx";

/** Role icon inside the purple role circle (decorative; label the role next to it). */
export function RoleIcon({ role, className }: { role: RoleName; className?: string }) {
  return (
    <span className={cx("role-mark", className)}>
      <img src={roleIcons[role]} alt="" />
    </span>
  );
}
