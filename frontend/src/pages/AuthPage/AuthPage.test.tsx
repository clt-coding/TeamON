import { act, fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import * as api from "../../lib/api";
import { ApiError, type AuthResponse, type User } from "../../lib/api";
import { ROUTES } from "../../routes";
import { renderWithProviders } from "../../test/renderWithProviders";
import { AuthPage } from "./AuthPage";

vi.mock("../../lib/api", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../../lib/api")>();
  return {
    ...actual,
    startEmailAuth: vi.fn(),
    verifyEmailCode: vi.fn(),
    loginWithPassword: vi.fn(),
    register: vi.fn(),
    refresh: vi.fn(),
    logout: vi.fn(),
  };
});

const EMAIL = "nyxie@example.com";

function user(overrides: Partial<User> = {}): User {
  return {
    id: "u1",
    email: EMAIL,
    username: "Nyxie",
    role: "PLAYER",
    emailVerified: true,
    registrationComplete: true,
    createdAt: "2026-12-01T00:00:00Z",
    ...overrides,
  };
}

function authResponse(overrides: Partial<User> = {}): AuthResponse {
  return {
    accessToken: "token",
    accessTokenExpiresAt: "2026-12-09T12:00:00Z",
    user: user(overrides),
  };
}

const newUser = { username: null, registrationComplete: false };

function setup(options: Parameters<typeof userEvent.setup>[0] = {}) {
  renderWithProviders(
    <Routes>
      <Route path={ROUTES.auth} element={<AuthPage />} />
      <Route path={ROUTES.dashboard} element={<h1>Dashboard reached</h1>} />
    </Routes>,
    { initialEntries: [ROUTES.auth] },
  );
  return userEvent.setup(options);
}

async function submitEmail(u: ReturnType<typeof userEvent.setup>) {
  await u.type(screen.getByLabelText("Adres email"), EMAIL);
  await u.click(screen.getByRole("button", { name: "Wyślij kod →" }));
}

async function submitCode(u: ReturnType<typeof userEvent.setup>, code = "123456") {
  await u.type(await screen.findByLabelText("Kod z emaila"), code);
  await u.click(screen.getByRole("button", { name: "Potwierdź →" }));
}

beforeEach(() => {
  vi.mocked(api.startEmailAuth).mockResolvedValue(undefined);
});

afterEach(() => {
  vi.clearAllMocks();
  vi.useRealTimers();
});

describe("AuthPage — email step", () => {
  it("blocks an empty or malformed email", async () => {
    const u = setup();

    await u.click(screen.getByRole("button", { name: "Wyślij kod →" }));
    expect(screen.getByText("Email jest wymagany")).toBeInTheDocument();

    await u.type(screen.getByLabelText("Adres email"), "nyxie@");
    await u.click(screen.getByRole("button", { name: "Wyślij kod →" }));
    expect(screen.getByText("Podaj poprawny adres email")).toBeInTheDocument();
    expect(screen.getByLabelText("Adres email")).toHaveAttribute("aria-invalid", "true");
    expect(api.startEmailAuth).not.toHaveBeenCalled();
  });

  it("sends a code and shows the code step", async () => {
    const u = setup();

    await submitEmail(u);

    expect(api.startEmailAuth).toHaveBeenCalledWith(EMAIL, "PL");
    expect(await screen.findByLabelText("Kod z emaila")).toBeInTheDocument();
    expect(screen.getByText(EMAIL)).toBeInTheDocument();
  });

  it("shows the API error when the email can't be sent", async () => {
    vi.mocked(api.startEmailAuth).mockRejectedValueOnce(new ApiError(502, "email_not_sent", "x"));
    const u = setup();

    await submitEmail(u);

    expect(await screen.findByText("Nie udało się wysłać emaila. Spróbuj ponownie.")).toBeInTheDocument();
    expect(screen.queryByLabelText("Kod z emaila")).not.toBeInTheDocument();
  });
});

