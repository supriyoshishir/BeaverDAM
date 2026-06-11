import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from "vitest";
import { render, screen, fireEvent, act } from "@testing-library/react";

import { GlobalSearch } from "@/components/layout/global-search";
import { useAssetSearch } from "@/hooks/use-search";
import { useCollections } from "@/hooks/use-collections";

vi.mock("next/navigation", () => ({ useRouter: () => ({ push: vi.fn() }) }));
vi.mock("@/hooks/use-search", () => ({ useAssetSearch: vi.fn() }));
vi.mock("@/hooks/use-collections", () => ({ useCollections: vi.fn() }));

const asArr = (assets: { id: string; filename: string; mimeType: string }[]) => ({
  data: { assets, total: assets.length },
  isFetching: false,
});

describe("GlobalSearch", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    (useCollections as unknown as Mock).mockReturnValue({ data: [] });
  });
  afterEach(() => {
    vi.runOnlyPendingTimers();
    vi.useRealTimers();
    vi.clearAllMocks();
  });

  it("debounces input and shows results", () => {
    (useAssetSearch as unknown as Mock).mockReturnValue(
      asArr([{ id: "a1", filename: "sunset.png", mimeType: "image/png" }]),
    );

    render(<GlobalSearch />);
    const input = screen.getByPlaceholderText(/search/i);
    fireEvent.focus(input);
    fireEvent.change(input, { target: { value: "sun" } });

    // Before the debounce elapses the (mocked) hook was called with the
    // debounced term ""; advance past 300ms to apply "sun".
    act(() => {
      vi.advanceTimersByTime(300);
    });

    expect(screen.getByText("sunset.png")).toBeInTheDocument();
  });

  it("shows an empty state when nothing matches", () => {
    (useAssetSearch as unknown as Mock).mockReturnValue(asArr([]));

    render(<GlobalSearch />);
    const input = screen.getByPlaceholderText(/search/i);
    fireEvent.focus(input);
    fireEvent.change(input, { target: { value: "zzz" } });
    act(() => {
      vi.advanceTimersByTime(300);
    });

    expect(screen.getByText(/No results for/i)).toBeInTheDocument();
  });
});
