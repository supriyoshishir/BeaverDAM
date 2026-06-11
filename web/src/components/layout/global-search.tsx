"use client";

import * as React from "react";
import { useRouter } from "next/navigation";
import { FolderOpen, Loader2, Search } from "lucide-react";

import { FileTypeIcon } from "@/components/assets/file-type-icon";
import { useAssetSearch } from "@/hooks/use-search";
import { useCollections } from "@/hooks/use-collections";

export function GlobalSearch() {
  const router = useRouter();
  const [q, setQ] = React.useState("");
  const [debounced, setDebounced] = React.useState("");
  const [open, setOpen] = React.useState(false);

  // 300ms debounce (setState happens in the timer callback, not synchronously).
  React.useEffect(() => {
    const t = setTimeout(() => setDebounced(q), 300);
    return () => clearTimeout(t);
  }, [q]);

  const assetSearch = useAssetSearch(debounced, 5);
  const collections = useCollections();
  const term = debounced.trim().toLowerCase();
  const matchedCollections = (collections.data ?? [])
    .filter((c) => term.length >= 1 && c.name.toLowerCase().includes(term))
    .slice(0, 5);

  const assets = assetSearch.data?.assets ?? [];
  const showPanel = open && q.trim().length >= 1;

  function goToResults() {
    const v = q.trim();
    if (v) {
      router.push(`/search?q=${encodeURIComponent(v)}`);
      setOpen(false);
    }
  }

  return (
    <div className="relative ml-1 max-w-md flex-1">
      <Search className="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
      <input
        id="global-search"
        type="search"
        value={q}
        onChange={(e) => setQ(e.target.value)}
        onFocus={() => setOpen(true)}
        onBlur={() => setTimeout(() => setOpen(false), 150)}
        onKeyDown={(e) => {
          if (e.key === "Enter") goToResults();
          if (e.key === "Escape") (e.target as HTMLInputElement).blur();
        }}
        placeholder="Search…  (press /)"
        className="h-9 w-full rounded-lg border border-input bg-muted/40 pl-8 pr-3 text-sm placeholder:text-muted-foreground focus-visible:border-ring focus-visible:bg-background focus-visible:ring-3 focus-visible:ring-ring/30 focus-visible:outline-none"
      />

      {showPanel && (
        <div className="absolute left-0 right-0 top-full z-50 mt-1 overflow-hidden rounded-lg border border-border bg-popover shadow-md">
          {assetSearch.isFetching && assets.length === 0 ? (
            <div className="flex items-center justify-center py-6">
              <Loader2 className="size-4 animate-spin text-muted-foreground" />
            </div>
          ) : assets.length === 0 && matchedCollections.length === 0 ? (
            <p className="px-3 py-6 text-center text-sm text-muted-foreground">
              No results for “{q.trim()}”.
            </p>
          ) : (
            <div className="max-h-96 overflow-y-auto p-1">
              {assets.length > 0 && (
                <Section title="Assets">
                  {assets.map((a) => (
                    <button
                      key={a.id}
                      onMouseDown={(e) => {
                        e.preventDefault();
                        router.push(`/assets/${a.id}`);
                        setOpen(false);
                      }}
                      className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-muted"
                    >
                      <FileTypeIcon mimeType={a.mimeType} className="size-4 text-muted-foreground" />
                      <span className="truncate">{a.filename}</span>
                    </button>
                  ))}
                </Section>
              )}
              {matchedCollections.length > 0 && (
                <Section title="Collections">
                  {matchedCollections.map((c) => (
                    <button
                      key={c.id}
                      onMouseDown={(e) => {
                        e.preventDefault();
                        router.push(`/collections/${c.id}`);
                        setOpen(false);
                      }}
                      className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-muted"
                    >
                      <FolderOpen className="size-4 text-muted-foreground" />
                      <span className="truncate">{c.name}</span>
                      <span className="ml-auto text-xs text-muted-foreground">
                        {c.assetCount ?? 0}
                      </span>
                    </button>
                  ))}
                </Section>
              )}
            </div>
          )}
          <button
            onMouseDown={(e) => {
              e.preventDefault();
              goToResults();
            }}
            className="block w-full border-t border-border px-3 py-2 text-center text-xs text-primary hover:bg-muted"
          >
            View all results
          </button>
        </div>
      )}
    </div>
  );
}

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="mb-1">
      <p className="px-2 py-1 text-[11px] font-semibold uppercase text-muted-foreground">
        {title}
      </p>
      {children}
    </div>
  );
}
