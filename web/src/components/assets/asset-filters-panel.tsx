"use client";

import * as React from "react";
import { useQuery } from "@tanstack/react-query";

import { api } from "@/lib/api";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import type { AssetFilters } from "@/lib/asset-filters";
import type { FileCategory } from "@/lib/file-types";
import type { AssetStatus } from "@/types";

type Raw = Record<string, unknown>;

const TYPE_OPTIONS: { value: FileCategory; label: string }[] = [
  { value: "image", label: "Images" },
  { value: "video", label: "Videos" },
  { value: "document", label: "Documents" },
  { value: "audio", label: "Audio" },
];

const STATUS_OPTIONS: { value: AssetStatus | ""; label: string }[] = [
  { value: "", label: "All" },
  { value: "processing", label: "Processing" },
  { value: "clean", label: "Clean" },
  { value: "quarantined", label: "Quarantined" },
];

export function AssetFiltersPanel({
  filters,
  onChange,
}: {
  filters: AssetFilters;
  onChange: (patch: Partial<AssetFilters>) => void;
}) {
  const collections = useQuery({
    queryKey: ["collections", "flat"],
    queryFn: async () => {
      const data = await api.get<Raw[]>("/api/v1/collections?flat=true");
      return (data ?? []).map((c) => ({
        id: String(c.ID ?? ""),
        name: String(c.Name ?? "Untitled"),
      }));
    },
  });

  function toggleType(t: FileCategory) {
    const types = filters.types.includes(t)
      ? filters.types.filter((x) => x !== t)
      : [...filters.types, t];
    onChange({ types });
  }

  return (
    <div className="grid grid-cols-1 gap-5 rounded-xl border border-border bg-muted/20 p-4 sm:grid-cols-2 lg:grid-cols-4">
      {/* File type */}
      <div className="flex flex-col gap-2">
        <Label>File type</Label>
        {TYPE_OPTIONS.map((opt) => (
          <label key={opt.value} className="flex items-center gap-2 text-sm">
            <Checkbox
              checked={filters.types.includes(opt.value)}
              onCheckedChange={() => toggleType(opt.value)}
            />
            {opt.label}
          </label>
        ))}
      </div>

      {/* Tag (single, server-side) */}
      <div className="flex flex-col gap-2">
        <Label htmlFor="filter-tag">Tag</Label>
        <Input
          id="filter-tag"
          placeholder="Filter by tag…"
          value={filters.tag ?? ""}
          onChange={(e) => onChange({ tag: e.target.value || null })}
        />
        <p className="text-[11px] text-muted-foreground">One tag at a time.</p>
      </div>

      {/* Collection + Status */}
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="filter-collection">Collection</Label>
          <select
            id="filter-collection"
            value={filters.collectionId ?? ""}
            onChange={(e) => onChange({ collectionId: e.target.value || null })}
            className="h-9 rounded-lg border border-input bg-background px-2 text-sm"
          >
            <option value="">All collections</option>
            {collections.data?.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="filter-status">Status</Label>
          <select
            id="filter-status"
            value={filters.status}
            onChange={(e) =>
              onChange({ status: e.target.value as AssetStatus | "" })
            }
            className="h-9 rounded-lg border border-input bg-background px-2 text-sm"
          >
            {STATUS_OPTIONS.map((o) => (
              <option key={o.value} value={o.value}>
                {o.label}
              </option>
            ))}
          </select>
        </div>
      </div>

      {/* Date range (client-side) */}
      <div className="flex flex-col gap-4">
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="filter-from">From</Label>
          <Input
            id="filter-from"
            type="date"
            value={filters.dateFrom ?? ""}
            onChange={(e) => onChange({ dateFrom: e.target.value || null })}
          />
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="filter-to">To</Label>
          <Input
            id="filter-to"
            type="date"
            value={filters.dateTo ?? ""}
            onChange={(e) => onChange({ dateTo: e.target.value || null })}
          />
        </div>
      </div>
    </div>
  );
}