describe("AuthPage — code step", () => {
  it("signs in an existing user and goes to the dashboard", async () => {
    vi.mocked(api.verifyEmailCode).mockResolvedValueOnce(authResponse());
    const u = setup();

    await submitEmail(u);
    await submitCode(u);

    expect(api.verifyEmailCode).toHaveBeenCalledWith(EMAIL, "123456");
    expect(await screen.findByRole("heading", { name: "Dashboard reached" })).toBeInTheDocument();
  });

  it("sends a new user to the profile step", async () => {
    vi.mocked(api.verifyEmailCode).mockResolvedValueOnce(authResponse(newUser));
    const u = setup();

    await submitEmail(u);
    await submitCode(u);

    expect(await screen.findByRole("heading", { name: "Uzupełnij profil" })).toBeInTheDocument();
    expect(screen.getByLabelText("Nazwa użytkownika")).toBeInTheDocument();
  });

  it.each([
    ["invalid_code", "Nieprawidłowy lub wygasły kod"],
    ["too_many_attempts", "Za dużo prób. Wyślij nowy kod."],
    ["rate_limited", "Za dużo prób. Odczekaj chwilę i spróbuj ponownie."],
    ["network_error", "Brak połączenia z serwerem. Spróbuj ponownie."],
  ])("shows a message for %s", async (code, message) => {
    vi.mocked(api.verifyEmailCode).mockRejectedValueOnce(new ApiError(400, code, "x"));
    const u = setup();

    await submitEmail(u);
    await submitCode(u);

    expect(await screen.findByText(message)).toBeInTheDocument();
  });

  it("checks the code format before calling the API", async () => {
    const u = setup();

    await submitEmail(u);
    await submitCode(u, "123");

    expect(screen.getByText("Kod ma 6 cyfr")).toBeInTheDocument();
    expect(api.verifyEmailCode).not.toHaveBeenCalled();
  });

  it("lets the user change the email", async () => {
    const u = setup();

    await submitEmail(u);
    await u.click(await screen.findByRole("button", { name: "Zmień email" }));

    expect(screen.getByLabelText("Adres email")).toHaveValue(EMAIL);
  });

  it("enables resending only after the cooldown", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const u = setup({ advanceTimers: vi.advanceTimersByTime });
    await submitEmail(u);
    await screen.findByLabelText("Kod z emaila");

    expect(screen.getByRole("button", { name: "Wyślij ponownie za 60 s" })).toBeDisabled();

    for (let i = 0; i < 60; i++) {
      await act(async () => {
        vi.advanceTimersByTime(1000);
      });
    }
    const resend = screen.getByRole("button", { name: "Wyślij kod ponownie" });
    expect(resend).toBeEnabled();

    await act(async () => {
      fireEvent.click(resend);
    });
    expect(api.startEmailAuth).toHaveBeenCalledTimes(2);
    expect(screen.getByRole("button", { name: "Wyślij ponownie za 60 s" })).toBeDisabled();
  });
});

describe("AuthPage — password sign-in", () => {
  async function openPassword(u: ReturnType<typeof userEvent.setup>) {
    await u.click(screen.getByRole("button", { name: "Zaloguj się hasłem" }));
    await u.type(screen.getByLabelText("Adres email"), EMAIL);
    await u.type(screen.getByLabelText("Hasło"), "password123");
    await u.click(screen.getByRole("button", { name: "Zaloguj się →" }));
  }

  it("signs in with a password", async () => {
    vi.mocked(api.loginWithPassword).mockResolvedValueOnce(authResponse());
    const u = setup();

    await openPassword(u);

    expect(api.loginWithPassword).toHaveBeenCalledWith(EMAIL, "password123");
    expect(await screen.findByRole("heading", { name: "Dashboard reached" })).toBeInTheDocument();
    expect(api.startEmailAuth).not.toHaveBeenCalled();
  });

  it.each([
    ["invalid_credentials", "Nieprawidłowy email lub hasło"],
    ["account_locked", "Za dużo błędnych haseł. Zaloguj się kodem z emaila albo spróbuj za 15 minut."],
  ])("shows a message for %s", async (code, message) => {
    vi.mocked(api.loginWithPassword).mockRejectedValueOnce(new ApiError(401, code, "x"));
    const u = setup();

    await openPassword(u);

    expect(await screen.findByText(message)).toBeInTheDocument();
  });

  it("goes back to the code sign-in", async () => {
    const u = setup();

    await u.click(screen.getByRole("button", { name: "Zaloguj się hasłem" }));
    await u.click(screen.getByRole("button", { name: "Zaloguj się kodem z emaila" }));

    expect(screen.getByRole("button", { name: "Wyślij kod →" })).toBeInTheDocument();
  });
});

