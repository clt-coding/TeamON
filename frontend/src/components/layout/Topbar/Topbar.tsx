import { Link, useNavigate } from "react-router";
import { useAuth } from "../../../context/AuthContext";
import { useMyProfile } from "../../../context/MyProfileContext";
import { Button } from "../../ui/Button";
import { Icon } from "../../ui/Icon";
import { LanguageToggle } from "../../ui/LanguageToggle";
import { Logo } from "../../ui/Logo";
import { ThemeToggle } from "../../ui/ThemeToggle";
import { currentUser } from "../../../data/players.mock";
import { useTranslation } from "../../../i18n";
import { ROUTES } from "../../../routes";
import { cx } from "../../../utils/cx";
import styles from "./Topbar.module.css";

export function Topbar() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { user, signOut } = useAuth();
  // Signed out (the POC demo) the chip still shows the mock player.
  const me = useMyProfile().player ?? currentUser;

  async function handleSignOut() {
    await signOut();
    navigate(ROUTES.home);
  }

  return (
    <header className={styles.topbar}>
      <Logo />
      <nav aria-label={t("topbar.gamesNav")}>
        <button type="button" className={cx(styles.gameTab, styles.active)}>
          <Icon name="game" size={18} /> League of Legends
        </button>
      </nav>
      <div className={styles.actions}>
        <ThemeToggle />
        <LanguageToggle />
        <Button
          className={styles.newListing}
          aria-label={t("listings.newListing")}
          onClick={() => navigate(ROUTES.newListing)}
        >
          <span aria-hidden="true">+</span>
          <span className={styles.newListingText}>{t("listings.newListing")}</span>
        </Button>
        <Link
          to={ROUTES.myProfile}
          className={styles.profileChip}
          aria-label={t("topbar.myProfile", { name: me.username })}
        >
          <img src={me.image} alt="" />
          <span>
            <small>{t("topbar.loggedInAs")}</small>
            {me.username}
          </span>
          <Icon name="chevron" size={16} />
        </Link>
        {user && (
          <button type="button" className={styles.logout} onClick={handleSignOut}>
            {t("topbar.logout")}
          </button>
        )}
      </div>
    </header>
  );
}