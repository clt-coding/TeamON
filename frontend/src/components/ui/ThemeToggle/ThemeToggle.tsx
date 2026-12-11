import { useApp } from "../../../context/AppContext";
import { useTranslation } from "../../../i18n";
import type { ResolvedTheme } from "../../../types";
import { cx } from "../../../utils/cx";
import { Icon } from "../Icon";
import styles from "./ThemeToggle.module.css";

const THEMES: Array<{ value: ResolvedTheme; icon: "moon" | "sun"; labelKey: "themeToggle.dark" | "themeToggle.light" }> = [
  { value: "dark", icon: "moon", labelKey: "themeToggle.dark" },
  { value: "light", icon: "sun", labelKey: "themeToggle.light" },
];

export function ThemeToggle() {
  const { resolvedTheme, setTheme } = useApp();
  const { t } = useTranslation();

  return (
    <div className={styles.toggle} role="group" aria-label={t("themeToggle.label")}>
      {THEMES.map(({ value, icon, labelKey }) => (
        <button
          key={value}
          type="button"
          className={cx(resolvedTheme === value && styles.active)}
          aria-pressed={resolvedTheme === value}
          aria-label={t(labelKey)}
          title={t(labelKey)}
          onClick={() => setTheme(value)}
        >
          <Icon name={icon} size={13} />
        </button>
      ))}
    </div>
  );
}