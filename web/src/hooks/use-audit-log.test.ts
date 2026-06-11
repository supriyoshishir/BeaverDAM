import { describe, expect, it } from "vitest";

import { buildAuditQuery } from "@/hooks/use-audit-log";

describe("buildAuditQuery", () => {
  it("includes limit and omits empty filters", () => {
    const qs = new URLSearchParams(
      buildAuditQuery({ action: "", resourceType: "" }, null, 50),
    );
    expect(qs.get("limit")).toBe("50");
    expect(qs.get("action")).toBeNull();
    expect(qs.get("resource_type")).toBeNull();
    expect(qs.get("cursor")).toBeNull();
  });

  it("encodes filters and cursor for pagination", () => {
    const qs = new URLSearchParams(
      buildAuditQuery(
        { action: "asset.deleted", resourceType: "asset" },
        "CURSOR123",
        50,
      ),
    );
    expect(qs.get("action")).toBe("asset.deleted");
    expect(qs.get("resource_type")).toBe("asset");
    expect(qs.get("cursor")).toBe("CURSOR123");
  });
});
