import { LanguageToggle } from "../../components/ui/LanguageToggle";
import { useApp } from "../../context/AppContext";
import { useTranslation, type TranslationKey } from "../../i18n";
import type { Theme } from "../../types";
import { cx } from "../../utils/cx";
import styles from "./SettingsPage.module.css";

const THEMES: Array<{ value: Theme; labelKey: TranslationKey }> = [
  { value: "system", labelKey: "settings.themeSystem" },
  { value: "light", labelKey: "settings.themeLight" },
  { value: "dark", labelKey: "settings.themeDark" },
];

export function SettingsPage() {
  const { t } = useTranslation();
  const { theme, setTheme } = useApp();

  return (
    <main className={styles.page}>
      <h1>{t("settings.title")}</h1>

      <section className={styles.section} aria-labelledby="settings-theme">
        <h2 id="settings-theme">{t("settings.theme")}</h2>
        <div className={styles.options} role="radiogroup" aria-labelledby="settings-theme">
          {THEMES.map(({ value, labelKey }) => (
            <label key={value} className={cx(styles.option, theme === value && styles.active)}>
              <input
                type="radio"
                name="theme"
                value={value}
                checked={theme === value}
                onChange={() => setTheme(value)}
              />
              {t(labelKey)}
            </label>
          ))}
        </div>
      </section>

      <section className={styles.section} aria-labelledby="settings-language">
        <h2 id="settings-language">{t("settings.language")}</h2>
        <LanguageToggle />
      </section>
    </main>
  );
}
