export declare const COOKIE_NOTICE_KEY: string;
export declare const COOKIE_NOTICE_TEXT: string;
export declare function isCookieNoticeDismissed(): boolean;
export declare function dismissCookieNotice(): void;
export declare function watchCookieNotice(onDismissed: () => void): () => void;
