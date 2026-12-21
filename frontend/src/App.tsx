import { Navigate, Route, Routes } from "react-router";
import { AppLayout } from "./components/layout/AppLayout";
import { AuthPage } from "./pages/AuthPage";
import { DashboardPage } from "./pages/DashboardPage";
import { LandingPage } from "./pages/LandingPage";
import { NewListingPage } from "./pages/NewListingPage";
import { NotFoundPage } from "./pages/NotFoundPage";
import { ProfilePage } from "./pages/ProfilePage";
import { SettingsPage } from "./pages/SettingsPage";
import { ROUTES } from "./routes";

export default function App() {
  return (
    <Routes>
      <Route path={ROUTES.getStarted} element={<LandingPage />} />
      <Route path={ROUTES.auth} element={<AuthPage />} />

      <Route element={<AppLayout />}>
        <Route path={ROUTES.home} element={<DashboardPage />} />
        <Route path={ROUTES.legacyDashboard} element={<Navigate to={ROUTES.home} replace />} />
        <Route path={ROUTES.profile} element={<ProfilePage />} />
        <Route path={ROUTES.newListing} element={<NewListingPage />} />
        <Route path={ROUTES.settings} element={<SettingsPage />} />
        <Route path="*" element={<NotFoundPage />} />
      </Route>
    </Routes>
  );
}