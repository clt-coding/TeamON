import { useEffect, useRef, useState } from "react";
import { Icon } from "../../../../components/ui/Icon";
import { RANK_TIERS, rankEmblem, type RankTier } from "../../../../data/ranks";
import { cx } from "../../../../utils/cx";
import styles from "./EditProfileModal.module.css";

const tierName = (tier: RankTier) => tier.charAt(0).toUpperCase() + tier.slice(1);

export interface RankSelectProps {
  id: string;
  /** "" = unranked. */
  value: RankTier | "";
  onChange: (value: RankTier | "") => void;
  unrankedLabel: string;
}

/** Rank dropdown with the tier emblem next to each option. */
export function RankSelect({ id, value, onChange, unrankedLabel }: RankSelectProps) {
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);

  const options: { value: RankTier | ""; label: string; emblem: string }[] = [
    { value: "", label: unrankedLabel, emblem: rankEmblem("") },
    ...RANK_TIERS.map((tier) => ({ value: tier, label: tierName(tier), emblem: rankEmblem(tier) })),
  ];
  const current = options.find((option) => option.value === value) ?? options[0];

  useEffect(() => {
    if (!open) return;
    const onPointerDown = (event: PointerEvent) => {
      if (!rootRef.current?.contains(event.target as Node)) setOpen(false);
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        // Tell an enclosing modal this Esc only closed the dropdown.
        event.preventDefault();
        setOpen(false);
        triggerRef.current?.focus();
      }
    };
    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  function pick(next: RankTier | "") {
    onChange(next);
    setOpen(false);
    triggerRef.current?.focus();
  }

  return (
    <div className={styles.rankSelect} ref={rootRef}>
      <button
        ref={triggerRef}
        id={id}
        type="button"
        className={styles.rankTrigger}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={`${id}-list`}
        onClick={() => setOpen((prev) => !prev)}
      >
        <img src={current.emblem} alt="" />
        <span>{current.label}</span>
        <Icon name="chevron" size={14} />
      </button>
      {open && (
        <ul className={styles.rankList} id={`${id}-list`} role="listbox" aria-labelledby={id}>
          {options.map((option) => (
            <li
              key={option.value || "unranked"}
              role="option"
              aria-selected={option.value === value}
              tabIndex={0}
              className={cx(option.value === value && styles.selected)}
              onClick={() => pick(option.value)}
              onKeyDown={(event) => {
                if (event.key === "Enter" || event.key === " ") {
                  event.preventDefault();
                  pick(option.value);
                }
              }}
            >
              <img src={option.emblem} alt="" />
              {option.label}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
