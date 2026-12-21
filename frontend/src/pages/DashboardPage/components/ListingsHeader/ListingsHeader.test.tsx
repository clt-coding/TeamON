import { screen } from "@testing-library/react";
import { ListingsHeader } from "./ListingsHeader";
import { renderWithProviders } from "../../../../test/renderWithProviders";

describe("ListingsHeader", () => {
  it("shows the title", () => {
    renderWithProviders(<ListingsHeader />);
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent(
      "Znajdź swój team.",
    );
  });

  it("marks itself compact so the title folds away", () => {
    const { container } = renderWithProviders(<ListingsHeader compact />);
    expect(container.firstChild).toHaveAttribute("data-compact", "true");
  });
});
