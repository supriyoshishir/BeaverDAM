"use client";

import * as React from "react";
import {
  Area,
  AreaChart,
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Line,
  LineChart,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { Download, HardDrive, Images, Users } from "lucide-react";

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Skeleton } from "@/components/ui/skeleton";
import { RequirePermission } from "@/components/auth/require-permission";
import { FileTypeIcon } from "@/components/assets/file-type-icon";
import { cn } from "@/lib/utils";
import { formatBytes } from "@/lib/format";
import {
  useAnalyticsOverview,
  useAssetTypes,
  useStorageSeries,
  useTopAssets,
  useUploadsSeries,
  useUserActivity,
  type Period,
} from "@/hooks/use-analytics";

const PALETTE = ["#2563eb", "#7c3aed", "#0891b2", "#ca8a04", "#dc2626"];
const PERIODS: { value: Period; label: string }[] = [
  { value: "30d", label: "30 days" },
  { value: "90d", label: "90 days" },
  { value: "1y", label: "1 year" },
];

export default function AnalyticsPage() {
  return (
    <RequirePermission perm="analytics:view">
      <AnalyticsInner />
    </RequirePermission>
  );
}

function AnalyticsInner() {
  const [period, setPeriod] = React.useState<Period>("30d");
  const overview = useAnalyticsOverview();

  return (
    <div className="mx-auto max-w-7xl p-6">
      <div className="mb-6 flex items-center justify-between">
        <h1 className="font-heading text-2xl font-semibold tracking-tight">Analytics</h1>
        <div className="flex items-center rounded-lg border border-border p-0.5">
          {PERIODS.map((p) => (
            <button
              key={p.value}
              onClick={() => setPeriod(p.value)}
              className={cn(
                "rounded-md px-3 py-1 text-sm transition-colors",
                period === p.value
                  ? "bg-muted font-medium text-foreground"
                  : "text-muted-foreground hover:text-foreground",
              )}
            >
              {p.label}
            </button>
          ))}
        </div>
      </div>

      {/* Stat cards */}
      <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <StatCard
          label="Total assets"
          icon={<Images className="size-4 text-muted-foreground" />}
          value={overview.data?.total_assets}
          loading={overview.isLoading}
        />
        <StatCard
          label="Storage used"
          icon={<HardDrive className="size-4 text-muted-foreground" />}
          value={overview.data ? formatBytes(overview.data.total_storage_bytes) : undefined}
          loading={overview.isLoading}
        />
        <StatCard
          label="Downloads (30d)"
          icon={<Download className="size-4 text-muted-foreground" />}
          value={overview.data?.total_downloads_30d}
          loading={overview.isLoading}
        />
        <StatCard
          label="Active users"
          icon={<Users className="size-4 text-muted-foreground" />}
          value={overview.data?.total_users}
          loading={overview.isLoading}
        />
      </div>

      {/* Time-series charts */}
      <div className="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-2">
        <UploadsChart period={period} />
        <StorageChart period={period} />
      </div>

      {/* Breakdown charts */}
      <div className="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-2">
        <AssetTypesChart />
        <UserActivityChart period={period} />
      </div>

      {/* Top assets */}
      <TopAssetsTable period={period} />
    </div>
  );
}

function StatCard({
  label,
  icon,
  value,
  loading,
}: {
  label: string;
  icon: React.ReactNode;
  value: number | string | undefined;
  loading: boolean;
}) {
  return (
    <Card>
      <CardHeader className="flex-row items-center justify-between gap-2 pb-2">
        <CardTitle className="text-sm text-muted-foreground">{label}</CardTitle>
        {icon}
      </CardHeader>
      <CardContent>
        {loading ? (
          <Skeleton className="h-8 w-20" />
        ) : (
          <div className="text-2xl font-semibold">{value ?? 0}</div>
        )}
      </CardContent>
    </Card>
  );
}

function ChartCard({
  title,
  loading,
  empty,
  children,
}: {
  title: string;
  loading: boolean;
  empty: boolean;
  children: React.ReactNode;
}) {
  return (
    <Card>
      <CardHeader className="pb-2">
        <CardTitle>{title}</CardTitle>
      </CardHeader>
      <CardContent>
        {loading ? (
          <Skeleton className="h-64 w-full" />
        ) : empty ? (
          <div className="flex h-64 items-center justify-center text-sm text-muted-foreground">
            No data for this period.
          </div>
        ) : (
          <div className="h-64">{children}</div>
        )}
      </CardContent>
    </Card>
  );
}

const axis = { fontSize: 11, stroke: "var(--muted-foreground)" };

