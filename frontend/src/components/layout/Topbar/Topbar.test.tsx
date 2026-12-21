import { fireEvent, screen, within } from "@testing-library/react";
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
    "PUT /api/v1/me/status": (init) => {
      const { status } = JSON.parse(String(init.body));
      return jsonResponse(200, { status, presenceStatus: status });
    },
  });
  renderWithProviders(
    <>
      <SignIn />
      <Topbar />
      <Routes>
        <Route path="/" element={<p>Home route</p>} />
        <Route path="/get-started" element={<p>Landing route</p>} />
        <Route path="/profile/me" element={<p>My profile route</p>} />
        <Route path="/settings" element={<p>Settings route</p>} />
      </Routes>
    </>,
    { language },
  );
  return fetch;
}

/** The statuses saved through the API. */
const savedStatuses = (fetch: ReturnType<typeof mockApi>) =>
  fetch.mock.calls
    .filter(([url]) => String(url).endsWith("/api/v1/me/status"))
    .map(([, init]) => JSON.parse(String(init?.body)).status);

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
    expect(trigger.querySelector('[title="Dostępny"] [data-status="online"]')).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Wyloguj" })).not.toBeInTheDocument();
    expect(screen.queryByText("kasia_top")).not.toBeInTheDocument();
    expect(screen.queryByRole("group", { name: /język/i })).not.toBeInTheDocument();
    expect(screen.queryByRole("group", { name: /motyw/i })).not.toBeInTheDocument();
  });

  it("opens a menu with status, Profil, Ustawienia and Wyloguj, each with an icon", async () => {
    renderSignedIn();
    const trigger = await openMenu();
    expect(trigger).toHaveAttribute("aria-expanded", "true");
    const items = screen.getAllByRole("menuitem");
    expect(items.map((item) => item.getAttribute("aria-label") ?? item.textContent)).toEqual([
      "Zmień status: Dostępny",
      "Profil",
      "Ustawienia",
      "Wyloguj",
    ]);
    expect(items[0].querySelector('[data-status="online"]')).toBeInTheDocument();
    expect(items[1].querySelector('[data-icon="user"]')).toBeInTheDocument();
    expect(items[2].querySelector('[data-icon="settings"]')).toBeInTheDocument();
    expect(items[3].querySelector('[data-icon="logout"]')).toBeInTheDocument();
    expect(items[0]).toHaveFocus();
  });

  it("opens the status sub-menu with the four statuses", async () => {
    renderSignedIn();
    await openMenu();
    await userEvent.click(screen.getByRole("menuitem", { name: "Zmień status: Dostępny" }));
    const submenu = screen.getByRole("menu", { name: "Status" });
    const options = within(submenu).getAllByRole("menuitemradio");
    expect(options.map((option) => option.textContent)).toEqual([
      "Dostępny",
      "Zaraz wracam",
      "Nie przeszkadzaćNie będziesz otrzymywać powiadomień",
      "NiewidocznyTwój status będzie widniał jako offline",
    ]);
    expect(options[0]).toHaveAttribute("aria-checked", "true");
    expect(options[0]).toHaveFocus();
    expect(within(submenu).getByRole("separator")).toBeInTheDocument();
  });

  it("changes the status right away and saves it", async () => {
    const fetch = renderSignedIn();
    const trigger = await openMenu();
    await userEvent.click(screen.getByRole("menuitem", { name: /Zmień status/ }));
    await userEvent.click(screen.getByRole("menuitemradio", { name: /Nie przeszkadzać/ }));

    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
    expect(trigger.querySelector('[data-status="dnd"]')).toBeInTheDocument();
    expect(trigger.querySelector('[title="Nie przeszkadzać"]')).toBeInTheDocument();
    expect(savedStatuses(fetch)).toEqual(["DND"]);

    await userEvent.click(trigger);
    expect(screen.getByRole("menuitem", { name: "Zmień status: Nie przeszkadzać" })).toBeInTheDocument();
  });

  it("opens the status sub-menu on hover", async () => {
    renderSignedIn();
    await openMenu();
    const statusItem = screen.getByRole("menuitem", { name: /Zmień status/ });
    await userEvent.hover(statusItem);
    expect(screen.getByRole("menu", { name: "Status" })).toBeInTheDocument();
    expect(statusItem).toHaveAttribute("aria-expanded", "true");
    await userEvent.unhover(statusItem);
    expect(screen.queryByRole("menu", { name: "Status" })).not.toBeInTheDocument();
  });

  it("works the status sub-menu with the keyboard", async () => {
    const fetch = renderSignedIn();
    await openMenu();
    const statusItem = screen.getByRole("menuitem", { name: /Zmień status/ });
    expect(statusItem).toHaveFocus();

    await userEvent.keyboard("{ArrowRight}");
    const options = screen.getAllByRole("menuitemradio");
    expect(options[0]).toHaveFocus();
    await userEvent.keyboard("{ArrowDown}");
    expect(options[1]).toHaveFocus();

    await userEvent.keyboard("{ArrowLeft}");
    expect(screen.queryByRole("menu", { name: "Status" })).not.toBeInTheDocument();
    expect(statusItem).toHaveFocus();

    await userEvent.keyboard("{ArrowRight}{ArrowDown}{Enter}");
    expect(screen.queryByRole("menu")).not.toBeInTheDocument();
    expect(savedStatuses(fetch)).toEqual(["AWAY"]);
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

  it("signs out from the menu and goes to the landing page", async () => {
    const fetch = renderSignedIn();
    await openMenu();
    await userEvent.click(screen.getByRole("menuitem", { name: "Wyloguj" }));
    expect(await screen.findByRole("link", { name: "Zaloguj się" })).toBeInTheDocument();
    expect(screen.getByText("Landing route")).toBeInTheDocument();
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
    const [status, profile, settings, logout] = screen.getAllByRole("menuitem");
    await userEvent.keyboard("{ArrowDown}");
    expect(profile).toHaveFocus();
    await userEvent.keyboard("{ArrowDown}");
    expect(settings).toHaveFocus();
    await userEvent.keyboard("{ArrowDown}");
    expect(logout).toHaveFocus();
    await userEvent.keyboard("{ArrowDown}");
    expect(status).toHaveFocus();
    await userEvent.keyboard("{ArrowUp}");
    expect(logout).toHaveFocus();
    await userEvent.keyboard("{Home}{ArrowDown}");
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
