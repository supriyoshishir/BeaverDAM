"use client";

import { ArrowUpDown, LayoutGrid, List, SlidersHorizontal } from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { cn } from "@/lib/utils";
import { SORT_LABELS, type SortOption } from "@/lib/asset-filters";
import type { ViewMode } from "@/lib/store/view";

export function AssetToolbar({
  view,
  onViewChange,
  sort,
  onSortChange,
  onToggleFilters,
  activeFilterCount,
  count,
  hasMore,
}: {
  view: ViewMode;
  onViewChange: (v: ViewMode) => void;
  sort: SortOption;
  onSortChange: (s: SortOption) => void;
  onToggleFilters: () => void;
  activeFilterCount: number;
  count: number;
  hasMore: boolean;
}) {
  return (
    <div className="flex flex-wrap items-center gap-2">
      <p className="mr-auto text-sm text-muted-foreground">
        Showing {count}
        {hasMore ? "+" : ""} {count === 1 ? "asset" : "assets"}
      </p>

      <Button variant="outline" size="sm" onClick={onToggleFilters}>
        <SlidersHorizontal className="size-4" />
        Filters
        {activeFilterCount > 0 && (
          <span className="ml-1 rounded bg-primary px-1.5 text-[10px] font-semibold text-primary-foreground">
            {activeFilterCount}
          </span>
        )}
      </Button>

      <DropdownMenu>
        <DropdownMenuTrigger>
          <span className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-background px-2.5 text-sm hover:bg-muted">
            <ArrowUpDown className="size-4" />
            {SORT_LABELS[sort]}
          </span>
        </DropdownMenuTrigger>
        <DropdownMenuContent>
          {(Object.keys(SORT_LABELS) as SortOption[]).map((opt) => (
            <DropdownMenuItem key={opt} onSelect={() => onSortChange(opt)}>
              {SORT_LABELS[opt]}
            </DropdownMenuItem>
          ))}
        </DropdownMenuContent>
      </DropdownMenu>

      <div className="flex items-center rounded-lg border border-border p-0.5">
        <button
          onClick={() => onViewChange("grid")}
          aria-label="Grid view"
          aria-pressed={view === "grid"}
          className={cn(
            "rounded-md p-1.5 transition-colors",
            view === "grid"
              ? "bg-muted text-foreground"
              : "text-muted-foreground hover:text-foreground",
          )}
        >
          <LayoutGrid className="size-4" />
        </button>
        <button
          onClick={() => onViewChange("list")}
          aria-label="List view"
          aria-pressed={view === "list"}
          className={cn(
            "rounded-md p-1.5 transition-colors",
            view === "list"
              ? "bg-muted text-foreground"
              : "text-muted-foreground hover:text-foreground",
          )}
        >
          <List className="size-4" />
        </button>
      </div>
    </div>
  );
}
