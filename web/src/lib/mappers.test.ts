import { describe, expect, it } from "vitest";

import { mapCollection, mapWorkflowInstance } from "@/lib/mappers";

describe("mapCollection", () => {
  it("maps PascalCase domain fields + CollectionNode enrichment", () => {
    const c = mapCollection({
      ID: "col-1",
      TenantID: "t",
      ParentID: "parent-1",
      Name: "Brand",
      Description: "Brand assets",
      Slug: "brand",
      IsPublic: true,
      CreatedBy: "u",
      CreatedAt: "2026-01-01T00:00:00Z",
      UpdatedAt: "2026-01-02T00:00:00Z",
      asset_count: 12,
      cover_url: "http://x/cover.webp",
    });
    expect(c.id).toBe("col-1");
    expect(c.parentId).toBe("parent-1");
    expect(c.name).toBe("Brand");
    expect(c.isPublic).toBe(true);
    expect(c.assetCount).toBe(12);
    expect(c.coverUrl).toBe("http://x/cover.webp");
  });

  it("recursively maps children", () => {
    const c = mapCollection({
      ID: "root",
      children: [{ ID: "child", Name: "Child" }],
    });
    expect(c.children).toHaveLength(1);
    expect(c.children?.[0].id).toBe("child");
  });
});

describe("mapWorkflowInstance", () => {
  it("maps status and step", () => {
    const i = mapWorkflowInstance({
      ID: "wf-1",
      DefinitionID: "def-1",
      AssetID: "a-1",
      Status: "in_progress",
      CurrentStep: 2,
      InitiatedBy: "u",
      CreatedAt: "2026-01-01T00:00:00Z",
    });
    expect(i.status).toBe("in_progress");
    expect(i.currentStep).toBe(2);
  });
});