describe("AuthPage — profile step", () => {
  async function openProfile() {
    vi.mocked(api.verifyEmailCode).mockResolvedValueOnce(authResponse(newUser));
    const u = setup();
    await submitEmail(u);
    await submitCode(u);
    await screen.findByLabelText("Nazwa użytkownika");
    return u;
  }

  async function fillProfile(u: ReturnType<typeof userEvent.setup>) {
    await u.type(screen.getByLabelText("Nazwa użytkownika"), "Nyxie");
    await u.type(screen.getByLabelText("Hasło"), "password123");
    await u.type(screen.getByLabelText("Powtórz hasło"), "password123");
    await u.type(screen.getByLabelText("Discord tag"), "nyxie");
    await u.type(screen.getByLabelText("Wiek"), "20");
    await u.click(screen.getByLabelText("Kraj"));
    await u.type(screen.getByLabelText("Szukaj kraju..."), "pols");
    await u.click(screen.getByRole("button", { name: "Polska" }));
    await u.click(screen.getByLabelText("Języki, którymi się posługujesz"));
    await u.type(screen.getByLabelText("Szukaj języka..."), "pol");
    await u.click(screen.getByRole("checkbox", { name: /polski/i }));
    await u.keyboard("{Escape}");
  }

  it("shows inline errors and doesn't submit an empty form", async () => {
    const u = await openProfile();

    await u.click(screen.getByRole("button", { name: "Utwórz konto →" }));

    expect(screen.getByText("Nazwa użytkownika jest wymagana")).toBeInTheDocument();
    expect(screen.getByText("Hasło jest wymagane")).toBeInTheDocument();
    expect(screen.getByText("Discord tag jest wymagany")).toBeInTheDocument();
    expect(screen.getByText("Wybierz przynajmniej jeden język")).toBeInTheDocument();
    expect(screen.getByLabelText("Nazwa użytkownika")).toHaveAccessibleDescription(
      expect.stringContaining("Nazwa użytkownika jest wymagana"),
    );
    expect(api.register).not.toHaveBeenCalled();
  });

  it("registers, saves the profile and goes to the dashboard", async () => {
    vi.mocked(api.register).mockResolvedValueOnce(authResponse());
    const u = await openProfile();

    await fillProfile(u);
    await u.click(screen.getByRole("button", { name: "Utwórz konto →" }));

    expect(api.register).toHaveBeenCalledWith({
      username: "Nyxie",
      password: "password123",
      passwordConfirm: "password123",
    });
    expect(await screen.findByRole("heading", { name: "Dashboard reached" })).toBeInTheDocument();
    expect(JSON.parse(localStorage.getItem("teamon.profile.u1") ?? "null")).toEqual({
      discordTag: "nyxie",
      age: 20,
      country: "PL",
      languages: ["PL"],
    });
  });

  it("shows a taken username under the username field", async () => {
    vi.mocked(api.register).mockRejectedValueOnce(new ApiError(409, "username_taken", "x"));
    const u = await openProfile();

    await fillProfile(u);
    await u.click(screen.getByRole("button", { name: "Utwórz konto →" }));

    expect(await screen.findByText("Ta nazwa jest już zajęta")).toBeInTheDocument();
    expect(screen.getByLabelText("Nazwa użytkownika")).toHaveAttribute("aria-invalid", "true");
  });
});

describe("AuthPage — links and accessibility", () => {
  it("is one page for sign-in and sign-up", () => {
    setup();

    expect(screen.getByRole("heading", { name: "Dołącz do TeamON" })).toBeInTheDocument();
    expect(
      screen.getByText("Jeśli masz już konto, kod Cię zaloguje. Jeśli nie, założy nowe."),
    ).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Zaloguj się hasłem" })).toBeInTheDocument();
  });

  it("labels every input of the profile step", async () => {
    vi.mocked(api.verifyEmailCode).mockResolvedValueOnce(authResponse(newUser));
    const u = setup();
    await submitEmail(u);
    await submitCode(u);
    await screen.findByLabelText("Nazwa użytkownika");

    const controls = document.querySelectorAll("input, select");
    expect(controls.length).toBeGreaterThan(0);
    controls.forEach((control) => expect(control).toHaveAccessibleName());
  });

  it("can be filled using only the keyboard", async () => {
    vi.mocked(api.startEmailAuth).mockResolvedValueOnce(undefined);
    const u = setup();

    await u.tab(); // back link
    await u.tab();
    expect(screen.getByLabelText("Adres email")).toHaveFocus();
    await u.keyboard(`${EMAIL}{Enter}`);

    expect(api.startEmailAuth).toHaveBeenCalledWith(EMAIL, "PL");
  });

  it("shows English text when the language is EN", () => {
    renderWithProviders(<AuthPage />, { language: "EN" });
    expect(screen.getByRole("heading", { name: "Join TeamON" })).toBeInTheDocument();
    expect(screen.getByLabelText("Email address")).toBeInTheDocument();
  });
});
