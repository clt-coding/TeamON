import { displayRoles } from "../../../data/positions";
import { rankEmblem } from "../../../data/ranks";
import { countryName, useTranslation } from "../../../i18n";
import type { Player } from "../../../types";
import { cx } from "../../../utils/cx";
import { Icon } from "../../ui/Icon";
import { RoleIcon } from "../../ui/RoleIcon";
import styles from "./PlayerCard.module.css";

const MAX_CHAMPIONS = 3;

export interface PlayerCardProps {
  player: Player;
  onOpen: (player: Player) => void;
  className?: string;
}

export function PlayerCard({ player, onOpen, className }: PlayerCardProps) {
  const { t, language } = useTranslation();
  return (
    <button
      type="button"
      className={cx(styles.card, className)}
      onClick={() => onOpen(player)}
    >
      <div className={styles.top}>
        <div className={styles.info}>
          <div className={styles.header}>
            <div className={styles.avatar}>
              <img
                src={player.image}
                alt={t("card.photoAlt", { name: player.username })}
              />
              <span
                className={cx(styles.dot, player.online && styles.online)}
                role="img"
                aria-label={
                  player.online ? t("card.online") : t("card.offline")
                }
                title={player.online ? t("card.online") : t("card.offline")}
              />
            </div>
            <div className={styles.name}>
              <h3>{player.username}</h3>
              <span>{player.age}</span>
            </div>
          </div>

          <p className={styles.title}>{player.title}</p>

          <ul className={styles.positions} aria-label={t("card.roles")}>
            {displayRoles(player.positions).map((role, index) => (
              <li
                key={role}
                className={cx(styles.position, index === 0 && styles.main)}
                title={role}
              >
                <RoleIcon role={role} className={styles.roleMark} />
                <span className={styles.roleName}>{role}</span>
              </li>
            ))}
          </ul>
        </div>
        <div className={styles.rank}>
          <img src={rankEmblem(player.rank)} alt="" />
          <span>{player.rank}</span>
        </div>
      </div>

      <ul className={styles.champions} aria-label={t("card.champions")}>
        {player.favouriteChampions.slice(0, MAX_CHAMPIONS).map((champion) => (
          <li key={champion}>{champion}</li>
        ))}
      </ul>

      <div className={styles.meta}>
        <span>
          <b className="flag" title={countryName(player.flag, language)}>
            {player.flag}
          </b>
          {player.languages.join(" / ")}
        </span>
        <span title={t("card.voiceChat")}>
          <Icon name="mic" size={13} />
          {player.voiceChat}
        </span>
        {player.yearsPlaying > 0 && (
          <span>
            <Icon name="clock" size={13} />
            {t("card.years", { count: player.yearsPlaying })}
          </span>
        )}
        {player.gameModes.length > 0 && (
          <span title={t("card.gameModes")}>
            <Icon name="game" size={13} />
            {player.gameModes.join(" · ")}
          </span>
        )}
      </div>
    </button>
  );
}
