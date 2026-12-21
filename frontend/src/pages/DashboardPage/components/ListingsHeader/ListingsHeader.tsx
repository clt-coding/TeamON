import { useTranslation } from "../../../../i18n";
import { cx } from "../../../../utils/cx";
import styles from "./ListingsHeader.module.css";

export interface ListingsHeaderProps {
  /** Scrolled down: the title folds away. */
  compact?: boolean;
}

export function ListingsHeader({ compact = false }: ListingsHeaderProps) {
  const { t } = useTranslation();
  return (
    <div className={cx(styles.header, compact && styles.compact)} data-compact={compact}>
      <div>
        <h1>
          {t("listings.titleBefore")} <em className="accent">{t("listings.titleAccent")}</em>
        </h1>
        <p>{t("listings.subtitle")}</p>
      </div>
    </div>
  );
}
