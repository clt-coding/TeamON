import { useMemo, useRef, useState } from "react";
import { Navigate, useLocation, useNavigate } from "react-router";
import { Sidebar, type SearchType } from "../../components/layout/Sidebar";
import { ListingDetailModal } from "../../components/player/ListingDetailModal";
import { PlayerCard } from "../../components/player/PlayerCard";
import { Icon } from "../../components/ui/Icon";
import { useAuth } from "../../context/AuthContext";
import { DEFAULT_FILTERS, type Filters } from "../../data/filters";
import { useTranslation } from "../../i18n";
import { listListings } from "../../lib/api";
import { ROUTES } from "../../routes";
import { useListingPlayers } from "../../lib/listings";
import type { Player } from "../../types";
import { EmptyState } from "./components/EmptyState";
import { ListingsHeader } from "./components/ListingsHeader";
import { SearchBox } from "./components/SearchBox";
import { sortPlayers, useFilteredPlayers, type SortOrder } from "./useFilteredPlayers";
import { useScrollCollapse } from "./useScrollCollapse";
import { cx } from "../../utils/cx";
import styles from "./DashboardPage.module.css";

/** No tournament listings exist yet; the tournament search mode task will add them. */
const NO_PLAYERS: Player[] = [];

/** Router state of the new listing page after publishing. */
export type DashboardLocationState = { published?: boolean } | null;

export function DashboardPage() {
  const { t } = useTranslation();
  const location = useLocation();
  const navigate = useNavigate();
  const { status, user } = useAuth();
  const [published, setPublished] = useState(
    () => (location.state as DashboardLocationState)?.published === true,
  );
  const [collapsed, setCollapsed] = useState(false);
  const [searchType, setSearchType] = useState<SearchType>("player");
  const [filters, setFilters] = useState<Filters>(DEFAULT_FILTERS);
  const [sortOrder, setSortOrder] = useState<SortOrder>("newest");
  const [search, setSearch] = useState("");
  const [selected, setSelected] = useState<Player | null>(null);
  const cardsScrollRef = useRef<HTMLDivElement>(null);
  const compactHeader = useScrollCollapse(cardsScrollRef);

  const players = useListingPlayers(
    (signal) => listListings({ type: "DUO", limit: 50 }, signal),
    Boolean(user?.registrationComplete),
  );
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

  // A logged-out visitor sees the landing page instead.
  if (status === "signedOut") return <Navigate to={ROUTES.getStarted} replace />;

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
      <main className={cx(styles.listings, compactHeader && styles.compact)}>
        <div className={styles.headerBar}>
          <ListingsHeader compact={compactHeader} />
          {published && (
            <div className={styles.flash} role="status">
              <span>{t("newListing.published")}</span>
              <button
                type="button"
                aria-label={t("newListing.dismiss")}
                onClick={() => {
                  setPublished(false);
                  // Forget it, so a reload doesn't show it again.
                  navigate(".", { replace: true, state: null });
                }}
              >
                <Icon name="close" size={14} />
              </button>
            </div>
          )}
          <div className={styles.resultsLine}>
            <span>
              {t(isTournament ? "dashboard.availableTournaments" : "dashboard.availablePlayers", {
                count: filteredPlayers.length,
              })}
            </span>
            <div className={styles.resultsTools}>
              <SearchBox search={search} onSearchChange={setSearch} />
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
          </div>
        </div>
        <div ref={cardsScrollRef} className={styles.cardsScroll}>
          {sortedPlayers.length ? (
            <div className={styles.cardsGrid}>
              {sortedPlayers.map((player) => (
                <PlayerCard key={player.listingId ?? player.id} player={player} onOpen={setSelected} />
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
