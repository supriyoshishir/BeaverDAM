import { describe, expect, it } from "vitest";

import {
  ALL_PERMISSION_CODES,
  SYSTEM_ROLE_PERMISSIONS,
} from "@/lib/rbac-catalog";

describe("RBAC catalog", () => {
  it("owner has every permission", () => {
    expect(SYSTEM_ROLE_PERMISSIONS.owner.length).toBe(ALL_PERMISSION_CODES.length);
  });

  it("admin has everything except billing", () => {
    expect(SYSTEM_ROLE_PERMISSIONS.admin).not.toContain("tenant:billing");
    expect(SYSTEM_ROLE_PERMISSIONS.admin).toContain("user:manage");
    expect(SYSTEM_ROLE_PERMISSIONS.admin.length).toBe(
      ALL_PERMISSION_CODES.length - 1,
    );
  });

  it("viewer is read-only", () => {
    expect(SYSTEM_ROLE_PERMISSIONS.viewer).toContain("asset:view");
    expect(SYSTEM_ROLE_PERMISSIONS.viewer).not.toContain("asset:upload");
    expect(SYSTEM_ROLE_PERMISSIONS.viewer).not.toContain("asset:delete");
  });

  it("external_viewer is the most restricted", () => {
    expect(SYSTEM_ROLE_PERMISSIONS.external_viewer).toEqual([
      "asset:view",
      "collection:view",
    ]);
  });
});
