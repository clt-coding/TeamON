import { screen } from "@testing-library/react";
import { players } from "../../../../data/players.mock";
import { ProfileHeader } from "./ProfileHeader";
import { renderWithProviders } from "../../../../test/renderWithProviders";

const player = players[2];

describe("ProfileHeader", () => {
  it("shows only the label, the name and the photo", () => {
    renderWithProviders(<ProfileHeader player={player} isOwnProfile={false} />);
    expect(screen.getByText("PROFIL GRACZA")).toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent(new RegExp(`^${player.username}$`));
    expect(screen.getByRole("img")).toHaveAttribute("src", player.image);
    expect(screen.queryByText(/Niemcy/)).not.toBeInTheDocument();
    expect(screen.queryByText(player.rank, { exact: false })).not.toBeInTheDocument();
    expect(screen.queryByLabelText("Online")).not.toBeInTheDocument();
  });

  it("offers an invite on someone else's profile", () => {
    renderWithProviders(<ProfileHeader player={player} isOwnProfile={false} />);
    expect(screen.getByRole("button", { name: /Zaproś do drużyny/ })).toBeInTheDocument();
  });

  it("offers editing on my own profile", () => {
    renderWithProviders(<ProfileHeader player={player} isOwnProfile />);
    expect(screen.getByRole("button", { name: /Edytuj profil/ })).toBeInTheDocument();
    expect(screen.getByText("MÓJ PROFIL")).toBeInTheDocument();
  });
});
