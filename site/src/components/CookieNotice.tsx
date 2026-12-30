import { useEffect, useState } from "react";
import {
  COOKIE_NOTICE_TEXT,
  dismissCookieNotice,
  isCookieNoticeDismissed,
  watchCookieNotice,
} from "../../../shared/cookieNotice.js";
import "../../../shared/cookieNotice.css";

export function CookieNotice() {
  const [visible, setVisible] = useState(() => !isCookieNoticeDismissed());

  useEffect(() => watchCookieNotice(() => setVisible(false)), []);

  if (!visible) return null;
  return (
    <aside className="llmcake-cookie-notice" aria-label="Cookies and site data" data-testid="cookie-notice">
      <p>{COOKIE_NOTICE_TEXT}</p>
      <button
        type="button"
        data-testid="cookie-notice-dismiss"
        aria-label="Got it, dismiss cookies and site data notice"
        onClick={() => {
          dismissCookieNotice();
          setVisible(false);
        }}
      >
        Got it
      </button>
    </aside>
  );
}
