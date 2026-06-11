import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { ApiError, request } from "@/lib/api";
import { tokenStore } from "@/lib/token";

function jsonResponse(status: number, body: unknown) {
  return {
    status,
    ok: status >= 200 && status < 300,
    json: async () => body,
  } as Response;
}

describe("api client", () => {
  beforeEach(() => {
    tokenStore.clear();
    tokenStore.setOnUnauthorized(() => {});
  });

  afterEach(async () => {
    vi.restoreAllMocks();
    // Let the in-flight refresh guard reset (it clears on the next tick).
    await new Promise((r) => setTimeout(r, 0));
  });

  it("attaches the bearer token and unwraps the envelope", async () => {
    tokenStore.set("tok-123");
    const fetchMock = vi.fn(async (_url: string, init: RequestInit) => {
      void init;
      return jsonResponse(200, { data: { hello: "world" }, error: null });
    });
    vi.stubGlobal("fetch", fetchMock);

    const res = await request<{ hello: string }>("/api/v1/thing");

    expect(res.data).toEqual({ hello: "world" });
    const headers = fetchMock.mock.calls[0][1].headers as Headers;
    expect(headers.get("Authorization")).toBe("Bearer tok-123");
  });

  it("refreshes the token once on 401 and retries the request", async () => {
    tokenStore.set("old-token");

    const fetchMock = vi.fn(async (url: string) => {
      if (url.endsWith("/api/v1/auth/refresh")) {
        return jsonResponse(200, {
          data: { access_token: "new-token" },
          error: null,
        });
      }
      // First protected call: 401; after refresh: 200.
      if (tokenStore.get() === "new-token") {
        return jsonResponse(200, { data: { ok: true }, error: null });
      }
      return jsonResponse(401, { data: null, error: { code: "UNAUTHORIZED", message: "expired" } });
    });
    vi.stubGlobal("fetch", fetchMock);

    const res = await request<{ ok: boolean }>("/api/v1/protected");

    expect(res.data).toEqual({ ok: true });
    expect(tokenStore.get()).toBe("new-token");
    // original 401 + refresh + retry
    expect(fetchMock).toHaveBeenCalledTimes(3);
  });

  it("throws ApiError and signals logout when refresh fails", async () => {
    tokenStore.set("old-token");
    const onUnauthorized = vi.fn();
    tokenStore.setOnUnauthorized(onUnauthorized);

    const fetchMock = vi.fn(async (url: string) => {
      if (url.endsWith("/api/v1/auth/refresh")) {
        return jsonResponse(401, { data: null, error: { code: "X", message: "no" } });
      }
      return jsonResponse(401, { data: null, error: { code: "UNAUTHORIZED", message: "expired" } });
    });
    vi.stubGlobal("fetch", fetchMock);

    await expect(request("/api/v1/protected")).rejects.toBeInstanceOf(ApiError);
    expect(onUnauthorized).toHaveBeenCalledOnce();
    expect(tokenStore.get()).toBeNull();
  });

  it("throws a typed ApiError carrying the server error code", async () => {
    const fetchMock = vi.fn(async () =>
      jsonResponse(422, {
        data: null,
        error: { code: "VALIDATION_ERROR", message: "name is required" },
      }),
    );
    vi.stubGlobal("fetch", fetchMock);

    try {
      await request("/api/v1/thing", { method: "POST", body: {} });
      throw new Error("expected throw");
    } catch (err) {
      expect(err).toBeInstanceOf(ApiError);
      expect((err as ApiError).status).toBe(422);
      expect((err as ApiError).code).toBe("VALIDATION_ERROR");
    }
  });
});
