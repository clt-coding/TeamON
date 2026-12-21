import { fireEvent, screen } from "@testing-library/react";
import { SearchBox } from "./SearchBox";
import { renderWithProviders } from "../../../../test/renderWithProviders";

describe("SearchBox", () => {
  it("shows the current search", () => {
    renderWithProviders(<SearchBox search="nyx" onSearchChange={() => {}} />);
    expect(screen.getByRole("textbox", { name: "Szukaj gracza" })).toHaveValue("nyx");
  });

  it("reports search changes", () => {
    const onSearchChange = vi.fn();
    renderWithProviders(<SearchBox search="" onSearchChange={onSearchChange} />);
    fireEvent.change(screen.getByRole("textbox"), { target: { value: "mid" } });
    expect(onSearchChange).toHaveBeenCalledWith("mid");
  });
});
