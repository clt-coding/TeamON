import { useState } from "react";
import { Icon } from "../../ui/Icon";
import { RoleIcon } from "../../ui/RoleIcon";
import { GAME_MODES } from "../../../data/gameModes";
import { POSITIONS } from "../../../data/positions";
import type { VoiceChatFilter } from "../../../data/voiceChat";
import { useTranslation } from "../../../i18n";
import type { GameMode, Position } from "../../../types";
import { cx } from "../../../utils/cx";
import styles from "./Sidebar.module.css";

type SearchType = "player" | "tournament";

export interface SidebarProps {
  collapsed: boolean;
  onCollapsedChange: (collapsed: boolean) => void;
  positions: Position[];
  onPositionsChange: (positions: Position[]) => void;
  gameModes?: GameMode[];
  onGameModesChange?: (gameModes: GameMode[]) => void;
  voiceChat?: VoiceChatFilter;
  onVoiceChatChange?: (voiceChat: VoiceChatFilter) => void;
  /** Language code to filter by (e.g. "PL"); "" means any language. */
  language?: string;
  onLanguageChange?: (language: string) => void;
}

/** Adds the item if missing, removes it if present. */
function toggle<T>(list: T[], item: T): T[] {
  return list.includes(item) ? list.filter((value) => value !== item) : [...list, item];
}

const count = (n: number) => (n ? String(n).padStart(2, "0") : "");

export function Sidebar({
  collapsed,
  onCollapsedChange,
  positions,
  onPositionsChange,
  gameModes = [],
  onGameModesChange = () => {},
  voiceChat = "any",
  onVoiceChatChange = () => {},
  language = "",
  onLanguageChange = () => {},
}: SidebarProps) {
  const { t } = useTranslation();
  const [searchType, setSearchType] = useState<SearchType>("player");
  // Clicking the active option again turns the filter off.
  const pickVoiceChat = (value: VoiceChatFilter) =>
    onVoiceChatChange(voiceChat === value ? "any" : value);


  return (
    <aside className={cx(styles.sidebar, collapsed && styles.collapsed)}>
      <button
        type="button"
        className={styles.collapseButton}
        onClick={() => onCollapsedChange(!collapsed)}
        aria-label={collapsed ? t("sidebar.expand") : t("sidebar.collapse")}
        aria-expanded={!collapsed}
      >
        <Icon name="chevron" />
      </button>
      {collapsed ? (
        <div className={styles.collapsedLabel}>
          <Icon name="sliders" />
          <span>{t("sidebar.filters")}</span>
        </div>
      ) : (
        <>
          <div className={styles.heading}>
            <span>{t("sidebar.kicker")}</span>
            <h2>{t("sidebar.heading")}</h2>
          </div>
          <div className={styles.searchType}>
            <button
              type="button"
              className={cx(searchType === "player" && styles.active)}
              aria-pressed={searchType === "player"}
              onClick={() => setSearchType("player")}
            >
              <Icon name="users" size={18} /> {t("sidebar.searchPlayer")}
            </button>
            <button
              type="button"
              className={cx(searchType === "tournament" && styles.active)}
              aria-pressed={searchType === "tournament"}
              onClick={() => setSearchType("tournament")}
            >
              {t("sidebar.searchTournament")}
            </button>
          </div>
          <div className={styles.filterGroup}>
            <label>
              {t("sidebar.gameMode")} <span>{count(gameModes.length)}</span>
            </label>
            <div className={cx(styles.positionList, styles.modeList)}>
              {GAME_MODES.map((mode) => (
                <button
                  type="button"
                  key={mode}
                  onClick={() => onGameModesChange(toggle(gameModes, mode))}
                  aria-pressed={gameModes.includes(mode)}
                  className={cx(gameModes.includes(mode) && styles.selected)}
                >
                  {mode}
                </button>
              ))}
            </div>
          </div>
          <div className={styles.filterGroup}>
            <label>
              {t("sidebar.role")} <span>{count(positions.length)}</span>
            </label>
            <div className={styles.positionList}>
              {POSITIONS.map((position) => (
                <button
                  type="button"
                  key={position}
                  onClick={() => onPositionsChange(toggle(positions, position))}
                  aria-pressed={positions.includes(position)}
                  className={cx(positions.includes(position) && styles.selected)}
                >
                  <RoleIcon role={position} className={styles.roleIcon} />
                  {position}
                </button>
              ))}
            </div>
          </div>
          <div className={styles.filterGroup}>
            <label htmlFor="language-filter">{t("sidebar.language")}</label>
            <select
              id="language-filter"
              value={language}
              onChange={(event) => onLanguageChange(event.target.value)}
            >
              <option value="">{t("sidebar.anyLanguage")}</option>
              <option value="PL">{t("sidebar.polish")}</option>
              <option value="EN">{t("sidebar.english")}</option>
              <option value="DE">{t("sidebar.german")}</option>
            </select>
          </div>
          <div className={cx(styles.filterGroup, styles.voiceFilter)}>
            <label>VOICE CHAT</label>
            <div>
              <button
                type="button"
                className={cx(voiceChat === "yes" && styles.active)}
                aria-pressed={voiceChat === "yes"}
                onClick={() => pickVoiceChat("yes")}
              >
                {t("sidebar.yes")}
              </button>
              <button
                type="button"
                className={cx(voiceChat === "no" && styles.active)}
                aria-pressed={voiceChat === "no"}
                onClick={() => pickVoiceChat("no")}
              >
                {t("sidebar.no")}
              </button>
            </div>
          </div>
          <button
            type="button"
            className={styles.clearFilters}
            onClick={() => {
              onPositionsChange([]);
              onGameModesChange([]);
              onVoiceChatChange("any");
              onLanguageChange("");
            }}
          >
            {t("sidebar.clearFilters")}
          </button>
        </>
      )}
    </aside>
  );
}
