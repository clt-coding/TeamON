import { Button } from "../../../../components/ui/Button";
import { Icon } from "../../../../components/ui/Icon";
import { useTranslation } from "../../../../i18n";
import type { Player } from "../../../../types";
import styles from "./ProfileHeader.module.css";

export interface ProfileHeaderProps {
  player: Player;
  isOwnProfile: boolean;
  /** Opens the edit form; only used on your own profile. */
  onEdit?: () => void;
}

export function ProfileHeader({ player, isOwnProfile, onEdit }: ProfileHeaderProps) {
  const { t } = useTranslation();
  return (
    <section className={styles.hero}>
      <div className={styles.image}>
        <img src={player.image} alt={t("card.photoAlt", { name: player.username })} />
      </div>
      <div className={styles.title}>
        <span className="kicker">{isOwnProfile ? t("profile.mine") : t("profile.player")}</span>
        <h1>{player.username}</h1>
      </div>
      {isOwnProfile ? (
        <Button variant="secondary" className={styles.action} onClick={onEdit}>
          <Icon name="edit" size={18} /> {t("profile.edit")}
        </Button>
      ) : (
        <Button className={styles.action}>
          {t("profile.invite")} <Icon name="arrow" size={18} />
        </Button>
      )}
    </section>
  );
}