function UploadsChart({ period }: { period: Period }) {
  const { data, isLoading } = useUploadsSeries(period);
  const points = data?.points ?? [];
  return (
    <ChartCard title="Uploads over time" loading={isLoading} empty={points.length === 0}>
      <ResponsiveContainer width="100%" height="100%">
        <LineChart data={points} margin={{ top: 8, right: 8, bottom: 0, left: -16 }}>
          <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" />
          <XAxis dataKey="date" tick={axis} tickLine={false} />
          <YAxis tick={axis} tickLine={false} allowDecimals={false} />
          <Tooltip />
          <Line type="monotone" dataKey="count" stroke={PALETTE[0]} strokeWidth={2} dot={false} />
        </LineChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}

function StorageChart({ period }: { period: Period }) {
  const { data, isLoading } = useStorageSeries(period);
  const points = data?.points ?? [];
  return (
    <ChartCard title="Storage growth" loading={isLoading} empty={points.length === 0}>
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={points} margin={{ top: 8, right: 8, bottom: 0, left: -8 }}>
          <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" />
          <XAxis dataKey="date" tick={axis} tickLine={false} />
          <YAxis tick={axis} tickLine={false} tickFormatter={(v) => formatBytes(Number(v))} />
          <Tooltip formatter={(v) => formatBytes(Number(v))} />
          <Area type="monotone" dataKey="bytes" stroke={PALETTE[0]} fill={PALETTE[0]} fillOpacity={0.15} />
        </AreaChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}

function AssetTypesChart() {
  const { data, isLoading } = useAssetTypes();
  const types = data?.types ?? [];
  return (
    <ChartCard title="Asset types" loading={isLoading} empty={types.length === 0}>
      <ResponsiveContainer width="100%" height="100%">
        <PieChart>
          <Pie data={types} dataKey="count" nameKey="type" innerRadius={50} outerRadius={80} paddingAngle={2}>
            {types.map((_, i) => (
              <Cell key={i} fill={PALETTE[i % PALETTE.length]} />
            ))}
          </Pie>
          <Tooltip />
        </PieChart>
      </ResponsiveContainer>
      <div className="mt-2 flex flex-wrap justify-center gap-3">
        {types.map((t, i) => (
          <span key={t.type} className="flex items-center gap-1.5 text-xs capitalize">
            <span className="size-2.5 rounded-full" style={{ backgroundColor: PALETTE[i % PALETTE.length] }} />
            {t.type} ({t.count})
          </span>
        ))}
      </div>
    </ChartCard>
  );
}

function UserActivityChart({ period }: { period: Period }) {
  const { data, isLoading } = useUserActivity(period);
  const users = (data?.users ?? []).map((u) => ({
    name: `User ${u.user_id.slice(0, 6)}`,
    uploads: u.uploads,
    downloads: u.downloads,
  }));
  return (
    <ChartCard title="Most active users" loading={isLoading} empty={users.length === 0}>
      <ResponsiveContainer width="100%" height="100%">
        <BarChart data={users} layout="vertical" margin={{ top: 4, right: 8, bottom: 0, left: 24 }}>
          <CartesianGrid strokeDasharray="3 3" stroke="var(--border)" horizontal={false} />
          <XAxis type="number" tick={axis} tickLine={false} allowDecimals={false} />
          <YAxis type="category" dataKey="name" tick={axis} tickLine={false} width={80} />
          <Tooltip />
          <Bar dataKey="uploads" fill={PALETTE[0]} radius={[0, 4, 4, 0]} />
          <Bar dataKey="downloads" fill={PALETTE[2]} radius={[0, 4, 4, 0]} />
        </BarChart>
      </ResponsiveContainer>
    </ChartCard>
  );
}

function TopAssetsTable({ period }: { period: Period }) {
  const { data, isLoading } = useTopAssets(period, 10);
  const assets = data?.assets ?? [];
  return (
    <Card className="mt-4">
      <CardHeader className="pb-2">
        <CardTitle>Most downloaded assets</CardTitle>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <div className="flex flex-col gap-2">
            {Array.from({ length: 5 }).map((_, i) => (
              <Skeleton key={i} className="h-9 w-full" />
            ))}
          </div>
        ) : assets.length === 0 ? (
          <div className="py-10 text-center text-sm text-muted-foreground">
            No download activity for this period.
          </div>
        ) : (
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b border-border text-left text-xs text-muted-foreground">
                <th className="py-2 font-medium">Asset</th>
                <th className="py-2 text-right font-medium">Downloads</th>
              </tr>
            </thead>
            <tbody>
              {assets.map((a) => (
                <tr key={a.asset_id} className="border-b border-border last:border-0">
                  <td className="py-2">
                    <div className="flex items-center gap-2">
                      <FileTypeIcon mimeType={a.mime_type} className="size-4 text-muted-foreground" />
                      <span className="truncate">{a.filename}</span>
                    </div>
                  </td>
                  <td className="py-2 text-right font-medium">{a.downloads}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </CardContent>
    </Card>
  );
}
