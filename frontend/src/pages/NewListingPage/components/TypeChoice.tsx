import { Icon } from "../../../components/ui/Icon";
import { useTranslation } from "../../../i18n";
import { cx } from "../../../utils/cx";
import styles from "../NewListingPage.module.css";

export type ListingKind = "player" | "tournament";

export interface TypeChoiceProps {
  /** null until the player picks one. */
  value: ListingKind | null;
  onChange: (value: ListingKind) => void;
}

/** Two tiles: a player listing or a tournament listing. */
export function TypeChoice({ value, onChange }: TypeChoiceProps) {
  const { t } = useTranslation();
  const tiles: { kind: ListingKind; label: string; hint: string }[] = [
    { kind: "player", label: t("newListing.typePlayer"), hint: t("newListing.typePlayerHint") },
    { kind: "tournament", label: t("newListing.typeTournament"), hint: t("newListing.typeTournamentHint") },
  ];
  return (
    <div className={styles.typeChoice} role="group" aria-label={t("newListing.typeLabel")}>
      {tiles.map(({ kind, label, hint }) => (
        <button
          key={kind}
          type="button"
          aria-pressed={value === kind}
          className={cx(value === kind && styles.active)}
          onClick={() => onChange(kind)}
        >
          <Icon name={kind === "player" ? "users" : "game"} size={20} />
          <strong>{label}</strong>
          <small>{hint}</small>
        </button>
      ))}
    </div>
  );
}
