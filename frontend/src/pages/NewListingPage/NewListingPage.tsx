import { useState } from "react";
import { Navigate, useNavigate } from "react-router";
import { useAuth } from "../../context/AuthContext";
import { useMyProfile } from "../../context/MyProfileContext";
import { useTranslation } from "../../i18n";
import { ROUTES } from "../../routes";
import { PlayerListingForm } from "./components/PlayerListingForm";
import { TypeChoice, type ListingKind } from "./components/TypeChoice";
import styles from "./NewListingPage.module.css";

/** /listings/new: pick the kind of listing, then fill in the player listing. */
export function NewListingPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { status } = useAuth();
  const myProfile = useMyProfile();
  const [kind, setKind] = useState<ListingKind | null>(null);

  if (status === "signedOut") return <Navigate to={ROUTES.auth} replace />;

  return (
    <main className={styles.page}>
      <button type="button" className={styles.backButton} onClick={() => navigate(ROUTES.dashboard)}>
        {t("profile.back")}
      </button>
      <header className={styles.header}>
        <span className="kicker">{t("newListing.kicker")}</span>
        <h1>
          {t("newListing.headingBefore")} <em className="accent">{t("newListing.headingAccent")}</em>
        </h1>
        <p>{t("newListing.subtitle")}</p>
      </header>

      <TypeChoice value={kind} onChange={setKind} />

      {kind === "tournament" && (
        <p className={styles.soon} role="status">
          {t("newListing.tournamentSoon")}
        </p>
      )}
      {kind === "player" &&
        (myProfile.player ? (
          <PlayerListingForm player={myProfile.player} profile={myProfile.profile} saveProfile={myProfile.saveProfile} />
        ) : (
          <p className={styles.loading}>{t("profile.loading")}</p>
        ))}
    </main>
  );
}
