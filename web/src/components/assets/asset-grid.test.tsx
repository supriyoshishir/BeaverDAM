import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";

import { AssetGrid, AssetGridSkeleton } from "@/components/assets/asset-grid";
import type { Asset } from "@/types";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
}));

function makeAsset(id: string, filename: string): Asset {
  return {
    id,
    tenantId: "t",
    uploadedBy: "u",
    filename,
    originalFilename: filename,
    mimeType: "image/png",
    fileSizeBytes: 1234,
    blobPath: "b",
    status: "clean",
    currentVersion: 1,
    width: 800,
    height: 600,
    durationSeconds: null,
    checksum: null,
    createdAt: "2026-01-15T00:00:00Z",
    updatedAt: "2026-01-15T00:00:00Z",
    aiTags: ["nature"],
    metadata: {},
  };
}

const noop = () => {};

describe("AssetGrid", () => {
  it("renders skeleton placeholders while loading", () => {
    const { container } = render(<AssetGridSkeleton count={6} />);
    const skeletons = container.querySelectorAll('[data-slot="skeleton"]');
    expect(skeletons.length).toBe(6);
  });

  it("renders an asset card per asset on success", () => {
    render(
      <AssetGrid
        assets={[makeAsset("1", "alpha.png"), makeAsset("2", "beta.png")]}
        selected={new Set()}
        onToggleSelect={noop}
        onDownload={noop}
        onAddToCollection={noop}
        onDelete={noop}
      />,
    );
    expect(screen.getByText("alpha.png")).toBeInTheDocument();
    expect(screen.getByText("beta.png")).toBeInTheDocument();
  });
});
