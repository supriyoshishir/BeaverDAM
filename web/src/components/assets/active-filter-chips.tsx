"use client";

import { X } from "lucide-react";

import type { AssetFilters } from "@/lib/asset-filters";
import { activeFilterCount } from "@/lib/asset-filters";

interface Chip {
  key: string;
  label: string;
  clear: () => void;
}

export function ActiveFilterChips({
  filters,
  onChange,
  onClearAll,
}: {
  filters: AssetFilters;
  onChange: (patch: Partial<AssetFilters>) => void;
  onClearAll: () => void;
}) {
  if (activeFilterCount(filters) === 0) return null;

  const chips: Chip[] = [];
  for (const t of filters.types) {
    chips.push({
      key: `type-${t}`,
      label: t,
      clear: () => onChange({ types: filters.types.filter((x) => x !== t) }),
    });
  }
  if (filters.tag)
    chips.push({ key: "tag", label: `tag: ${filters.tag}`, clear: () => onChange({ tag: null }) });
  if (filters.collectionId)
    chips.push({
      key: "collection",
      label: "collection",
      clear: () => onChange({ collectionId: null }),
    });
  if (filters.status)
    chips.push({
      key: "status",
      label: filters.status,
      clear: () => onChange({ status: "" }),
    });
  if (filters.dateFrom)
    chips.push({
      key: "from",
      label: `from ${filters.dateFrom}`,
      clear: () => onChange({ dateFrom: null }),
    });
  if (filters.dateTo)
    chips.push({
      key: "to",
      label: `to ${filters.dateTo}`,
      clear: () => onChange({ dateTo: null }),
    });

  return (
    <div className="flex flex-wrap items-center gap-2">
      {chips.map((c) => (
        <span
          key={c.key}
          className="inline-flex items-center gap-1 rounded-full bg-muted px-2.5 py-1 text-xs"
        >
          {c.label}
          <button
            onClick={c.clear}
            className="text-muted-foreground hover:text-foreground"
            aria-label={`Remove ${c.label} filter`}
          >
            <X className="size-3" />
          </button>
        </span>
      ))}
      <button
        onClick={onClearAll}
        className="text-xs text-primary hover:underline"
      >
        Clear all filters
      </button>
    </div>
  );
}
