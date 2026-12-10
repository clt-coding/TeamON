import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import App from "./App";
import { jsonResponse, mockFetch } from "./lib/api/testUtils";
import { renderWithProviders } from "./test/renderWithProviders";
import { SignIn } from "./test/SignIn";
import { testProfile } from "./test/session";

afterEach(() => vi.unstubAllGlobals());

describe("App routing", () => {
  it("navigates from the landing page to the auth page on 'Rozpocznij'", async () => {
    renderWithProviders(<App />);

    await userEvent.click(screen.getByRole("button", { name: /Rozpocznij/ }));

    expect(
      screen.getByRole("heading", { name: "Dołącz do TeamON" }),
    ).toBeInTheDocument();
  });

  it("sends a signed-out visitor from the topbar chip to sign in", async () => {
    renderWithProviders(<App />, { initialEntries: ["/dashboard"] });
    await userEvent.click(screen.getByRole("link", { name: "Mój profil: Nyxie" }));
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
    renderWithProviders(<App />, { initialEntries: ["/dashboard"] });
    await userEvent.click(screen.getByRole("button", { name: /Zdjęcie profilowe Vexon/ }));
    await userEvent.click(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Zobacz profil" }),
    );
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Vexon");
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
    renderWithProviders(<App />, { initialEntries: ["/dashboard"] });
    expect(screen.getByRole("heading", { name: "Czego szukasz?" })).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "EN" }));

    expect(screen.getByRole("heading", { name: "What are you looking for?" })).toBeInTheDocument();
    expect(screen.queryByRole("heading", { name: "Czego szukasz?" })).not.toBeInTheDocument();
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Find your team.");
    expect(screen.getByRole("button", { name: "Clear filters" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Collapse filters" })).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Choose language" })).toBeInTheDocument();
    expect(screen.getByRole("link", { name: "My profile: Nyxie" })).toBeInTheDocument();
    expect(screen.getByPlaceholderText("Search player...")).toBeInTheDocument();
  });

  it("shows the listing modal in English", async () => {
    renderWithProviders(<App />, { initialEntries: ["/dashboard"] });
    await userEvent.click(screen.getByRole("button", { name: "EN" }));
    await userEvent.click(screen.getByRole("button", { name: /Profile photo of Vexon/ }));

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
    renderWithProviders(<App />, { initialEntries: ["/dashboard"] });
    expect(document.documentElement.dataset.theme).toBe("dark");

    await userEvent.click(screen.getByRole("button", { name: "Jasny motyw" }));
    expect(document.documentElement.dataset.theme).toBe("light");

    // Navigate to a profile page and verify theme persists across routes
    await userEvent.click(screen.getByRole("button", { name: /Zdjęcie profilowe Vexon/ }));
    await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Zobacz profil" }));
    expect(screen.getByRole("heading", { level: 1 })).toHaveTextContent("Vexon");
    expect(document.documentElement.dataset.theme).toBe("light");

    await userEvent.click(screen.getByRole("button", { name: "Ciemny motyw" }));
    expect(document.documentElement.dataset.theme).toBe("dark");
  });
});
