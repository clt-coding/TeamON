import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { players } from "../../../../data/players.mock";
import { resizeToDataUrl, PhotoError } from "../../../../lib/image";
import { renderWithProviders } from "../../../../test/renderWithProviders";
import { EditProfileModal } from "./EditProfileModal";

vi.mock("../../../../lib/image", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../../../lib/image")>();
  return { ...actual, resizeToDataUrl: vi.fn() };
});

// Nyxie: Support, PL / EN, Diamond IV, Discord.
const player = players[0];

function renderModal() {
  const onSave = vi.fn();
  const onCancel = vi.fn();
  renderWithProviders(<EditProfileModal player={player} onSave={onSave} onCancel={onCancel} />);
  return { onSave, onCancel };
}

afterEach(() => vi.clearAllMocks());

describe("EditProfileModal", () => {
  it("is filled in with the current profile", () => {
    renderModal();
    expect(screen.getByRole("dialog", { name: "Edytuj profil" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "O mnie" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "League of Legends" })).toBeInTheDocument();
    expect(screen.getByLabelText("Nick")).toHaveValue("Nyxie");
    expect(screen.getByLabelText("Wiek")).toHaveValue(22);
    expect(screen.getByLabelText("Kraj")).toHaveTextContent("Polska");
    expect(screen.getByLabelText("Opis")).toHaveValue(player.bio);
    expect(screen.getByRole("button", { name: "Support" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByRole("button", { name: "Top" })).toHaveAttribute("aria-pressed", "false");
    expect(screen.getByLabelText("Ranga")).toHaveTextContent("Diamond");
    expect(screen.getByLabelText("Dywizja")).toHaveValue("4");
    expect(screen.getByRole("radio", { name: "Tak" })).toBeChecked();
  });

  it("saves the edited values", async () => {
    const { onSave, onCancel } = renderModal();
    const nick = screen.getByLabelText("Nick");
    await userEvent.clear(nick);
    await userEvent.type(nick, "nyx_2");
    await userEvent.clear(screen.getByLabelText("Wiek"));
    await userEvent.type(screen.getByLabelText("Wiek"), "30");
    await userEvent.clear(screen.getByLabelText("Opis"));
    await userEvent.type(screen.getByLabelText("Opis"), "Nowy opis");
    await userEvent.click(screen.getByRole("button", { name: "Mid" }));
    await userEvent.click(screen.getByRole("button", { name: "Support" }));
    await userEvent.click(screen.getByLabelText("Ranga"));
    await userEvent.click(screen.getByRole("option", { name: "Master" }));
    expect(screen.queryByLabelText("Dywizja")).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole("radio", { name: "Nie" }));
    await userEvent.click(screen.getByRole("button", { name: "Zapisz zmiany" }));

    expect(onSave).toHaveBeenCalledWith({
      username: "nyx_2",
      age: 30,
      flag: "PL",
      bio: "Nowy opis",
      positions: ["Mid"],
      languages: ["PL", "EN"],
      voiceChat: "Brak",
      rank: "Master",
      image: player.image,
    });
    expect(onCancel).not.toHaveBeenCalled();
  });

  it("allows at most 4 roles", async () => {
    renderModal();
    for (const role of ["Top", "Jungle", "Mid"]) {
      await userEvent.click(screen.getByRole("button", { name: role }));
    }
    expect(screen.getByRole("button", { name: "Bot" })).toBeDisabled();
    expect(screen.getByRole("button", { name: "Fill" })).toBeEnabled();
  });

  it("Fill picks every role and locks the single ones", async () => {
    const { onSave } = renderModal();
    await userEvent.click(screen.getByRole("button", { name: "Fill" }));
    expect(screen.getByRole("button", { name: "Fill" })).toHaveAttribute("aria-pressed", "true");
    for (const role of ["Top", "Jungle", "Mid", "Bot", "Support"]) {
      expect(screen.getByRole("button", { name: role })).toBeDisabled();
    }
    await userEvent.click(screen.getByRole("button", { name: "Zapisz zmiany" }));
    expect(onSave).toHaveBeenCalledWith(
      expect.objectContaining({ positions: ["Top", "Jungle", "Mid", "Bot", "Support"] }),
    );
  });

  it("shows each rank's emblem in the dropdown", async () => {
    renderModal();
    await userEvent.click(screen.getByLabelText("Ranga"));
    const options = within(screen.getByRole("listbox")).getAllByRole("option");
    expect(options).toHaveLength(11);
    expect(options[0]).toHaveTextContent("Bez rangi");
    expect(options[0].querySelector("img")).toHaveAttribute("src", "/ranks/unranked.png");
    expect(options[4]).toHaveTextContent("Gold");
    expect(options[4].querySelector("img")).toHaveAttribute("src", "/ranks/gold.png");
    expect(screen.getByRole("option", { name: "Diamond" })).toHaveAttribute("aria-selected", "true");
  });

  it("shows errors and doesn't save invalid input", async () => {
    const { onSave } = renderModal();
    await userEvent.clear(screen.getByLabelText("Nick"));
    await userEvent.clear(screen.getByLabelText("Wiek"));
    fireEvent.change(screen.getByLabelText("Opis"), { target: { value: "a".repeat(1001) } });
    await userEvent.click(screen.getByRole("button", { name: "Support" }));
    await userEvent.click(screen.getByRole("button", { name: "Zapisz zmiany" }));

    expect(screen.getByText("Nick jest wymagany")).toBeInTheDocument();
    expect(screen.getByText("Podaj wiek od 13 do 100 lat")).toBeInTheDocument();
    expect(screen.getByText("Opis może mieć maksymalnie 1000 znaków")).toBeInTheDocument();
    expect(screen.getByText("Wybierz od 1 do 4 ról albo Fill")).toBeInTheDocument();
    expect(screen.getByLabelText("Nick")).toHaveAttribute("aria-invalid", "true");
    expect(onSave).not.toHaveBeenCalled();

    // Fixing a field clears its error.
    await userEvent.type(screen.getByLabelText("Nick"), "ok_nick");
    expect(screen.queryByText("Nick jest wymagany")).not.toBeInTheDocument();
  });

  it("requires a division below Master", async () => {
    const { onSave } = renderModal();
    await userEvent.click(screen.getByLabelText("Ranga"));
    await userEvent.click(screen.getByRole("option", { name: "Gold" }));
    await userEvent.selectOptions(screen.getByLabelText("Dywizja"), "");
    await userEvent.click(screen.getByRole("button", { name: "Zapisz zmiany" }));
    expect(screen.getByRole("alert")).toHaveTextContent("Wybierz dywizję");
    expect(onSave).not.toHaveBeenCalled();
  });

  it.each([
    ["Cancel", () => userEvent.click(screen.getByRole("button", { name: "Anuluj" }))],
    ["the close button", () => userEvent.click(screen.getByRole("button", { name: "Zamknij" }))],
    ["Escape", () => userEvent.keyboard("{Escape}")],
    ["a backdrop click", () => fireEvent.mouseDown(screen.getByTestId("modal-backdrop"))],
  ])("closes without saving on %s", async (_, close) => {
    const { onSave, onCancel } = renderModal();
    await userEvent.type(screen.getByLabelText("Nick"), "zmiana");
    await close();
    expect(onCancel).toHaveBeenCalledTimes(1);
    expect(onSave).not.toHaveBeenCalled();
  });

  it("doesn't close on a click inside the dialog", () => {
    const { onCancel } = renderModal();
    fireEvent.mouseDown(screen.getByRole("dialog"));
    expect(onCancel).not.toHaveBeenCalled();
  });

  it.each(["Języki", "Ranga"])("Escape in the open %s dropdown closes only the dropdown", async (label) => {
    const { onCancel } = renderModal();
    await userEvent.click(screen.getByLabelText(label));
    await userEvent.keyboard("{Escape}");
    expect(onCancel).not.toHaveBeenCalled();
    await userEvent.keyboard("{Escape}");
    expect(onCancel).toHaveBeenCalledTimes(1);
  });

  it("previews a new photo and saves it", async () => {
    vi.mocked(resizeToDataUrl).mockResolvedValueOnce("data:image/webp;base64,NEW");
    const { onSave } = renderModal();
    const input = screen.getByLabelText("Zmień zdjęcie", { selector: "input" });
    await userEvent.upload(input, new File(["x"], "me.png", { type: "image/png" }));

    await waitFor(() =>
      expect(screen.getByAltText("Podgląd zdjęcia profilowego")).toHaveAttribute("src", "data:image/webp;base64,NEW"),
    );
    await userEvent.click(screen.getByRole("button", { name: "Zapisz zmiany" }));
    expect(onSave).toHaveBeenCalledWith(expect.objectContaining({ image: "data:image/webp;base64,NEW" }));
  });

  it("shows an error for a photo it can't use", async () => {
    vi.mocked(resizeToDataUrl).mockRejectedValueOnce(new PhotoError("size"));
    renderModal();
    await userEvent.upload(
      screen.getByLabelText("Zmień zdjęcie", { selector: "input" }),
      new File(["x"], "big.png", { type: "image/png" }),
    );
    expect(await screen.findByText("Zdjęcie może mieć maksymalnie 5 MB")).toBeInTheDocument();
    expect(screen.getByAltText("Podgląd zdjęcia profilowego")).toHaveAttribute("src", player.image);
  });

  it("removes the photo", async () => {
    const { onSave } = renderModal();
    await userEvent.click(screen.getByRole("button", { name: "Usuń zdjęcie" }));
    await userEvent.click(screen.getByRole("button", { name: "Zapisz zmiany" }));
    expect(onSave).toHaveBeenCalledWith(expect.objectContaining({ image: "/avatar-placeholder.svg" }));
  });
});
