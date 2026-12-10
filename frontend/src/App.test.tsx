import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import App from "./App";
import { jsonResponse, mockFetch } from "./lib/api/testUtils";
import { renderWithProviders } from "./test/renderWithProviders";
import { SignIn } from "./test/SignIn";
import { mockApi, testListing, testProfile } from "./test/session";

const zoria = { ...testProfile, userId: "u2", username: "zoria" };

/** Signed in, with one dashboard listing by zoria. */
async function renderSignedInDashboard() {
  mockApi({
    "GET /api/v1/listings": () =>
      jsonResponse(200, { listings: [{ ...testListing, author: zoria }], nextCursor: null }),
    "GET /api/v1/players/zoria": () => jsonResponse(200, { profile: zoria }),
  });
  renderWithProviders(<App />, { initialEntries: ["/dashboard"], restoreSession: true });
  await screen.findByText(testListing.title);
}

afterEach(() => vi.unstubAllGlobals());

describe("App routing", () => {
  it("navigates from the landing page to the auth page on 'Rozpocznij'", async () => {
    renderWithProviders(<App />);

    await userEvent.click(screen.getByRole("button", { name: /Rozpocznij/ }));

    expect(
      screen.getByRole("heading", { name: "Dołącz do TeamON" }),
    ).toBeInTheDocument();
  });

  it("sends a signed-out visitor from the topbar to sign in", async () => {
    renderWithProviders(<App />, { initialEntries: ["/dashboard"] });
    await userEvent.click(screen.getByRole("link", { name: "Zaloguj się" }));
    expect(screen.getByRole("heading", { name: "Dołącz do TeamON" })).toBeInTheDocument();
  });

  it("opens the signed-in player's own profile from the topbar chip", async () => {
    mockFetch(jsonResponse(200, { profile: testProfile }));
    renderWithProviders(
      <>
        <SignIn />
        <App />
      </>,
      { initialEntries: ["/dashboard"] },
    );
    await userEvent.click(await screen.findByRole("link", { name: "Mój profil: kasia_top" }));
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

  it("returns to the landing page from the logo", async () => {
    renderWithProviders(<App />, { initialEntries: ["/dashboard"] });
    await userEvent.click(screen.getByRole("link", { name: "TeamON — strona główna" }));
    expect(screen.getByRole("button", { name: /Rozpocznij/ })).toBeInTheDocument();
  });

  it("shows 404 for unknown URLs", () => {
    renderWithProviders(<App />, { initialEntries: ["/does-not-exist"] });
    expect(screen.getByRole("heading", { name: "Nie znaleziono strony" })).toBeInTheDocument();
  });
});

describe("App language switch", () => {
  it("switches the dashboard text and aria-labels to English", async () => {
    await renderSignedInDashboard();
    expect(screen.getByRole("heading", { name: "Czego szukasz?" })).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "EN" }));

    expect(screen.getByRole("heading", { name: "What are you looking for?" })).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "Czego szukasz?" })).not.toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Find your team.");
    expect(screen.getByRole("button", { name: "Clear filters" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Collapse filters" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Choose language" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "My profile: kasia_top" })).toBeInTheDocument();
    expect(screen.getByPlaceholderText("Search player...")).toBeInTheDocument();
  });

  it("shows the listing modal in English", async () => {
    await renderSignedInDashboard();
    await userEvent.click(screen.getByRole("button", { name: "EN" }));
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
  it("toggles between dark and light theme across pages", async () => {
    await renderSignedInDashboard();
    expect(document.documentElement.dataset.theme).toBe("dark");

    await userEvent.click(screen.getByRole("button", { name: "Jasny motyw" }));
    expect(document.documentElement.dataset.theme).toBe("light");

    // Navigate to a profile page and verify theme persists across routes
    await userEvent.click(screen.getByRole("button", { name: /Zdjęcie profilowe zoria/ }));
    await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Zobacz profil" }));
    expect(await screen.findByRole("heading", { level: 1 })).toHaveTextContent("zoria");
    expect(document.documentElement.dataset.theme).toBe("light");

    await userEvent.click(screen.getByRole("button", { name: "Ciemny motyw" }));
    expect(document.documentElement.dataset.theme).toBe("dark");
  });
});
