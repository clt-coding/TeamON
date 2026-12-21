import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import App from "./App";
import { jsonResponse } from "./lib/api/testUtils";
import { renderWithProviders } from "./test/renderWithProviders";
import { SignIn } from "./test/SignIn";
import { mockApi, testListing, testProfile } from "./test/session";

const zoria = { ...testProfile, userId: "u2", username: "zoria" };

/** Signed in, with one dashboard listing by zoria. */
async function renderSignedInDashboard(language?: "EN", path = "/") {
  mockApi({
    "GET /api/v1/listings": () =>
      jsonResponse(200, { listings: [{ ...testListing, author: zoria }], nextCursor: null }),
    "GET /api/v1/players/zoria": () => jsonResponse(200, { profile: zoria }),
  });
  renderWithProviders(<App />, {
    initialEntries: [path],
    restoreSession: true,
    language,
  });
  await screen.findByText(testListing.title);
}

/** Opens the profile drop-down and picks `item`. */
async function pickFromProfileMenu(item: RegExp | string) {
  await userEvent.click(await screen.findByRole("button", { name: /Menu profilu|Profile menu/ }));
  await userEvent.click(screen.getByRole("menuitem", { name: item }));
}

afterEach(() => vi.unstubAllGlobals());

describe("App routing", () => {
  it("sends a signed-out visitor from the main page to the landing page", () => {
    renderWithProviders(<App />, { initialEntries: ["/"] });
    expect(screen.getByRole("button", { name: /Rozpocznij/ })).toBeInTheDocument();
  });

  it("redirects the old /dashboard path to the main page", async () => {
    await renderSignedInDashboard(undefined, "/dashboard");
    expect(screen.getByRole("heading", { name: "Czego szukasz?" })).toBeInTheDocument();
  });

  it("navigates from the landing page to the auth page on 'Rozpocznij'", async () => {
    renderWithProviders(<App />, { initialEntries: ["/get-started"] });

    await userEvent.click(screen.getByRole("button", { name: /Rozpocznij/ }));

    expect(
      screen.getByRole("heading", { name: "Dołącz do TeamON" }),
    ).toBeInTheDocument();
  });

  it("sends a signed-out visitor from the topbar to sign in", async () => {
    renderWithProviders(<App />, { initialEntries: ["/does-not-exist"] });
    await userEvent.click(screen.getByRole("link", { name: "Zaloguj się" }));
    expect(screen.getByRole("heading", { name: "Dołącz do TeamON" })).toBeInTheDocument();
  });

  it("opens the signed-in player's own profile from the profile menu", async () => {
    mockApi();
    renderWithProviders(
      <>
        <SignIn />
        <App />
      </>,
      { initialEntries: ["/settings"] },
    );
    await pickFromProfileMenu("Profil");
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("kasia_top");
    expect(screen.getByRole("button", { name: /Edytuj profil/ })).toBeInTheDocument();
  });

  it("goes from a listing to the author's profile", async () => {
    await renderSignedInDashboard();
    await userEvent.click(screen.getByRole("button", { name: /Zdjęcie profilowe zoria/ }));
    await userEvent.click(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Zobacz profil" }),
    );
    expect(await screen.findByRole("heading", { level: 1 })).toHaveTextContent("zoria");
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("returns to the main page from the logo", async () => {
    await renderSignedInDashboard();
    await pickFromProfileMenu("Ustawienia");
    await userEvent.click(screen.getByRole("link", { name: "TeamON — strona główna" }));
    expect(await screen.findByRole("heading", { name: "Czego szukasz?" })).toBeInTheDocument();
  });

  it("shows 404 for unknown URLs", () => {
    renderWithProviders(<App />, { initialEntries: ["/does-not-exist"] });
    expect(screen.getByRole("heading", { name: "Nie znaleziono strony" })).toBeInTheDocument();
  });
});

describe("App language switch", () => {
  it("switches the app to English from the settings page", async () => {
    await renderSignedInDashboard();
    expect(screen.getByRole("heading", { name: "Czego szukasz?" })).toBeInTheDocument();

    await pickFromProfileMenu("Ustawienia");
    await userEvent.click(screen.getByRole("button", { name: "EN" }));

    expect(screen.getByRole("heading", { level: 1, name: "Settings" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Choose language" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "New listing" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Profile menu: kasia_top" })).toBeInTheDocument();
  });

  it("shows the dashboard and listing modal in English", async () => {
    await renderSignedInDashboard("EN");
    expect(screen.getByRole("heading", { name: "What are you looking for?" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Find your team.");
    expect(screen.getByRole("button", { name: "Clear filters" })).toBeInTheDocument();
    expect(screen.getByPlaceholderText("Search player...")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: /Profile photo of zoria/ }));
    const dialog = screen.getByRole("dialog", { name: "Listing details" });
    expect(within(dialog).getByRole("button", { name: "View profile" })).toBeInTheDocument();
    expect(within(dialog).getByRole("button", { name: "Close" })).toBeInTheDocument();
  });

  it("switches back to Polish", async () => {
    renderWithProviders(<App />);
    await userEvent.click(screen.getByRole("button", { name: "EN" }));
    expect(screen.getByRole("button", { name: /Get started/ })).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "PL" }));
    expect(screen.getByRole("button", { name: /Rozpocznij/ })).toBeInTheDocument();
  });
});


describe("App theme switch", () => {
  it("changes the theme on the settings page and keeps it across pages", async () => {
    await renderSignedInDashboard();
    expect(document.documentElement.dataset.theme).toBe("dark");

    await pickFromProfileMenu("Ustawienia");
    await userEvent.click(screen.getByRole("radio", { name: "Jasny" }));
    expect(document.documentElement.dataset.theme).toBe("light");

    await pickFromProfileMenu("Profil");
    expect(await screen.findByRole("heading", { level: 1 })).toHaveTextContent("kasia_top");
    expect(document.documentElement.dataset.theme).toBe("light");

    await pickFromProfileMenu("Ustawienia");
    await userEvent.click(screen.getByRole("radio", { name: "Ciemny" }));
    expect(document.documentElement.dataset.theme).toBe("dark");
  });
});
