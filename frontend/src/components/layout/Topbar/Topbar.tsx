import { Link, useNavigate } from "react-router";
import { useAuth } from "../../../context/AuthContext";
import { useMyProfile } from "../../../context/MyProfileContext";
import { Button } from "../../ui/Button";
import { Icon } from "../../ui/Icon";
import { Logo } from "../../ui/Logo";
import { useTranslation } from "../../../i18n";
import { ROUTES } from "../../../routes";
import { cx } from "../../../utils/cx";
import { ProfileMenu } from "./ProfileMenu";
import styles from "./Topbar.module.css";

export function Topbar() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { user } = useAuth();
  const me = useMyProfile().player;

  return (
    <header className={styles.topbar}>
      <Logo />
      <nav aria-label={t("topbar.gamesNav")}>
        <button type="button" className={cx(styles.gameTab, styles.active)}>
          <Icon name="game" size={18} /> League of Legends
        </button>
      </nav>
      <div className={styles.actions}>
        <Button
          className={styles.newListing}
          aria-label={t("listings.newListing")}
          onClick={() => navigate(ROUTES.newListing)}
        >
          <span aria-hidden="true">+</span>
          <span className={styles.newListingText}>{t("listings.newListing")}</span>
        </Button>
        {user ? (
          <ProfileMenu
            username={me?.username ?? user.username ?? user.email}
            image={me?.image ?? "/avatar-placeholder.svg"}
          />
        ) : (
          <Link to={ROUTES.auth} className={styles.signIn}>
            {t("topbar.signIn")}
          </Link>
        )}
      </div>
    </header>
  );
}
