import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { players } from "../../../../test/players";
import { ApiError } from "../../../../lib/api";
import { renderWithProviders } from "../../../../test/renderWithProviders";
import { EditProfileModal } from "./EditProfileModal";

// Nyxie: 22, PL, Support, PL / EN, Diamond IV, Discord; with a saved photo.
const player = { ...players[0], image: "/api/v1/avatars/a1" };

function renderModal(onSave = vi.fn().mockResolvedValue(undefined)) {
  const onCancel = vi.fn();
  renderWithProviders(<EditProfileModal player={player} onSave={onSave} onCancel={onCancel} />);
  return { onSave, onCancel };
}

const save = () => userEvent.click(screen.getByRole("button", { name: "Zapisz zmiany" }));
const photoInput = () => screen.getByLabelText("Zmień zdjęcie", { selector: "input" });

beforeEach(() => {
  // jsdom has no object URLs.
  URL.createObjectURL = vi.fn(() => "blob:preview");
  URL.revokeObjectURL = vi.fn();
});

afterEach(() => vi.clearAllMocks());

describe("EditProfileModal", () => {
  it("is filled in with the current profile", () => {
    renderModal();
    expect(screen.getByRole("dialog", { name: "Edytuj profil" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "O mnie" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "League of Legends" })).toBeInTheDocument();
    expect(screen.getByLabelText("Nick")).toHaveValue("Nyxie");
    expect(screen.getByLabelText("Nick")).toHaveAttribute("readonly");
    expect(screen.getByLabelText("Wiek")).toHaveValue(22);
    expect(screen.getByLabelText("Kraj")).toHaveTextContent("Polska");
    expect(screen.getByLabelText("Opis")).toHaveValue(player.bio);
    expect(screen.getByRole("button", { name: "Support" })).toHaveAttribute("aria-pressed", "true");
    expect(screen.getByRole("button", { name: "Top" })).toHaveAttribute("aria-pressed", "false");
    expect(screen.getByLabelText("Ranga")).toHaveTextContent("Diamond");
    expect(screen.getByLabelText("Dywizja")).toHaveTextContent("IV");
    expect(screen.getByRole("radio", { name: "Tak" })).toBeChecked();
  });

  it("saves the edited values in API form", async () => {
    const { onSave, onCancel } = renderModal();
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
    await save();

    expect(onSave).toHaveBeenCalledWith(
      {
        age: 30,
        countryCode: "PL",
        bio: "Nowy opis",
        positions: ["MID"],
        languages: ["PL", "EN"],
        rank: "MASTER",
        rankDivision: null,
        voiceChat: false,
      },
      { type: "keep" },
    );
    expect(onCancel).not.toHaveBeenCalled();
  });

  it("shows that it is saving and blocks a second save", async () => {
    let finish: () => void = () => {};
    renderModal(vi.fn(() => new Promise<void>((resolve) => (finish = resolve))));
    await save();
    expect(screen.getByRole("button", { name: "Zapisywanie…" })).toBeDisabled();
    finish();
  });

  it("shows an invalid field the API reports next to it", async () => {
    renderModal(vi.fn().mockRejectedValue(new ApiError(400, "invalid_field", "age out of range", "age")));
    await save();
    const age = screen.getByLabelText("Wiek");
    expect(await screen.findByText("Popraw tę wartość")).toBeInTheDocument();
    expect(age).toHaveAttribute("aria-invalid", "true");
    expect(screen.getByRole("button", { name: "Zapisz zmiany" })).toBeEnabled();
  });

  it.each([
    [new ApiError(0, "network_error", "x"), "Brak połączenia z serwerem. Spróbuj ponownie."],
    [new ApiError(500, "internal_error", "x"), "Nie udało się zapisać profilu. Spróbuj ponownie."],
  ])("shows a form error when saving fails (%s)", async (error, text) => {
    renderModal(vi.fn().mockRejectedValue(error));
    await save();
    expect(await screen.findByRole("alert")).toHaveTextContent(text);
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
    await save();
    expect(onSave).toHaveBeenCalledWith(
      expect.objectContaining({ positions: ["TOP", "JUNGLE", "MID", "BOT", "SUPPORT"] }),
      { type: "keep" },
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

  it("moves focus into the rank list on open and through it with the arrow keys", async () => {
    renderModal();
    await userEvent.click(screen.getByLabelText("Ranga"));
    expect(screen.getByRole("option", { name: "Diamond" })).toHaveFocus();
    await userEvent.keyboard("{ArrowUp}");
    expect(screen.getByRole("option", { name: "Emerald" })).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    expect(screen.getByLabelText("Ranga")).toHaveTextContent("Emerald");
  });

  it("shows errors and doesn't save invalid input", async () => {
    const { onSave } = renderModal();
    await userEvent.clear(screen.getByLabelText("Wiek"));
    await userEvent.type(screen.getByLabelText("Wiek"), "9");
    fireEvent.change(screen.getByLabelText("Opis"), { target: { value: "a".repeat(1001) } });
    await userEvent.click(screen.getByRole("button", { name: "Support" }));
    await save();

    expect(screen.getByText("Podaj wiek od 13 do 100 lat")).toBeInTheDocument();
    expect(screen.getByText("Opis może mieć maksymalnie 1000 znaków")).toBeInTheDocument();
    expect(screen.getByText("Wybierz od 1 do 4 ról albo Fill")).toBeInTheDocument();
    expect(screen.getByLabelText("Wiek")).toHaveAttribute("aria-invalid", "true");
    expect(onSave).not.toHaveBeenCalled();

    // Fixing a field clears its error.
    await userEvent.type(screen.getByLabelText("Wiek"), "0");
    expect(screen.queryByText("Podaj wiek od 13 do 100 lat")).not.toBeInTheDocument();
  });

  it("requires a division below Master", async () => {
    const { onSave } = renderModal();
    // Master has no divisions, so going back to Gold leaves the division empty.
    await userEvent.click(screen.getByLabelText("Ranga"));
    await userEvent.click(screen.getByRole("option", { name: "Master" }));
    await userEvent.click(screen.getByLabelText("Ranga"));
    await userEvent.click(screen.getByRole("option", { name: "Gold" }));
    expect(screen.getByLabelText("Dywizja")).toHaveTextContent("Wybierz dywizję");
    await save();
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
    await userEvent.type(screen.getByLabelText("Opis"), " zmiana");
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

  it("previews a new photo and sends it with the save", async () => {
    const { onSave } = renderModal();
    const file = new File(["x"], "me.png", { type: "image/png" });
    await userEvent.upload(photoInput(), file);

    expect(screen.getByAltText("Podgląd zdjęcia profilowego")).toHaveAttribute("src", "blob:preview");
    await save();
    expect(onSave).toHaveBeenCalledWith(expect.anything(), { type: "upload", file });
  });

  it("refuses a photo of the wrong type or over 10 MB", async () => {
    const { onSave } = renderModal();
    await userEvent.upload(photoInput(), new File(["x"], "me.heic", { type: "image/heic" }), { applyAccept: false });
    expect(screen.getByText("Wybierz plik JPG, PNG, WebP lub GIF")).toBeInTheDocument();

    const big = new File(["x"], "big.png", { type: "image/png" });
    Object.defineProperty(big, "size", { value: 10 * 1024 * 1024 + 1 });
    await userEvent.upload(photoInput(), big);
    expect(screen.getByText("Zdjęcie może mieć maksymalnie 10 MB")).toBeInTheDocument();

    expect(screen.getByAltText("Podgląd zdjęcia profilowego")).toHaveAttribute("src", player.image);
    await save();
    expect(onSave).toHaveBeenCalledWith(expect.anything(), { type: "keep" });
  });

  it("shows a photo the API refused", async () => {
    renderModal(vi.fn().mockRejectedValue(new ApiError(415, "unsupported_image", "x")));
    await userEvent.upload(photoInput(), new File(["x"], "me.png", { type: "image/png" }));
    await save();
    await waitFor(() => expect(screen.getByText("Wybierz plik JPG, PNG, WebP lub GIF")).toBeInTheDocument());
  });

  it("removes the photo", async () => {
    const { onSave } = renderModal();
    await userEvent.click(screen.getByRole("button", { name: "Usuń zdjęcie" }));
    expect(screen.getByAltText("Podgląd zdjęcia profilowego")).toHaveAttribute("src", "/avatar-placeholder.svg");
    await save();
    expect(onSave).toHaveBeenCalledWith(expect.anything(), { type: "remove" });
  });
});
