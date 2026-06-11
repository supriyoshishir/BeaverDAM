"use client";

import * as React from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import {
  CheckCircle2,
  FileText,
  HardDrive,
  Image as ImageIcon,
  Images,
  Upload,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import { Skeleton } from "@/components/ui/skeleton";
import { api } from "@/lib/api";
import { mapAsset } from "@/lib/mappers";
import { formatBytes, formatRelativeTime } from "@/lib/format";
import { useUser } from "@/lib/auth";
import type { Asset } from "@/types";

function useRecentAssets() {
  return useQuery({
    queryKey: ["assets", "recent"],
    queryFn: async () => {
      const res = await api.list<Record<string, unknown>>(
        "/api/v1/assets?limit=50&sort_by=created_at&sort_order=desc",
      );
      return { assets: res.items.map(mapAsset), hasMore: res.hasMore };
    },
  });
}

function usePendingApprovals() {
  return useQuery({
    queryKey: ["workflows", "inbox"],
    queryFn: async () => {
      const data = await api.get<Record<string, unknown>[]>(
        "/api/v1/workflows/inbox",
      );
      return data?.length ?? 0;
    },
  });
}

export default function DashboardPage() {
  const user = useUser();
  const recent = useRecentAssets();
  const approvals = usePendingApprovals();

  const totalAssets = recent.data?.assets.length ?? 0;
  const recentFive = recent.data?.assets.slice(0, 5) ?? [];

  return (
    <div className="mx-auto max-w-6xl p-6">
      <div className="mb-6 flex items-center justify-between">
        <div>
          <h1 className="font-heading text-2xl font-semibold tracking-tight">
            Dashboard
          </h1>
          <p className="text-sm text-muted-foreground">
            {user ? `Welcome back, ${user.displayName}.` : " "}
          </p>
        </div>
        <Link href="/assets">
          <Button>
            <Upload className="size-4" />
            Upload
          </Button>
        </Link>
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <StatCard
          title="Total assets"
          icon={<Images className="size-4 text-muted-foreground" />}
          loading={recent.isLoading}
        >
          <div className="text-2xl font-semibold">
            {totalAssets}
            {recent.data?.hasMore && (
              <span className="text-base font-normal text-muted-foreground">+</span>
            )}
          </div>
          <p className="text-xs text-muted-foreground">in this workspace</p>
        </StatCard>

        <StatCard
          title="Storage used"
          icon={<HardDrive className="size-4 text-muted-foreground" />}
        >
          {/* No usage endpoint yet — show a neutral placeholder. */}
          <Progress value={0} className="mt-1" />
          <p className="mt-2 text-xs text-muted-foreground">
            Usage metrics coming soon
          </p>
        </StatCard>

        <StatCard
          title="Pending approvals"
          icon={<CheckCircle2 className="size-4 text-muted-foreground" />}
          loading={approvals.isLoading}
        >
          <div className="text-2xl font-semibold">{approvals.data ?? 0}</div>
          <p className="text-xs text-muted-foreground">
            <Link href="/workflows" className="hover:text-foreground hover:underline">
              awaiting your review
            </Link>
          </p>
        </StatCard>
      </div>

      <Card className="mt-4">
        <CardHeader>
          <CardTitle>Recent uploads</CardTitle>
          <CardDescription>The latest assets added to your workspace.</CardDescription>
        </CardHeader>
        <CardContent>
          {recent.isLoading ? (
            <div className="flex flex-col gap-3">
              {Array.from({ length: 5 }).map((_, i) => (
                <div key={i} className="flex items-center gap-3">
                  <Skeleton className="size-10 rounded-md" />
                  <div className="flex flex-1 flex-col gap-1.5">
                    <Skeleton className="h-3.5 w-1/3" />
                    <Skeleton className="h-3 w-1/5" />
                  </div>
                </div>
              ))}
            </div>
          ) : recentFive.length === 0 ? (
            <div className="flex flex-col items-center gap-2 py-10 text-center">
              <div className="flex size-10 items-center justify-center rounded-full bg-muted">
                <ImageIcon className="size-5 text-muted-foreground" />
              </div>
              <p className="text-sm text-muted-foreground">No assets yet.</p>
              <Link href="/assets">
                <Button variant="outline" size="sm">
                  <Upload className="size-3.5" />
                  Upload your first asset
                </Button>
              </Link>
            </div>
          ) : (
            <ul className="flex flex-col divide-y divide-border">
              {recentFive.map((asset) => (
                <RecentRow key={asset.id} asset={asset} />
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

function StatCard({
  title,
  icon,
  loading,
  children,
}: {
  title: string;
  icon: React.ReactNode;
  loading?: boolean;
  children: React.ReactNode;
}) {
  return (
    <Card>
      <CardHeader className="flex-row items-center justify-between gap-2 pb-2">
        <CardTitle className="text-sm text-muted-foreground">{title}</CardTitle>
        {icon}
      </CardHeader>
      <CardContent>
        {loading ? <Skeleton className="h-8 w-16" /> : children}
      </CardContent>
    </Card>
  );
}

function RecentRow({ asset }: { asset: Asset }) {
  const isImage = asset.mimeType.startsWith("image/");
  const thumb = asset.thumbnailUrls?.small ?? asset.thumbnailUrls?.medium;
  return (
    <li className="flex items-center gap-3 py-2.5 first:pt-0 last:pb-0">
      <div className="flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-md bg-muted">
        {thumb ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img src={thumb} alt="" className="size-full object-cover" />
        ) : isImage ? (
          <ImageIcon className="size-4 text-muted-foreground" />
        ) : (
          <FileText className="size-4 text-muted-foreground" />
        )}
      </div>
      <div className="min-w-0 flex-1">
        <p className="truncate text-sm font-medium">{asset.filename}</p>
        <p className="text-xs text-muted-foreground">
          {formatBytes(asset.fileSizeBytes)} · {formatRelativeTime(asset.createdAt)}
        </p>
      </div>
    </li>
  );
}
