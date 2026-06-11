// In-memory access-token holder, decoupled from React and from the auth store so
// the API client can read/refresh the token without an import cycle.
//
// The access token lives only in memory (never localStorage) to limit XSS blast
// radius; durable session state is the HttpOnly refresh-token cookie.

let accessToken: string | null = null;
let onUnauthorized: () => void = () => {};

export const tokenStore = {
  get(): string | null {
    return accessToken;
  },
  set(token: string | null): void {
    accessToken = token;
  },
  clear(): void {
    accessToken = null;
  },
  /** Registered by the auth store to react to an unrecoverable 401. */
  setOnUnauthorized(fn: () => void): void {
    onUnauthorized = fn;
  },
  notifyUnauthorized(): void {
    onUnauthorized();
  },
};
