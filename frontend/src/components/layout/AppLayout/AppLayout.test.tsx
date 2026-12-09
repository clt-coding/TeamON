import { act, screen } from "@testing-library/react";
import { Route, Routes } from "react-router";
import type { User } from "../../../lib/api";
import { renderWithProviders } from "../../../test/renderWithProviders";
import { SignIn } from "../../../test/SignIn";
import { AppLayout } from "./AppLayout";

describe("AppLayout", () => {
  it("renders the topbar and the routed child page", () => {
    renderWithProviders(
      <Routes>
        <Route element={<AppLayout />}>
          <Route path="/child" element={<p>Child page</p>} />
        </Route>
      </Routes>,
      { initialEntries: ["/child"] },
    );
    expect(screen.getByRole("banner")).toBeInTheDocument();
    expect(screen.getByText("Child page")).toBeInTheDocument();
  });

  it("sends a user who hasn't finished signing up to the auth page", async () => {
    const user: User = {
      id: "u1",
      email: "nyxie@example.com",
      username: null,
      role: "PLAYER",
      emailVerified: true,
      registrationComplete: false,
      createdAt: "2026-12-01T00:00:00Z",
    };
    await act(async () => {
      renderWithProviders(
        <>
          <SignIn user={user} />
          <Routes>
            <Route element={<AppLayout />}>
              <Route path="/child" element={<p>Child page</p>} />
            </Route>
            <Route path="/auth" element={<p>Auth page</p>} />
          </Routes>
        </>,
        { initialEntries: ["/child"] },
      );
    });
    expect(screen.getByText("Auth page")).toBeInTheDocument();
  });
});
