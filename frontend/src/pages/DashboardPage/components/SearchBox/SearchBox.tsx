import { Icon } from "../../../../components/ui/Icon";
import { useTranslation } from "../../../../i18n";
import styles from "./SearchBox.module.css";

export interface SearchBoxProps {
  search: string;
  onSearchChange: (search: string) => void;
}

export function SearchBox({ search, onSearchChange }: SearchBoxProps) {
  const { t } = useTranslation();
  return (
    <label className={styles.searchBox}>
      <Icon name="search" />
      <input
        value={search}
        onChange={(event) => onSearchChange(event.target.value)}
        placeholder={t("listings.searchPlaceholder")}
        aria-label={t("listings.searchLabel")}
      />
    </label>
  );
}
