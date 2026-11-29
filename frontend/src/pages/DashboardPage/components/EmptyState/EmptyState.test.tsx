import { screen } from "@testing-library/react";
import { EmptyState } from "./EmptyState";
import { renderWithProviders } from "../../../../test/renderWithProviders";

describe("EmptyState", () => {
  it("says there are no players by default", () => {
    renderWithProviders(<EmptyState />);
    expect(screen.getByRole("status")).toHaveTextContent("Brak dostępnych graczy :(");
  });

  it("accepts a custom message", () => {
    renderWithProviders(<EmptyState message="Nic tu nie ma" />);
    expect(screen.getByRole("status")).toHaveTextContent("Nic tu nie ma");
  });
});
