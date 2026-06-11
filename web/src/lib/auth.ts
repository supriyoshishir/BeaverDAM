"use client";

import { create } from "zustand";

import { api, request } from "@/lib/api";
import { decodeJwt } from "@/lib/jwt";
import { tokenStore } from "@/lib/token";
import type {
  AuthTokenResponse,
  Permission,
  Tenant,
  TenantClaim,
  User,
} from "@/types";

export type AuthStatus = "loading" | "authenticated" | "unauthenticated";

interface AuthState {
  status: AuthStatus;
  user: User | null;
  tenant: Tenant | null;
  availableTenants: TenantClaim[];
  permissions: string[];
  role: string;
  accessToken: string | null;

  bootstrap: () => Promise<void>;
  login: (email: string, password: string) => Promise<void>;
  register: (
    email: string,
    password: string,
    displayName: string,
    tenantName: string,
  ) => Promise<void>;
  logout: () => Promise<void>;
  switchTenant: (tenantId: string) => Promise<void>;
  hasPermission: (perm: string) => boolean;
}

const cleared = {
  status: "unauthenticated" as AuthStatus,
  user: null,
  tenant: null,
  availableTenants: [] as TenantClaim[],
  permissions: [] as string[],
  role: "",
  accessToken: null,
};

export const useAuthStore = create<AuthState>((set, get) => {
  /** Build the in-memory session from a freshly issued access token. */
  function applyToken(token: string): boolean {
    const claims = decodeJwt(token);
    if (!claims) return false;

    tokenStore.set(token);

    const user: User = {
      id: claims.uid,
      email: claims.email,
      // The JWT carries no display name/avatar yet; fall back to the email.
      displayName: claims.email,
      avatarUrl: null,
    };

    const match = claims.tenants?.find((t) => t.id === claims.tid);
    const tenant: Tenant = {
      id: claims.tid,
      name: match?.name ?? "",
      slug: "",
      plan: "",
    };

    set({
      status: "authenticated",
      user,
      tenant,
      availableTenants: claims.tenants ?? [],
      permissions: claims.perms ?? [],
      role: claims.rname ?? "",
      accessToken: token,
    });
    return true;
  }

  function clearSession() {
    tokenStore.clear();
    set(cleared);
  }

  // React to an unrecoverable 401 surfaced by the API client.
  tokenStore.setOnUnauthorized(() => {
    set(cleared);
  });

  return {
    ...cleared,
    status: "loading",

    async bootstrap() {
      // Try to mint an access token from the HttpOnly refresh cookie.
      try {
        const res = await request<AuthTokenResponse>("/api/v1/auth/refresh", {
          method: "POST",
          retryOnUnauthorized: false,
        });
        if (res.data?.access_token && applyToken(res.data.access_token)) return;
        clearSession();
      } catch {
        clearSession();
      }
    },

    async login(email, password) {
      const data = await api.post<AuthTokenResponse>("/api/v1/auth/login", {
        email,
        password,
      });
      if (!applyToken(data.access_token)) {
        throw new Error("received an invalid session token");
      }
    },

    async register(email, password, displayName, tenantName) {
      const data = await api.post<AuthTokenResponse>("/api/v1/auth/register", {
        email,
        password,
        display_name: displayName,
        tenant_name: tenantName,
      });
      if (!applyToken(data.access_token)) {
        throw new Error("received an invalid session token");
      }
    },

    async logout() {
      try {
        await api.post("/api/v1/auth/logout");
      } catch {
        // best-effort; clear locally regardless
      }
      clearSession();
    },

    async switchTenant(tenantId) {
      const data = await api.post<AuthTokenResponse>(
        "/api/v1/auth/switch-tenant",
        { tenant_id: tenantId },
      );
      applyToken(data.access_token);
    },

    hasPermission(perm) {
      return get().permissions.includes(perm);
    },
  };
});

// ── Selector hooks ─────────────────────────────────────────────────────────────

export const useUser = () => useAuthStore((s) => s.user);
export const useTenant = () => useAuthStore((s) => s.tenant);
export const useAvailableTenants = () => useAuthStore((s) => s.availableTenants);
export const useRole = () => useAuthStore((s) => s.role);
export const useAuthStatus = () => useAuthStore((s) => s.status);
export const usePermissions = () => useAuthStore((s) => s.permissions);

/** Reactive permission check usable in components. */
export function useHasPermission(perm: string): boolean {
  return useAuthStore((s) => s.permissions.includes(perm));
}

// Exported for tests.
export const _internal = { cleared };
export type { Permission };
