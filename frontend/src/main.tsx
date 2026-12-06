import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { BrowserRouter } from "react-router";
import App from "./App";
import { AppProvider } from "./context/AppContext";
import { MockAuthProvider } from "./context/MockAuthProvider";
import "./styles/global.css";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AppProvider>
      <MockAuthProvider>
        <BrowserRouter>
          <App />
        </BrowserRouter>
      </MockAuthProvider>
    </AppProvider>
  </StrictMode>
);