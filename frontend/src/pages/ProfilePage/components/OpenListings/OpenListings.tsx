import { displayRoles } from "../../../../data/positions";
import { PlayerCard } from "../../../../components/player/PlayerCard";
import { Icon } from "../../../../components/ui/Icon";
import { useTranslation } from "../../../../i18n";
import type { Player } from "../../../../types";
import styles from "./OpenListings.module.css";

export interface OpenListingsProps {
  /** Section heading; defaults to "Otwarte ogłoszenia". */
  title?: string;
  listings: Player[];
  /** Shown instead of the cards when there are no listings. */
  emptyText?: string;
  onOpen: (listing: Player) => void;
}

export function OpenListings({ title, listings, emptyText, onOpen }: OpenListingsProps) {
  const { t } = useTranslation();
  return (
    <section aria-labelledby="open-listings-heading">
      <div className={styles.heading}>
        <div>
          <span>{t("openListings.kicker")}</span>
          <h2 id="open-listings-heading">{title ?? t("openListings.title")}</h2>
        </div>
        <b>{String(listings.length).padStart(2, "0")}</b>
      </div>
      {listings.length === 0 && emptyText && <p className={styles.empty}>{emptyText}</p>}
      {listings.map((listing) => (
        <div key={listing.listingId ?? listing.id} className={styles.listing}>
          <PlayerCard player={listing} onOpen={onOpen} className={styles.card} />
          <div className={styles.copy}>
            <span>
              {t("openListings.listing", {
                position: displayRoles(listing.positions).join(" / ").toUpperCase(),
              })}
            </span>
            <h3>{listing.title}</h3>
            <p>{listing.description}</p>
            <button type="button" onClick={() => onOpen(listing)}>
              {t("openListings.details")} <Icon name="arrow" size={14} />
            </button>
          </div>
        </div>
      ))}
    </section>
  );
}
