import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";

import { BulkActionBar } from "@/components/assets/bulk-action-bar";

const noop = () => {};

function renderBar(selectedCount: number) {
  return render(
    <BulkActionBar
      selectedCount={selectedCount}
      totalLoaded={10}
      onSelectAll={noop}
      onClear={noop}
      onDownload={noop}
      onAddToCollection={noop}
      onDelete={noop}
    />,
  );
}

describe("BulkActionBar", () => {
  it("is hidden when nothing is selected", () => {
    renderBar(0);
    expect(screen.queryByText(/selected/)).not.toBeInTheDocument();
  });

  it("appears with the count and bulk actions when items are selected", () => {
    renderBar(3);
    expect(screen.getByText("3 selected")).toBeInTheDocument();
    expect(screen.getByText("Download")).toBeInTheDocument();
    expect(screen.getByText("Add to collection")).toBeInTheDocument();
    expect(screen.getByText("Delete")).toBeInTheDocument();
  });
});
