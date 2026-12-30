import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import App from "./App";
import { CookieNotice } from "./components/CookieNotice";
import "./index.css";

document.body.classList.add("arcade-home");

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
    <CookieNotice />
  </StrictMode>,
);
