import { Icon } from "../../ui/Icon";
import { RoleIcon } from "../../ui/RoleIcon";
import { SearchSelect } from "../../ui/SearchSelect";
import { countActiveFilters, DEFAULT_FILTERS, type Filters } from "../../../data/filters";
import { GAME_MODES } from "../../../data/gameModes";
import { POSITIONS } from "../../../data/positions";
import type { VoiceChatFilter } from "../../../data/voiceChat";
import { useTranslation } from "../../../i18n";
import { cx } from "../../../utils/cx";
import { ChampionFilter } from "./ChampionFilter";
import { RankRangeSlider } from "./RankRangeSlider";
import styles from "./Sidebar.module.css";

export type SearchType = "player" | "tournament";

export interface SidebarProps {
  collapsed: boolean;
  onCollapsedChange: (collapsed: boolean) => void;
  searchType: SearchType;
  onSearchTypeChange: (searchType: SearchType) => void;
  filters: Filters;
  onFiltersChange: (filters: Filters) => void;
}

/** Adds the item if missing, removes it if present. */
function toggle<T>(list: T[], item: T): T[] {
  return list.includes(item) ? list.filter((value) => value !== item) : [...list, item];
}

const count = (n: number) => (n ? String(n).padStart(2, "0") : "");

export function Sidebar({
  collapsed,
  onCollapsedChange,
  searchType,
  onSearchTypeChange,
  filters,
  onFiltersChange,
}: SidebarProps) {
  const { t } = useTranslation();
  const activeCount = countActiveFilters(filters);
  const update = (changes: Partial<Filters>) => onFiltersChange({ ...filters, ...changes });
  // Clicking the active option again turns the filter off.
  const pickVoiceChat = (value: VoiceChatFilter) =>
    update({ voiceChat: filters.voiceChat === value ? "any" : value });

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
          {activeCount > 0 && <b className={styles.badge}>{count(activeCount)}</b>}
        </div>
      ) : (
        <div className={styles.panel}>
          {/* Search type and clear stay put; only the filters below scroll. */}
          <div className={styles.top}>
            <div className={styles.heading}>
              <span>{t("sidebar.filters")}</span>
              <h2>{t("sidebar.heading")}</h2>
            </div>
            <div className={styles.searchType}>
              <button
                type="button"
                className={cx(searchType === "player" && styles.active)}
                aria-pressed={searchType === "player"}
                onClick={() => onSearchTypeChange("player")}
              >
                <Icon name="users" size={18} /> {t("sidebar.searchPlayer")}
              </button>
              <button
                type="button"
                className={cx(searchType === "tournament" && styles.active)}
                aria-pressed={searchType === "tournament"}
                onClick={() => onSearchTypeChange("tournament")}
              >
                {t("sidebar.searchTournament")}
              </button>
            </div>
            <button
              type="button"
              className={styles.clearFilters}
              disabled={activeCount === 0}
              onClick={() => onFiltersChange(DEFAULT_FILTERS)}
            >
              {t("sidebar.clearFilters")}
              {activeCount > 0 && (
                <>
                  {" "}
                  <span>({count(activeCount)})</span>
                </>
              )}
            </button>
          </div>
          <div className={styles.scroll}>
            <div className={styles.filterGroup}>
              <label>
                {t("sidebar.gameMode")} <span>{count(filters.gameModes.length)}</span>
              </label>
              <div className={cx(styles.positionList, styles.modeList)}>
                {GAME_MODES.map((mode) => (
                  <button
                    type="button"
                    key={mode}
                    onClick={() => update({ gameModes: toggle(filters.gameModes, mode) })}
                    aria-pressed={filters.gameModes.includes(mode)}
                    className={cx(filters.gameModes.includes(mode) && styles.selected)}
                  >
                    {mode}
                  </button>
                ))}
              </div>
            </div>
            <div className={styles.filterGroup}>
              <label>
                {t("sidebar.role")} <span>{count(filters.positions.length)}</span>
              </label>
              <div className={styles.positionList}>
                {POSITIONS.map((position) => (
                  <button
                    type="button"
                    key={position}
                    onClick={() => update({ positions: toggle(filters.positions, position) })}
                    aria-pressed={filters.positions.includes(position)}
                    className={cx(filters.positions.includes(position) && styles.selected)}
                  >
                    <RoleIcon role={position} className={styles.roleIcon} />
                    {position}
                  </button>
                ))}
              </div>
            </div>
            <div className={styles.filterGroup}>
              <label>{t("sidebar.rank")}</label>
              <RankRangeSlider
                value={filters.rankRange}
                onChange={(rankRange) => update({ rankRange })}
              />
            </div>
            <div className={styles.filterGroup}>
              <label id="champion-filter-label">
                {t("sidebar.champions")} <span>{count(filters.champions.length)}</span>
              </label>
              <ChampionFilter
                labelId="champion-filter-label"
                value={filters.champions}
                onChange={(champions) => update({ champions })}
              />
            </div>
            <div className={styles.filterGroup}>
              <label id="language-filter-label">{t("sidebar.language")}</label>
              <SearchSelect
                id="language-filter"
                compact
                searchable={false}
                labelledBy="language-filter-label"
                options={[
                  { value: "", label: t("sidebar.anyLanguage") },
                  { value: "PL", label: t("sidebar.polish") },
                  { value: "EN", label: t("sidebar.english") },
                  { value: "DE", label: t("sidebar.german") },
                ]}
                value={filters.language}
                onChange={(language) => update({ language })}
                placeholder={t("sidebar.anyLanguage")}
              />
            </div>
            <div className={cx(styles.filterGroup, styles.voiceFilter)}>
              <label>VOICE CHAT</label>
              <div>
                <button
                  type="button"
                  className={cx(filters.voiceChat === "yes" && styles.active)}
                  aria-pressed={filters.voiceChat === "yes"}
                  onClick={() => pickVoiceChat("yes")}
                >
                  {t("sidebar.yes")}
                </button>
                <button
                  type="button"
                  className={cx(filters.voiceChat === "no" && styles.active)}
                  aria-pressed={filters.voiceChat === "no"}
                  onClick={() => pickVoiceChat("no")}
                >
                  {t("sidebar.no")}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </aside>
  );
}
