import { useEffect, useId, useRef, useState } from "react";
import { CHAMPIONS } from "../../../data/champions";
import { useTranslation } from "../../../i18n";
import { cx } from "../../../utils/cx";
import { Icon } from "../../ui/Icon";
import styles from "./ChampionFilter.module.css";

export interface ChampionFilterProps {
  /** Id of the group label, so the trigger is announced with it. */
  labelId: string;
  value: string[];
  onChange: (champions: string[]) => void;
  /** "form": the bigger look of the form fields (default: the sidebar look). */
  variant?: "sidebar" | "form";
}

/** Dropdown with a search box and a checkbox per champion. */
export function ChampionFilter({ labelId, value, onChange, variant = "sidebar" }: ChampionFilterProps) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const rootRef = useRef<HTMLDivElement>(null);
  const id = useId();

  // Close on a click outside or Escape.
  useEffect(() => {
    if (!open) return;
    const onPointerDown = (event: PointerEvent) => {
      if (!rootRef.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpen(false);
    };
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  const needle = query.trim().toLowerCase();
  // Selected champions first, then the rest alphabetically (sort is stable).
  const visible = CHAMPIONS.filter((name) => name.toLowerCase().includes(needle)).sort(
    (a, b) => Number(value.includes(b)) - Number(value.includes(a)),
  );
  const toggle = (name: string) =>
    onChange(value.includes(name) ? value.filter((item) => item !== name) : [...value, name]);

  return (
    <div className={cx(styles.root, variant === "form" && styles.form)} ref={rootRef}>
      <button
        type="button"
        className={cx(styles.trigger, open && styles.open)}
        aria-labelledby={`${labelId} ${id}-value`}
        aria-expanded={open}
        aria-controls={`${id}-panel`}
        onClick={() => setOpen(!open)}
      >
        <span id={`${id}-value`}>
          {value.length
            ? t("sidebar.championsSelected", { count: value.length })
            : t("sidebar.anyChampion")}
        </span>
        <Icon name="chevron" size={14} />
      </button>
      {open && (
        <div className={styles.panel} id={`${id}-panel`}>
          <label className={styles.search}>
            <Icon name="search" size={14} />
            <input
              autoFocus
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder={t("sidebar.championSearch")}
              aria-label={t("sidebar.championSearch")}
            />
          </label>
          {visible.length ? (
            <ul className={styles.list}>
              {visible.map((name) => (
                <li key={name}>
                  <label>
                    <input
                      type="checkbox"
                      checked={value.includes(name)}
                      onChange={() => toggle(name)}
                    />
                    {name}
                  </label>
                </li>
              ))}
            </ul>
          ) : (
            <p className={styles.none}>{t("sidebar.noChampions")}</p>
          )}
        </div>
      )}
    </div>
  );
}
