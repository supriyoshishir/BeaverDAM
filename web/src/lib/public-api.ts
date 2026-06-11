// Unauthenticated API client for the share-link and public-portal pages.
//
// These endpoints intentionally return 401 (password required), 410 (expired),
// and 404 (not found) as normal control flow, so we must NOT route them through
// the authenticated `api` client (which would try to refresh the session and
// bounce to /login on a 401). This is a plain fetch + envelope parser.

import { API_BASE } from "@/lib/api";
import type { ApiErrorBody } from "@/types";

export interface PublicResult<T> {
  ok: boolean;
  status: number;
  data: T | null;
  error: ApiErrorBody | null;
}

async function publicRequest<T>(
  path: string,
  init?: RequestInit,
): Promise<PublicResult<T>> {
  let res: Response;
  try {
    res = await fetch(`${API_BASE}${path}`, {
      ...init,
      headers: { "Content-Type": "application/json", ...(init?.headers ?? {}) },
    });
  } catch {
    return { ok: false, status: 0, data: null, error: { code: "NETWORK", message: "network error" } };
  }

  if (res.status === 204) return { ok: true, status: 204, data: null, error: null };

  let body: { data?: T; error?: ApiErrorBody | null } = {};
  try {
    body = await res.json();
  } catch {
    // non-JSON response
  }
  return {
    ok: res.ok,
    status: res.status,
    data: body.data ?? null,
    error: body.error ?? null,
  };
}

export const publicApi = {
  get: <T>(path: string, headers?: Record<string, string>) =>
    publicRequest<T>(path, { method: "GET", headers }),
  post: <T>(path: string, bodyObj?: unknown) =>
    publicRequest<T>(path, {
      method: "POST",
      body: bodyObj !== undefined ? JSON.stringify(bodyObj) : undefined,
    }),
};
