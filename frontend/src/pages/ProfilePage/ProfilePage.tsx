import { useState } from "react";
import { Navigate, useNavigate, useParams } from "react-router";
import { ListingDetailModal } from "../../components/player/ListingDetailModal";
import { useAuth } from "../../context/AuthContext";
import { useMyProfile } from "../../context/MyProfileContext";
import { findPlayerByUsername } from "../../data/players.mock";
import { RoleIcon } from "../../components/ui/RoleIcon";
import { displayRoles } from "../../data/positions";
import { rankEmblem } from "../../data/ranks";
import { languageName } from "../../data/spokenLanguages";
import { hasVoiceChat } from "../../data/voiceChat";
import { countryName, useTranslation } from "../../i18n";
import { listMyListings } from "../../lib/api";
import { useListingPlayers } from "../../lib/listings";
import { ROUTES } from "../../routes";
import type { Player } from "../../types";
import { NotFoundPage } from "../NotFoundPage";
import { EditProfileModal } from "./components/EditProfileModal";
import { OpenListings } from "./components/OpenListings";
import { ProfileHeader } from "./components/ProfileHeader";
import { ProfilePanel } from "./components/ProfilePanel";
import styles from "./ProfilePage.module.css";
import { usePlayerProfile } from "./usePlayerProfile";

export function ProfilePage() {
  const { username = "" } = useParams();
  const navigate = useNavigate();
  const { t, language } = useTranslation();
  const [selected, setSelected] = useState<Player | null>(null);
  const [editing, setEditing] = useState(false);
  const { status: authStatus, user } = useAuth();
  const myProfile = useMyProfile();

  const isMe = username === "me";
  const isOwnProfile =
    myProfile.player !== null &&
    (isMe || username.toLowerCase() === myProfile.player.username.toLowerCase());

  // Other players come from the API (it needs a finished sign-up); the
  // dashboard's mock players stay as a fallback until it lists real ones.
  const canAskApi = Boolean(user?.registrationComplete) && !isMe && !isOwnProfile;
  const other = usePlayerProfile(username, canAskApi);
  const myListings = useListingPlayers(
    (signal) => listMyListings({ status: ["ACTIVE"] }, signal),
    isOwnProfile,
  );

  if (isMe && authStatus === "signedOut") return <Navigate to={ROUTES.auth} replace />;

  const player = isOwnProfile ? myProfile.player : (other.player ?? findPlayerByUsername(username));
  const loading = authStatus === "loading" || myProfile.status === "loading" || other.loading;

  if (!player) {
    if (isMe || loading) {
      return (
        <main className={styles.page}>
          <p className={styles.loading}>{t("profile.loading")}</p>
        </main>
      );
    }
    return <NotFoundPage />;
  }

  return (
    <main className={styles.page}>
      <button
        type="button"
        className={styles.backButton}
        onClick={() => navigate(ROUTES.dashboard)}
      >
        {t("profile.back")}
      </button>

      <ProfileHeader
        player={player}
        isOwnProfile={isOwnProfile}
        onEdit={() => setEditing(true)}
      />

      <ProfilePanel kicker={t("profile.aboutKicker")} title={t("profile.aboutTitle")}>
        <dl className={styles.facts}>
          {player.age > 0 && (
            <div>
              <dt>{t("profile.age")}</dt>
              <dd>{player.age}</dd>
            </div>
          )}
          {player.flag && (
            <div>
              <dt>{t("profile.country")}</dt>
              <dd>
                <b className="flag">{player.flag}</b> {countryName(player.flag, language)}
              </dd>
            </div>
          )}
          {player.languages.length > 0 && (
            <div>
              <dt>{t("profile.languages")}</dt>
              <dd>{player.languages.map((code) => languageName(code, language)).join(", ")}</dd>
            </div>
          )}
        </dl>

        <h3 className={styles.label}>{t("profile.bio")}</h3>
        <p>{player.bio || t("profile.emptyBio")}</p>

        {player.interests.length > 0 && (
          <>
            <h3 className={styles.label}>{t("profile.interests")}</h3>
            <div className={styles.tags}>
              {player.interests.map((interest) => (
                <b key={interest}>{interest}</b>
              ))}
            </div>
          </>
        )}

        {player.games.length > 0 && (
          <>
            <h3 className={styles.label}>{t("profile.games")}</h3>
            <div className={styles.tags}>
              {player.games.map((game) => (
                <b key={game.name}>{game.name}</b>
              ))}
            </div>
          </>
        )}
      </ProfilePanel>

      <ProfilePanel kicker={t("profile.lolKicker")} title="League of Legends">
        <div className={styles.stats}>
          <div>
            <span>{t("profile.roles")}</span>
            {player.positions.length > 0 ? (
              <ul className={styles.roles}>
                {displayRoles(player.positions).map((role) => (
                  <li key={role}>
                    <RoleIcon role={role} className={styles.roleIcon} />
                    {role}
                  </li>
                ))}
              </ul>
            ) : (
              <strong>—</strong>
            )}
          </div>
          <div>
            <span>{t("profile.rank")}</span>
            <strong className={styles.rank}>
              <img src={rankEmblem(player.rank)} alt="" />
              {player.rank}
            </strong>
          </div>
          <div>
            <span>{t("profile.voiceChat")}</span>
            <strong>{hasVoiceChat(player) ? t("profile.yes") : t("profile.no")}</strong>
          </div>
        </div>
      </ProfilePanel>

      <OpenListings
        title={isOwnProfile ? t("profile.myListings") : t("openListings.title")}
        listings={isOwnProfile ? myListings : player.title ? [player] : []}
        emptyText={isOwnProfile ? t("profile.noListings") : t("profile.noListingsOther")}
        onOpen={setSelected}
      />

      {selected && (
        <ListingDetailModal player={selected} onClose={() => setSelected(null)} />
      )}

      {editing && isOwnProfile && (
        <EditProfileModal
          player={player}
          onSave={async (edits, avatar) => {
            await myProfile.saveProfile(edits, avatar);
            setEditing(false);
          }}
          onCancel={() => setEditing(false)}
        />
      )}
    </main>
  );
}
