import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { renderWithProviders } from "../../test/renderWithProviders";
import { AuthPage } from "../AuthPage";
import { LandingPage } from "./LandingPage";

function setup() {
  renderWithProviders(
    <Routes>
      <Route path="/" element={<LandingPage />} />
      <Route path="/auth" element={<AuthPage />} />
    </Routes>,
  );
}

describe("LandingPage", () => {
  it("shows the promo copy", () => {
    setup();

    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent(
      "Przestań graćz przypadkiem.",
    );
    expect(
      screen.getByText(/Masz dość grania z losowymi osobami/),
    ).toBeInTheDocument();
    expect(
      screen.getByText(/Brakuje Wam ostatniej osoby w drużynie/),
    ).toBeInTheDocument();
  });

  it("has a single 'Rozpocznij' button that opens the auth page", async () => {
    setup();

    expect(screen.queryByRole("button", { name: "Zaloguj się" })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole("button", { name: /Rozpocznij/ }));

    expect(
      screen.getByRole("heading", { name: "Dołącz do TeamON" }),
    ).toBeInTheDocument();
  });
});
