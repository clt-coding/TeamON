import { useMemo, useState } from "react";
import { Sidebar, type SearchType } from "../../components/layout/Sidebar";
import { ListingDetailModal } from "../../components/player/ListingDetailModal";
import { PlayerCard } from "../../components/player/PlayerCard";
import { Icon } from "../../components/ui/Icon";
import { DEFAULT_FILTERS, type Filters } from "../../data/filters";
import { players } from "../../data/players.mock";
import { useTranslation } from "../../i18n";
import type { Player } from "../../types";
import { EmptyState } from "./components/EmptyState";
import { ListingsHeader } from "./components/ListingsHeader";
import { sortPlayers, useFilteredPlayers, type SortOrder } from "./useFilteredPlayers";
import { cx } from "../../utils/cx";
import styles from "./DashboardPage.module.css";

/** No tournament listings exist yet; the tournament search mode task will add them. */
const NO_PLAYERS: Player[] = [];

export function DashboardPage() {
  const { t } = useTranslation();
  const [collapsed, setCollapsed] = useState(false);
  const [searchType, setSearchType] = useState<SearchType>("player");
  const [filters, setFilters] = useState<Filters>(DEFAULT_FILTERS);
  const [sortOrder, setSortOrder] = useState<SortOrder>("newest");
  const [search, setSearch] = useState("");
  const [selected, setSelected] = useState<Player | null>(null);

  const isTournament = searchType === "tournament";
  const filteredPlayers = useFilteredPlayers(
    isTournament ? NO_PLAYERS : players,
    filters,
    search,
  );
  const sortedPlayers = useMemo(
    () => sortPlayers(filteredPlayers, sortOrder),
    [filteredPlayers, sortOrder],
  );

  return (
    <div className={styles.layout}>
      <Sidebar
        collapsed={collapsed}
        onCollapsedChange={setCollapsed}
        searchType={searchType}
        onSearchTypeChange={setSearchType}
        filters={filters}
        onFiltersChange={setFilters}
      />
      <main className={styles.listings}>
        <ListingsHeader search={search} onSearchChange={setSearch} />
        <div className={styles.resultsLine}>
          <span>
            {t(isTournament ? "dashboard.availableTournaments" : "dashboard.availablePlayers", {
              count: filteredPlayers.length,
            })}
          </span>
          <button
            type="button"
            className={cx(sortOrder === "oldest" && styles.ascending)}
            aria-label={t("dashboard.sortLabel", {
              order: t(sortOrder === "newest" ? "dashboard.newest" : "dashboard.oldest"),
            })}
            onClick={() => setSortOrder(sortOrder === "newest" ? "oldest" : "newest")}
          >
            {t(sortOrder === "newest" ? "dashboard.newest" : "dashboard.oldest")}{" "}
            <Icon name="chevron" size={14} />
          </button>
        </div>
        <div className={styles.cardsScroll}>
          {sortedPlayers.length ? (
            <div className={styles.cardsGrid}>
              {sortedPlayers.map((player) => (
                <PlayerCard key={player.id} player={player} onOpen={setSelected} />
              ))}
            </div>
          ) : (
            <EmptyState
              message={t(isTournament ? "listings.emptyTournaments" : "listings.emptyPlayers")}
            />
          )}
        </div>
      </main>
      {selected && (
        <ListingDetailModal player={selected} onClose={() => setSelected(null)} />
      )}
    </div>
  );
}
