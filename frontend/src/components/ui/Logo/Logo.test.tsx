import { screen } from "@testing-library/react";
import { renderWithProviders } from "../../../test/renderWithProviders";
import { Logo } from "./Logo";

describe("Logo", () => {
  it("links to the main page", () => {
    renderWithProviders(<Logo />, { initialEntries: ["/settings"] });
    expect(
      screen.getByRole("link", { name: "TeamON — strona główna" }),
    ).toHaveAttribute("href", "/");
  });
});
