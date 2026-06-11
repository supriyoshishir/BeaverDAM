import * as React from "react";
import { beforeEach, describe, expect, it, vi, type Mock } from "vitest";
import { render, screen } from "@testing-library/react";

import AnalyticsPage from "@/app/(internal)/analytics/page";
import { useAuthStore } from "@/lib/auth";
import * as analytics from "@/hooks/use-analytics";

// Stub recharts so charts render without ResizeObserver/layout in jsdom.
// (Explicit named exports — a Proxy that returns a component for every key,
// including internal symbols like `$$typeof`, breaks ESM/React interop.)
vi.mock("recharts", () => {
  const C = ({ children }: { children?: React.ReactNode }) => <div>{children}</div>;
  return {
    ResponsiveContainer: C,
    LineChart: C,
    Line: C,
    AreaChart: C,
    Area: C,
    PieChart: C,
    Pie: C,
    Cell: C,
    BarChart: C,
    Bar: C,
    XAxis: C,
    YAxis: C,
    Tooltip: C,
    CartesianGrid: C,
    Legend: C,
  };
});

vi.mock("@/hooks/use-analytics", () => ({
  useAnalyticsOverview: vi.fn(),
  useUploadsSeries: vi.fn(),
  useStorageSeries: vi.fn(),
  useAssetTypes: vi.fn(),
  useTopAssets: vi.fn(),
  useUserActivity: vi.fn(),
}));

const loaded = <T,>(data: T) => ({ data, isLoading: false, isFetching: false });

describe("AnalyticsPage", () => {
  beforeEach(() => {
    // Grant the required permission.
    useAuthStore.setState({
      status: "authenticated",
      permissions: ["analytics:view"],
      role: "owner",
      user: { id: "u", email: "e", displayName: "e", avatarUrl: null },
      tenant: { id: "t", name: "T", slug: "", plan: "" },
      availableTenants: [],
      accessToken: "x",
    });

    (analytics.useAnalyticsOverview as Mock).mockReturnValue(
      loaded({
        total_assets: 142,
        total_storage_bytes: 5_000_000,
        total_collections: 8,
        total_users: 5,
        total_downloads_30d: 37,
        total_uploads_30d: 20,
      }),
    );
    (analytics.useUploadsSeries as Mock).mockReturnValue(
      loaded({ points: [{ date: "2026-01-01", count: 3 }] }),
    );
    (analytics.useStorageSeries as Mock).mockReturnValue(
      loaded({ points: [{ date: "2026-01-01", bytes: 1000 }] }),
    );
    (analytics.useAssetTypes as Mock).mockReturnValue(
      loaded({ types: [{ type: "image", count: 100 }] }),
    );
    (analytics.useTopAssets as Mock).mockReturnValue(
      loaded({ assets: [{ asset_id: "a1", filename: "hero.png", mime_type: "image/png", downloads: 12 }] }),
    );
    (analytics.useUserActivity as Mock).mockReturnValue(
      loaded({ users: [{ user_id: "user-1", uploads: 4, downloads: 2 }] }),
    );
  });

  it("renders stat cards and chart sections with mock data", () => {
    render(<AnalyticsPage />);
    expect(screen.getByText("142")).toBeInTheDocument(); // total assets
    expect(screen.getByText("Uploads over time")).toBeInTheDocument();
    expect(screen.getByText("Storage growth")).toBeInTheDocument();
    expect(screen.getByText("Most downloaded assets")).toBeInTheDocument();
    expect(screen.getByText("hero.png")).toBeInTheDocument(); // top-assets table
  });
});
