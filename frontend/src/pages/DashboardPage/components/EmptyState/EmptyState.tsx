import { useTranslation } from "../../../../i18n";
import styles from "./EmptyState.module.css";

/** Small grey note centred in the cards area when there is nothing to show. */
export function EmptyState({ message }: { message?: string }) {
  const { t } = useTranslation();
  return (
    <div className={styles.empty} role="status">
      <p>{message ?? t("listings.emptyPlayers")}</p>
    </div>
  );
}
