import { describe, expect, it } from "vitest";

import {
  applyClientFilters,
  activeFilterCount,
  buildAssetQuery,
  DEFAULT_FILTERS,
  type AssetFilters,
} from "@/lib/asset-filters";
import type { Asset } from "@/types";

function makeAsset(over: Partial<Asset>): Asset {
  return {
    id: "a",
    tenantId: "t",
    uploadedBy: "u",
    filename: "f",
    originalFilename: "f",
    mimeType: "image/png",
    fileSizeBytes: 1,
    blobPath: "b",
    status: "clean",
    currentVersion: 1,
    width: null,
    height: null,
    durationSeconds: null,
    checksum: null,
    createdAt: "2026-01-15T00:00:00Z",
    updatedAt: "2026-01-15T00:00:00Z",
    aiTags: [],
    metadata: {},
    ...over,
  };
}

describe("buildAssetQuery", () => {
  it("encodes sort, status, tag and collection", () => {
    const f: AssetFilters = {
      ...DEFAULT_FILTERS,
      sort: "size_largest",
      status: "clean",
      tag: "food",
      collectionId: "col-1",
    };
    const qs = new URLSearchParams(buildAssetQuery(f, null, 40));
    expect(qs.get("sort_by")).toBe("file_size_bytes");
    expect(qs.get("sort_order")).toBe("desc");
    expect(qs.get("limit")).toBe("40");
    expect(qs.get("status")).toBe("clean");
    expect(qs.get("tag")).toBe("food");
    expect(qs.get("collection_id")).toBe("col-1");
  });

  it("sends a single mime prefix only when exactly one type is selected", () => {
    const one = new URLSearchParams(
      buildAssetQuery({ ...DEFAULT_FILTERS, types: ["image"] }, null, 40),
    );
    expect(one.get("mime")).toBe("image/");

    const many = new URLSearchParams(
      buildAssetQuery({ ...DEFAULT_FILTERS, types: ["image", "video"] }, null, 40),
    );
    expect(many.get("mime")).toBeNull();
  });

  it("passes the cursor through", () => {
    const qs = new URLSearchParams(buildAssetQuery(DEFAULT_FILTERS, "CURSOR", 40));
    expect(qs.get("cursor")).toBe("CURSOR");
  });
});

describe("applyClientFilters", () => {
  const assets = [
    makeAsset({ id: "img", mimeType: "image/png", createdAt: "2026-01-10T00:00:00Z" }),
    makeAsset({ id: "vid", mimeType: "video/mp4", createdAt: "2026-02-10T00:00:00Z" }),
    makeAsset({ id: "doc", mimeType: "application/pdf", createdAt: "2026-03-10T00:00:00Z" }),
  ];

  it("narrows by the selected type set", () => {
    const out = applyClientFilters(assets, { ...DEFAULT_FILTERS, types: ["image", "video"] });
    expect(out.map((a) => a.id).sort()).toEqual(["img", "vid"]);
  });

  it("narrows by date range inclusively", () => {
    const out = applyClientFilters(assets, {
      ...DEFAULT_FILTERS,
      dateFrom: "2026-02-01",
      dateTo: "2026-02-28",
    });
    expect(out.map((a) => a.id)).toEqual(["vid"]);
  });
});

describe("activeFilterCount", () => {
  it("counts each active facet", () => {
    expect(activeFilterCount(DEFAULT_FILTERS)).toBe(0);
    expect(
      activeFilterCount({
        ...DEFAULT_FILTERS,
        types: ["image", "video"],
        tag: "x",
        status: "clean",
      }),
    ).toBe(4);
  });
});
