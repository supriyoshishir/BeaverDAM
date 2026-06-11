// Minimal browser-safe JWT payload decoder (no signature verification — the
// server verifies; the client only reads claims for display/permissions).

import type { JwtClaims } from "@/types";

function base64UrlDecode(input: string): string {
  const padded = input.replace(/-/g, "+").replace(/_/g, "/");
  const pad = padded.length % 4 === 0 ? "" : "=".repeat(4 - (padded.length % 4));
  const b64 = padded + pad;
  if (typeof atob === "function") {
    // Handle UTF-8 correctly.
    const binary = atob(b64);
    const bytes = Uint8Array.from(binary, (c) => c.charCodeAt(0));
    return new TextDecoder().decode(bytes);
  }
  // Node fallback (tests/SSR).
  return Buffer.from(b64, "base64").toString("utf-8");
}

export function decodeJwt(token: string): JwtClaims | null {
  const parts = token.split(".");
  if (parts.length !== 3) return null;
  try {
    return JSON.parse(base64UrlDecode(parts[1])) as JwtClaims;
  } catch {
    return null;
  }
}

export function isExpired(claims: JwtClaims, skewSeconds = 0): boolean {
  if (!claims.exp) return false;
  return claims.exp * 1000 <= Date.now() + skewSeconds * 1000;
}
