import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { players } from "../../../data/players.mock";
import { PlayerCard } from "./PlayerCard";
import { renderWithProviders } from "../../../test/renderWithProviders";

const player = players[0];

describe("PlayerCard", () => {
  it("shows the player's key info", () => {
    renderWithProviders(<PlayerCard player={player} onOpen={() => {}} />);
    expect(screen.getByRole("heading", { name: player.username })).toBeInTheDocument();
    expect(screen.getByText(String(player.age))).toBeInTheDocument();
    expect(screen.getByText(player.title)).toBeInTheDocument();
    expect(screen.getByText(player.languages.join(" / "))).toBeInTheDocument();
    expect(screen.getByTitle("Polska")).toHaveTextContent(player.flag);
    expect(screen.getByTitle("Support")).toHaveTextContent("Support");
    expect(screen.getByRole("img", { name: "Online" })).toBeInTheDocument();
    expect(screen.queryByText(/online/i)).not.toBeInTheDocument();
    expect(screen.getByText(player.voiceChat)).toBeInTheDocument();
    expect(screen.getByText(`${player.yearsPlaying} lat`)).toBeInTheDocument();
    expect(screen.getByTitle("Tryby gry")).toHaveTextContent("Solo/Duo · ARAM");
  });

  it("leaves out years playing when they weren't given", () => {
    renderWithProviders(<PlayerCard player={{ ...player, yearsPlaying: 0 }} onOpen={() => {}} />);
    expect(screen.queryByText(/lat$/)).not.toBeInTheDocument();
  });

  it("leaves out game modes when the listing has none", () => {
    renderWithProviders(<PlayerCard player={{ ...player, gameModes: [] }} onOpen={() => {}} />);
    expect(screen.queryByTitle("Tryby gry")).not.toBeInTheDocument();
  });

  it("shows the rank emblem with the rank name under it", () => {
    const { container } = renderWithProviders(
      <PlayerCard player={player} onOpen={() => {}} />,
    );
    expect(screen.getByText(player.rank)).toBeInTheDocument();
    expect(container.querySelector('img[src="/ranks/diamond.png"]')).toBeInTheDocument();
  });

  it("shows every role, main role first", () => {
    renderWithProviders(
      <PlayerCard
        player={{ ...player, positions: ["Top", "Mid", "Jungle"] }}
        onOpen={() => {}}
      />,
    );
    const roles = within(screen.getByRole("list", { name: "Role" })).getAllByRole(
      "listitem",
    );
    expect(roles.map((li) => li.title)).toEqual(["Top", "Mid", "Jungle"]);
    expect(roles.map((li) => li.textContent)).toEqual(["Top", "Mid", "Jungle"]);
    expect(roles[0].querySelector("img")).toHaveAttribute("src", "/roles/top.png");
  });

  it("shows a single Fill role for players who picked every role", () => {
    renderWithProviders(
      <PlayerCard
        player={{ ...player, positions: ["Top", "Jungle", "Mid", "Bot", "Support"] }}
        onOpen={() => {}}
      />,
    );
    const roles = within(screen.getByRole("list", { name: "Role" })).getAllByRole(
      "listitem",
    );
    expect(roles.map((li) => li.textContent)).toEqual(["Fill"]);
    expect(roles[0].querySelector("img")).toHaveAttribute("src", "/roles/fill.png");
  });

  it("shows at most three favourite champions", () => {
    const champions = ["Lux", "Katarina", "Caitlyn", "Ahri"];
    renderWithProviders(
      <PlayerCard player={{ ...player, favouriteChampions: champions }} onOpen={() => {}} />,
    );
    const list = screen.getByRole("list", { name: "Ulubieni bohaterowie" });
    expect(within(list).getAllByRole("listitem").map((li) => li.textContent)).toEqual(
      champions.slice(0, 3),
    );
  });

  it("labels the status dot Offline for offline players", () => {
    const offline = players.find((p) => !p.online)!;
    renderWithProviders(<PlayerCard player={offline} onOpen={() => {}} />);
    expect(screen.getByRole("img", { name: "Offline" })).toBeInTheDocument();
  });

  it("uses English text when EN is selected", () => {
    renderWithProviders(<PlayerCard player={player} onOpen={() => {}} />, {
      language: "EN",
    });
    expect(screen.getByText(`${player.yearsPlaying} yrs`)).toBeInTheDocument();
    expect(screen.getByTitle("Poland")).toHaveTextContent(player.flag);
    expect(screen.getByRole("list", { name: "Favourite champions" })).toBeInTheDocument();
  });

  it("calls onOpen with the player when clicked", async () => {
    const onOpen = vi.fn();
    renderWithProviders(<PlayerCard player={player} onOpen={onOpen} />);
    await userEvent.click(screen.getByRole("button"));
    expect(onOpen).toHaveBeenCalledWith(player);
  });
});
