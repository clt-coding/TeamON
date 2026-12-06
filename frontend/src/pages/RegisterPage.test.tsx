import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter, Route, Routes, useLocation } from "react-router";
import { MockAuthProvider } from "../context/MockAuthProvider";
import { useMockAuth } from "../context/useMockAuth";
import { ROUTES } from "../routes";
import { RegisterPage } from "./RegisterPage";

function TestDashboard() {
  const { user } = useMockAuth();

  return (
    <div>
      <h1>Dashboard reached</h1>
      <p>{user?.username}</p>
    </div>
  );
}

function TestLogin() {
  return <h1>Login reached</h1>;
}

function TestApp() {
  const location = useLocation();

  return (
    <>
      <Routes>
        <Route path={ROUTES.register} element={<RegisterPage />} />
        <Route path={ROUTES.dashboard} element={<TestDashboard />} />
        <Route path={ROUTES.login} element={<TestLogin />} />
      </Routes>
      <span data-testid="current-path">{location.pathname}</span>
    </>
  );
}

function renderRegistration() {
  return render(
    <MockAuthProvider>
      <MemoryRouter initialEntries={[ROUTES.register]}>
        <TestApp />
      </MemoryRouter>
    </MockAuthProvider>
  );
}

describe("RegisterPage", () => {
  it("shows errors when submitting an empty form", async () => {
    const user = userEvent.setup();

    renderRegistration();

    await user.click(
      screen.getByRole("button", { name: /utwórz konto/i })
    );

    expect(screen.getByText("Email jest wymagany")).toBeTruthy();
    expect(screen.getByText("Hasło jest wymagane")).toBeTruthy();
    expect(
      screen.getByText("Nazwa użytkownika jest wymagana")
    ).toBeTruthy();
  });

  it("registers a valid user and navigates to dashboard", async () => {
    const user = userEvent.setup();

    renderRegistration();

    await user.type(
      screen.getByLabelText(/adres email/i),
      "player@example.com"
    );

    await user.type(
      screen.getByLabelText(/^hasło$/i),
      "password123"
    );

    await user.type(
      screen.getByLabelText(/powtórz hasło/i),
      "password123"
    );

    await user.type(
      screen.getByLabelText(/nazwa użytkownika/i),
      "Player123"
    );

    await user.type(
      screen.getByLabelText(/discord tag/i),
      "player123"
    );

    await user.type(
      screen.getByLabelText(/wiek/i),
      "21"
    );

    await user.type(
      screen.getByLabelText(/^kraj$/i),
      "Poland"
    );

    await user.type(
      screen.getByLabelText(/języki/i),
      "Polish, English"
    );

    await user.selectOptions(
      screen.getByLabelText(/główna pozycja/i),
      "Mid"
    );

    await user.click(
      screen.getByRole("button", { name: /utwórz konto/i })
    );

    expect(screen.getByText("Dashboard reached")).toBeTruthy();
    expect(screen.getByText("Player123")).toBeTruthy();
    expect(screen.getByTestId("current-path").textContent).toBe(
      ROUTES.dashboard
    );
  });

  it("navigates to login using the login link", async () => {
    const user = userEvent.setup();

    renderRegistration();

    await user.click(
      screen.getByRole("link", { name: /zaloguj się/i })
    );

    expect(screen.getByText("Login reached")).toBeTruthy();
    expect(screen.getByTestId("current-path").textContent).toBe(
      ROUTES.login
    );
  });
});