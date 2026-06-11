import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

import { useAuthStore } from "@/lib/auth";
import { tokenStore } from "@/lib/token";

// Build an unsigned JWT with the given claims (signature is irrelevant client-side).
function makeJwt(payload: Record<string, unknown>): string {
  const b64 = (o: unknown) =>
    Buffer.from(JSON.stringify(o)).toString("base64url");
  return `${b64({ alg: "HS256", typ: "JWT" })}.${b64(payload)}.sig`;
}

function jsonResponse(status: number, body: unknown) {
  return {
    status,
    ok: status >= 200 && status < 300,
    json: async () => body,
  } as Response;
}

const claims = {
  uid: "user-1",
  email: "owner@acme.com",
  tid: "tenant-1",
  rid: "role-1",
  rname: "owner",
  perms: ["asset:view", "asset:upload"],
  tenants: [{ id: "tenant-1", name: "Acme", rid: "role-1", rname: "owner" }],
  exp: Math.floor(Date.now() / 1000) + 3600,
  iat: Math.floor(Date.now() / 1000),
};

describe("auth store", () => {
  beforeEach(() => {
    tokenStore.clear();
    useAuthStore.setState({
      status: "unauthenticated",
      user: null,
      tenant: null,
      availableTenants: [],
      permissions: [],
      accessToken: null,
    });
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("login populates user, tenant, permissions and token", async () => {
    const token = makeJwt(claims);
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        jsonResponse(200, {
          data: { access_token: token, expires_in: 900, token_type: "Bearer" },
          error: null,
        }),
      ),
    );

    await useAuthStore.getState().login("owner@acme.com", "password123");

    const s = useAuthStore.getState();
    expect(s.status).toBe("authenticated");
    expect(s.user?.id).toBe("user-1");
    expect(s.user?.email).toBe("owner@acme.com");
    expect(s.tenant?.id).toBe("tenant-1");
    expect(s.tenant?.name).toBe("Acme");
    expect(s.permissions).toEqual(["asset:view", "asset:upload"]);
    expect(s.accessToken).toBe(token);
    // Token mirrored into the shared token store for the API client.
    expect(tokenStore.get()).toBe(token);
  });

  it("hasPermission reflects the granted permissions", async () => {
    const token = makeJwt(claims);
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        jsonResponse(200, { data: { access_token: token }, error: null }),
      ),
    );
    await useAuthStore.getState().login("owner@acme.com", "pw");

    expect(useAuthStore.getState().hasPermission("asset:upload")).toBe(true);
    expect(useAuthStore.getState().hasPermission("user:manage")).toBe(false);
  });

  it("logout clears the session and token", async () => {
    // Seed an authenticated state.
    const token = makeJwt(claims);
    tokenStore.set(token);
    useAuthStore.setState({
      status: "authenticated",
      accessToken: token,
      permissions: ["asset:view"],
      user: { id: "user-1", email: "x", displayName: "x", avatarUrl: null },
      tenant: { id: "tenant-1", name: "Acme", slug: "", plan: "" },
      availableTenants: [],
    });

    vi.stubGlobal("fetch", vi.fn(async () => jsonResponse(204, null)));

    await useAuthStore.getState().logout();

    const s = useAuthStore.getState();
    expect(s.status).toBe("unauthenticated");
    expect(s.user).toBeNull();
    expect(s.accessToken).toBeNull();
    expect(tokenStore.get()).toBeNull();
  });

  it("register sends snake_case fields and applies the returned token", async () => {
    const token = makeJwt(claims);
    const fetchMock = vi.fn(async (_url: string, init: RequestInit) => {
      void init;
      return jsonResponse(201, { data: { access_token: token }, error: null });
    });
    vi.stubGlobal("fetch", fetchMock);

    await useAuthStore
      .getState()
      .register("owner@acme.com", "password123", "Owner", "Acme");

    const body = JSON.parse(fetchMock.mock.calls[0][1].body as string);
    expect(body).toMatchObject({
      email: "owner@acme.com",
      password: "password123",
      display_name: "Owner",
      tenant_name: "Acme",
    });
    expect(useAuthStore.getState().status).toBe("authenticated");
  });
});
