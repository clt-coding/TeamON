
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { renderWithProviders } from "../../test/renderWithProviders";
import { LandingPage } from "./LandingPage";
import { LoginPage } from "../LoginPage";
import { RegisterPage } from "../RegisterPage";
import { MockAuthProvider } from "../../context/MockAuthProvider";

function setup() {
  renderWithProviders(
    <MockAuthProvider>
      <Routes>
        <Route path="/" element={<LandingPage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />
      </Routes>
    </MockAuthProvider>,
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

  it("navigates to the login page on 'Zaloguj się'", async () => {
    setup();

    await userEvent.click(screen.getByRole("button", { name: "Zaloguj się" }));

    expect(
      screen.getByRole("heading", { name: "Witaj ponownie" }),
    ).toBeInTheDocument();
  });

  it("navigates to the registration page on 'Zarejestruj się'", async () => {
    setup();

    await userEvent.click(screen.getByRole("button", { name: "Zarejestruj się" }));

    expect(
      screen.getByRole("heading", { name: "Dołącz do TeamON" }),
    ).toBeInTheDocument();
  });
});
