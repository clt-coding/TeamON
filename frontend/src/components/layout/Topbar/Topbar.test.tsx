import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { renderWithProviders } from "../../../test/renderWithProviders";
import { Topbar } from "./Topbar";

describe("Topbar", () => {
  it("shows the League of Legends game tab", () => {
    renderWithProviders(<Topbar />);
    expect(
      screen.getByRole("button", { name: /League of Legends/ }),
    ).toBeInTheDocument();
  });

  it("links the profile chip to the current user's profile", () => {
    renderWithProviders(<Topbar />);
    expect(
      screen.getByRole("link", { name: "Mój profil: Nyxie" }),
    ).toHaveAttribute("href", "/profile/me");
  });

  it("opens the new listing form", async () => {
    renderWithProviders(
      <>
        <Topbar />
        <Routes>
          <Route path="/" element={null} />
          <Route path="/listings/new" element={<p>New listing route</p>} />
        </Routes>
      </>,
    );
    await userEvent.click(screen.getByRole("button", { name: "Nowe ogłoszenie" }));
    expect(screen.getByText("New listing route")).toBeInTheDocument();
  });

  it("puts the new listing button between the language switch and the profile chip", () => {
    renderWithProviders(<Topbar />, { language: "EN" });
    const button = screen.getByRole("button", { name: "New listing" });
    const languages = screen.getByRole("group", { name: /language/i });
    const chip = screen.getByRole("link", { name: /My profile/ });
    expect(languages.compareDocumentPosition(button) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(button.compareDocumentPosition(chip) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });
});
