import { useMemo, useState } from "react";
import { Sidebar } from "../../components/layout/Sidebar";
import { ListingDetailModal } from "../../components/player/ListingDetailModal";
import { PlayerCard } from "../../components/player/PlayerCard";
import { Icon } from "../../components/ui/Icon";
import { players } from "../../data/players.mock";
import type { VoiceChatFilter } from "../../data/voiceChat";
import { useTranslation } from "../../i18n";
import type { GameMode, Player, Position } from "../../types";
import { EmptyState } from "./components/EmptyState";
import { ListingsHeader } from "./components/ListingsHeader";
import { sortPlayers, useFilteredPlayers, type SortOrder } from "./useFilteredPlayers";
import { cx } from "../../utils/cx";
import styles from "./DashboardPage.module.css";

export function DashboardPage() {
  const { t } = useTranslation();
  const [collapsed, setCollapsed] = useState(false);
  const [positions, setPositions] = useState<Position[]>([]);
  const [gameModes, setGameModes] = useState<GameMode[]>([]);
  const [voiceChat, setVoiceChat] = useState<VoiceChatFilter>("any");
  const [language, setLanguage] = useState("");
  const [sortOrder, setSortOrder] = useState<SortOrder>("newest");
  const [search, setSearch] = useState("");
  const [selected, setSelected] = useState<Player | null>(null);

  const filteredPlayers = useFilteredPlayers(
    players,
    positions,
    search,
    gameModes,
    voiceChat,
    language,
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
        positions={positions}
        onPositionsChange={setPositions}
        gameModes={gameModes}
        onGameModesChange={setGameModes}
        voiceChat={voiceChat}
        onVoiceChatChange={setVoiceChat}
        language={language}
        onLanguageChange={setLanguage}
      />
      <main className={styles.listings}>
        <ListingsHeader search={search} onSearchChange={setSearch} />
        <div className={styles.resultsLine}>
          <span>{t("dashboard.availablePlayers", { count: filteredPlayers.length })}</span>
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
        {filteredPlayers.length ? (
          <div className={styles.cardsGrid}>
            {sortedPlayers.map((player) => (
              <PlayerCard key={player.id} player={player} onOpen={setSelected} />
            ))}
          </div>
        ) : (
          <EmptyState />
        )}
      </main>
      {selected && (
        <ListingDetailModal player={selected} onClose={() => setSelected(null)} />
      )}
    </div>
  );
}
