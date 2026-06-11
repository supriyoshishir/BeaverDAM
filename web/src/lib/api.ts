// API client: prepends the base URL, attaches the JWT, parses the
// { data, meta, error } envelope, and transparently refreshes the access token
// once on a 401 before retrying.

import type { ApiResponse, AuthTokenResponse, PaginatedResponse } from "@/types";
import { tokenStore } from "@/lib/token";

export const API_BASE =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

/** Typed error thrown for any non-OK response (after a failed refresh). */
export class ApiError extends Error {
  constructor(
    public status: number,
    public code: string,
    message: string,
    public details?: unknown,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

export interface RequestOptions {
  method?: string;
  body?: unknown;
  // When false, a 401 is returned as an error without attempting a refresh
  // (used by the refresh/login calls themselves to avoid recursion).
  retryOnUnauthorized?: boolean;
  signal?: AbortSignal;
}

// Guard so concurrent 401s share a single in-flight refresh.
let refreshInFlight: Promise<boolean> | null = null;

async function refreshAccessToken(): Promise<boolean> {
  if (!refreshInFlight) {
    refreshInFlight = (async () => {
      try {
        const res = await fetch(`${API_BASE}/api/v1/auth/refresh`, {
          method: "POST",
          credentials: "include", // send the HttpOnly refresh cookie
          headers: { "Content-Type": "application/json" },
        });
        if (!res.ok) return false;
        const json = (await res.json()) as ApiResponse<AuthTokenResponse>;
        const token = json.data?.access_token;
        if (!token) return false;
        tokenStore.set(token);
        return true;
      } catch {
        return false;
      } finally {
        // Cleared on the next tick so all awaiters observe the same result.
        setTimeout(() => {
          refreshInFlight = null;
        }, 0);
      }
    })();
  }
  return refreshInFlight;
}

async function rawFetch(path: string, opts: RequestOptions): Promise<Response> {
  const headers = new Headers();
  headers.set("Content-Type", "application/json");
  const token = tokenStore.get();
  if (token) headers.set("Authorization", `Bearer ${token}`);

  return fetch(`${API_BASE}${path}`, {
    method: opts.method ?? "GET",
    headers,
    credentials: "include",
    body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
    signal: opts.signal,
  });
}

/**
 * Low-level request returning the full parsed envelope. Throws ApiError on
 * failure. Handles a single transparent token refresh on 401.
 */
export async function request<T>(
  path: string,
  opts: RequestOptions = {},
): Promise<ApiResponse<T>> {
  const retry = opts.retryOnUnauthorized ?? true;

  let res = await rawFetch(path, opts);

  if (res.status === 401 && retry) {
    const refreshed = await refreshAccessToken();
    if (refreshed) {
      res = await rawFetch(path, opts);
    } else {
      tokenStore.clear();
      tokenStore.notifyUnauthorized();
      throw new ApiError(401, "UNAUTHORIZED", "session expired");
    }
  }

  if (res.status === 204) {
    return { data: undefined as T, error: null };
  }

  let json: ApiResponse<T>;
  try {
    json = (await res.json()) as ApiResponse<T>;
  } catch {
    if (res.ok) return { data: undefined as T, error: null };
    throw new ApiError(res.status, "PARSE_ERROR", res.statusText || "request failed");
  }

  if (!res.ok || json.error) {
    const err = json.error;
    throw new ApiError(
      res.status,
      err?.code ?? "ERROR",
      err?.message ?? res.statusText ?? "request failed",
      err?.details,
    );
  }

  return json;
}

/** Convenience wrappers that unwrap `data`. */
export const api = {
  raw: request,

  async get<T>(path: string, signal?: AbortSignal): Promise<T> {
    return (await request<T>(path, { method: "GET", signal })).data;
  },
  async post<T>(path: string, body?: unknown): Promise<T> {
    return (await request<T>(path, { method: "POST", body })).data;
  },
  async put<T>(path: string, body?: unknown): Promise<T> {
    return (await request<T>(path, { method: "PUT", body })).data;
  },
  async patch<T>(path: string, body?: unknown): Promise<T> {
    return (await request<T>(path, { method: "PATCH", body })).data;
  },
  async delete<T = void>(path: string): Promise<T> {
    return (await request<T>(path, { method: "DELETE" })).data;
  },

  /** GET a list endpoint, returning items plus pagination from `meta.page`. */
  async list<T>(path: string, signal?: AbortSignal): Promise<PaginatedResponse<T>> {
    const res = await request<T[]>(path, { method: "GET", signal });
    return {
      items: res.data ?? [],
      nextCursor: res.meta?.page?.next_cursor,
      hasMore: res.meta?.page?.has_more ?? false,
    };
  },
};
