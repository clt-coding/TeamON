import { Navigate, Outlet } from "react-router";
import { useAuth } from "../../../context/AuthContext";
import { ROUTES } from "../../../routes";
import { Topbar } from "../Topbar";
import styles from "./AppLayout.module.css";

/** Shell for logged-in pages: sticky topbar + routed page content. */
export function AppLayout() {
  const { user } = useAuth();

  // A verified user who hasn't finished signing up must do that first.
  if (user && !user.registrationComplete) return <Navigate to={ROUTES.auth} replace />;

  return (
    <div className={styles.shell}>
      <Topbar />
      <Outlet />
    </div>
  );
}
