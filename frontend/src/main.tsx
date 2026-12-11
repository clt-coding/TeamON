import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter } from "react-router";
import App from "./App";
import { AppProvider } from "./context/AppContext";
import { AuthProvider } from "./context/AuthContext";
import { MyProfileProvider } from "./context/MyProfileContext";
import { StatusProvider } from "./context/StatusContext";
import "./styles/global.css";

// App entry point, wraps the app in providers and renders it to the DOM
createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AppProvider>
      <AuthProvider>
        <MyProfileProvider>
          <StatusProvider>
            <BrowserRouter>
              <App />
            </BrowserRouter>
          </StatusProvider>
        </MyProfileProvider>
      </AuthProvider>
    </AppProvider>
  </StrictMode>
);