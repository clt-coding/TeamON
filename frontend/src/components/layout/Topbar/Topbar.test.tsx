import { fireEvent, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { jsonResponse, mockFetch } from "../../../lib/api/testUtils";
import { renderWithProviders } from "../../../test/renderWithProviders";
import { mockApi, testProfile } from "../../../test/session";
import { SignIn } from "../../../test/SignIn";
import { Topbar } from "./Topbar";

afterEach(() => vi.unstubAllGlobals());

function renderSignedIn(language?: "EN") {
  const fetch = mockApi({
    "GET /api/v1/me/profile": () => jsonResponse(200, { profile: testProfile }),
    "POST /api/v1/auth/logout": () => jsonResponse(204),
  });
  renderWithProviders(
    <>
      <SignIn />
      <Topbar />
      <Routes>
        <Route path="/" element={<p>Home route</p>} />
        <Route path="/profile/me" element={<p>My profile route</p>} />
        <Route path="/settings" element={<p>Settings route</p>} />
      </Routes>
    </>,
    { language },
  );
  return fetch;
}

async function openMenu() {
  const trigger = await screen.findByRole("button", { name: "Menu profilu: kasia_top" });
  await userEvent.click(trigger);
  return trigger;
}

describe("Topbar", () => {
  it("shows the League of Legends game tab", () => {
    renderWithProviders(<Topbar />);
    expect(
      screen.getByRole("button", { name: /League of Legends/ }),
    ).toBeInTheDocument();
  });

  it("shows only the profile picture with a status dot while signed in", async () => {
    renderSignedIn();
    const trigger = await screen.findByRole("button", { name: "Menu profilu: kasia_top" });
    expect(trigger).toHaveAttribute("aria-haspopup", "menu");
    expect(trigger).toHaveAttribute("aria-expanded", "false");
    expect(trigger.querySelector("img")).toBeInTheDocument();
    expect(trigger.querySelector('[title="Dostępny"]')).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Wyloguj" })).not.toBeInTheDocument();
    expect(screen.queryByText("kasia_top")).not.toBeInTheDocument();
    expect(screen.queryByRole("group", { name: /język/i })).not.toBeInTheDocument();
    expect(screen.queryByRole("group", { name: /motyw/i })).not.toBeInTheDocument();
  });

  it("opens a menu with Profil, Ustawienia and Wyloguj in that order", async () => {
    renderSignedIn();
    const trigger = await openMenu();
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    const items = screen.getAllByRole("menuitem").map((item) => item.textContent);
    expect(items).toEqual(["Profil", "Ustawienia", "Wyloguj"]);
    expect(screen.getAllByRole("menuitem")[0]).toHaveFocus();
  });

  it("goes to my profile from the menu and closes it", async () => {
    renderSignedIn();
    await openMenu();
    await userEvent.click(screen.getByRole("menuitem", { name: "Profil" }));
    expect(screen.getByText("My profile route")).toBeInTheDocument();
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
  });

  it("goes to settings from the menu", async () => {
    renderSignedIn();
    await openMenu();
    await userEvent.click(screen.getByRole("menuitem", { name: "Ustawienia" }));
    expect(screen.getByText("Settings route")).toBeInTheDocument();
  });

  it("signs out from the menu and goes home", async () => {
    const fetch = renderSignedIn();
    await openMenu();
    await userEvent.click(screen.getByRole("menuitem", { name: "Wyloguj" }));
    expect(await screen.findByRole("link", { name: "Zaloguj się" })).toBeInTheDocument();
    expect(screen.getByText("Home route")).toBeInTheDocument();
    expect(
      fetch.mock.calls.some(([url]) => String(url).endsWith("/api/v1/auth/logout")),
    ).toBe(true);
  });

  it("closes on Escape and returns focus to the picture", async () => {
    renderSignedIn();
    const trigger = await openMenu();
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
    expect(trigger).toHaveFocus();
  });

  it("closes on a click outside", async () => {
    renderSignedIn();
    await openMenu();
    fireEvent.mouseDown(document.body);
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
  });

  it("moves between items with the arrow keys", async () => {
    renderSignedIn();
    await openMenu();
    const [profile, settings, logout] = screen.getAllByRole("menuitem");
    await userEvent.keyboard("{ArrowDown}");
    expect(settings).toHaveFocus();
    await userEvent.keyboard("{ArrowDown}");
    expect(logout).toHaveFocus();
    await userEvent.keyboard("{ArrowDown}");
    expect(profile).toHaveFocus();
    await userEvent.keyboard("{ArrowUp}");
    expect(logout).toHaveFocus();
    await userEvent.keyboard("{Home}");
    expect(profile).toHaveFocus();
    await userEvent.keyboard("{Enter}");
    expect(screen.getByText("My profile route")).toBeInTheDocument();
  });

  it("offers signing in instead of the profile menu while signed out", () => {
    renderWithProviders(<Topbar />);
    expect(screen.getByRole("link", { name: "Zaloguj się" })).toHaveAttribute("href", "/auth");
    expect(screen.queryByRole("button", { name: /Menu profilu/ })).not.toBeInTheDocument();
  });

  it("opens the new listing form", async () => {
    mockFetch();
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

  it("puts the new listing button before the profile menu", async () => {
    renderSignedIn("EN");
    const trigger = await screen.findByRole("button", { name: "Profile menu: kasia_top" });
    const button = screen.getByRole("button", { name: "New listing" });
    expect(button.compareDocumentPosition(trigger) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });
});
