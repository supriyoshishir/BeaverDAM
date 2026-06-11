// Asset browser filter model + query construction.
//
// Backend capability note (GET /api/v1/assets): the list handler accepts a
// single `mime` prefix, single `tag`, `status`, `collection_id`, `uploaded_by`,
// `sort_by`/`sort_order`, and cursor — but NOT a date range and not multiple
// types/tags. So we send the server-expressible subset and additionally narrow
// by file-type set and date range CLIENT-SIDE over loaded pages (both fields are
// present on every asset). Tag filtering must stay server-side (the list
// response carries no per-asset tags). Full multi-facet filtering should later
// move to GET /api/v1/search or have the list handler extended.

import type { Asset, AssetStatus } from "@/types";
import { categorize, type FileCategory } from "@/lib/file-types";

export type SortOption =
  | "date_newest"
  | "date_oldest"
  | "name_az"
  | "size_largest"
  | "size_smallest";

export const SORT_LABELS: Record<SortOption, string> = {
  date_newest: "Date (newest)",
  date_oldest: "Date (oldest)",
  name_az: "Name (A–Z)",
  size_largest: "Size (largest)",
  size_smallest: "Size (smallest)",
};

export interface AssetFilters {
  types: FileCategory[]; // images / videos / documents / audio
  tag: string | null; // single tag (server-side)
  collectionId: string | null;
  status: AssetStatus | "";
  dateFrom: string | null; // YYYY-MM-DD (client-side)
  dateTo: string | null; // YYYY-MM-DD (client-side)
  sort: SortOption;
}

export const DEFAULT_FILTERS: AssetFilters = {
  types: [],
  tag: null,
  collectionId: null,
  status: "",
  dateFrom: null,
  dateTo: null,
  sort: "date_newest",
};

const SORT_PARAMS: Record<SortOption, { sort_by: string; sort_order: string }> = {
  date_newest: { sort_by: "created_at", sort_order: "desc" },
  date_oldest: { sort_by: "created_at", sort_order: "asc" },
  name_az: { sort_by: "filename", sort_order: "asc" },
  size_largest: { sort_by: "file_size_bytes", sort_order: "desc" },
  size_smallest: { sort_by: "file_size_bytes", sort_order: "asc" },
};

const CATEGORY_MIME_PREFIX: Record<FileCategory, string> = {
  image: "image/",
  video: "video/",
  audio: "audio/",
  document: "application/",
  design: "application/",
  other: "",
};

/** Build the GET /api/v1/assets query string for the given filters + cursor. */
export function buildAssetQuery(
  filters: AssetFilters,
  cursor: string | null,
  limit: number,
): string {
  const p = new URLSearchParams();
  const sort = SORT_PARAMS[filters.sort];
  p.set("sort_by", sort.sort_by);
  p.set("sort_order", sort.sort_order);
  p.set("limit", String(limit));
  if (filters.status) p.set("status", filters.status);
  if (filters.tag) p.set("tag", filters.tag);
  if (filters.collectionId) p.set("collection_id", filters.collectionId);
  // Only send `mime` when exactly one type is selected; multi-type narrowing is
  // done client-side (the server can't express a disjunction of prefixes).
  if (filters.types.length === 1) {
    const prefix = CATEGORY_MIME_PREFIX[filters.types[0]];
    if (prefix) p.set("mime", prefix);
  }
  if (cursor) p.set("cursor", cursor);
  return p.toString();
}

/** Narrow loaded assets by the type set and date range (client-side). */
export function applyClientFilters(assets: Asset[], filters: AssetFilters): Asset[] {
  let out = assets;
  if (filters.types.length > 0) {
    out = out.filter((a) => filters.types.includes(categorize(a.mimeType)));
  }
  if (filters.dateFrom) {
    const from = new Date(filters.dateFrom).getTime();
    out = out.filter((a) => new Date(a.createdAt).getTime() >= from);
  }
  if (filters.dateTo) {
    // Inclusive end-of-day.
    const to = new Date(filters.dateTo).getTime() + 24 * 60 * 60 * 1000;
    out = out.filter((a) => new Date(a.createdAt).getTime() < to);
  }
  return out;
}

/** Count of active, user-visible filters (for the chips/badge). */
export function activeFilterCount(f: AssetFilters): number {
  let n = 0;
  if (f.types.length) n += f.types.length;
  if (f.tag) n += 1;
  if (f.collectionId) n += 1;
  if (f.status) n += 1;
  if (f.dateFrom) n += 1;
  if (f.dateTo) n += 1;
  return n;
}
