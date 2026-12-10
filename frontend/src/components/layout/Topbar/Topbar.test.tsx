import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { jsonResponse, mockFetch } from "../../../lib/api/testUtils";
import { renderWithProviders } from "../../../test/renderWithProviders";
import { testProfile } from "../../../test/session";
import { SignIn } from "../../../test/SignIn";
import { Topbar } from "./Topbar";

afterEach(() => vi.unstubAllGlobals());

function renderSignedIn(language?: "EN") {
  mockFetch(jsonResponse(200, { profile: testProfile }));
  renderWithProviders(
    <>
      <SignIn />
      <Topbar />
    </>,
    { language },
  );
}

describe("Topbar", () => {
  it("shows the League of Legends game tab", () => {
    renderWithProviders(<Topbar />);
    expect(
      screen.getByRole("button", { name: /League of Legends/ }),
    ).toBeInTheDocument();
  });

  it("links the profile chip to the signed-in player's profile", async () => {
    renderSignedIn();
    expect(
      await screen.findByRole("link", { name: "Mój profil: kasia_top" }),
    ).toHaveAttribute("href", "/profile/me");
    expect(screen.getByRole("button", { name: "Wyloguj" })).toBeInTheDocument();
  });

  it("offers signing in instead of a profile chip while signed out", () => {
    renderWithProviders(<Topbar />);
    expect(screen.getByRole("link", { name: "Zaloguj się" })).toHaveAttribute("href", "/auth");
    expect(screen.queryByRole("link", { name: /Mój profil/ })).not.toBeInTheDocument();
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

  it("puts the new listing button between the language switch and the profile chip", async () => {
    renderSignedIn("EN");
    const chip = await screen.findByRole("link", { name: /My profile/ });
    const button = screen.getByRole("button", { name: "New listing" });
    const languages = screen.getByRole("group", { name: /language/i });
    expect(languages.compareDocumentPosition(button) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(button.compareDocumentPosition(chip) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });
});
