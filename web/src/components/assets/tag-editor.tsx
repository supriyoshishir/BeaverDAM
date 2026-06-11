"use client";

import * as React from "react";
import { Plus, Sparkles, X } from "lucide-react";

import {
  useAddTags,
  useAssetTags,
  useRemoveTags,
  useTagSuggestions,
} from "@/hooks/use-asset";
import type { Asset } from "@/types";

export function TagEditor({ asset, canEdit }: { asset: Asset; canEdit: boolean }) {
  const tagsQuery = useAssetTags(asset.id, canEdit);
  const addTags = useAddTags(asset.id);
  const removeTags = useRemoveTags(asset.id);

  const [adding, setAdding] = React.useState(false);
  const [input, setInput] = React.useState("");
  const suggestions = useTagSuggestions(input);

  const manualTags = tagsQuery.data ?? [];
  // AI tags that aren't already represented as a manual tag.
  const manualNames = new Set(manualTags.map((t) => t.name.toLowerCase()));
  const aiOnly = asset.aiTags.filter((t) => !manualNames.has(t.toLowerCase()));

  function addNew(name: string) {
    const v = name.trim();
    if (!v) return;
    addTags.mutate({ newTags: [v] });
    setInput("");
    setAdding(false);
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center gap-1.5">
        {/* Manual tags */}
        {manualTags.map((tag) => (
          <span
            key={tag.id}
            className="inline-flex items-center gap-1 rounded-md bg-muted px-2 py-0.5 text-xs"
          >
            {tag.name}
            {canEdit && (
              <button
                onClick={() => removeTags.mutate([tag.id])}
                className="text-muted-foreground hover:text-foreground"
                aria-label={`Remove ${tag.name}`}
              >
                <X className="size-3" />
              </button>
            )}
          </span>
        ))}

        {/* AI tags */}
        {aiOnly.map((t) => (
          <span
            key={`ai-${t}`}
            className="inline-flex items-center gap-1 rounded-md bg-primary/10 px-2 py-0.5 text-xs text-primary"
            title="AI-generated tag"
          >
            <Sparkles className="size-3" />
            {t}
            <span className="rounded bg-primary/20 px-1 text-[9px] font-semibold uppercase">
              AI
            </span>
          </span>
        ))}

        {canEdit && !adding && (
          <button
            onClick={() => setAdding(true)}
            className="inline-flex items-center gap-0.5 rounded-md border border-dashed border-border px-2 py-0.5 text-xs text-muted-foreground hover:text-foreground"
          >
            <Plus className="size-3" /> Add
          </button>
        )}
      </div>

      {canEdit && adding && (
        <div className="relative">
          <input
            autoFocus
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") addNew(input);
              if (e.key === "Escape") {
                setAdding(false);
                setInput("");
              }
            }}
            onBlur={() => setTimeout(() => setAdding(false), 150)}
            placeholder="Type a tag and press Enter…"
            className="h-8 w-full rounded-lg border border-input bg-background px-2 text-sm focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/30 focus-visible:outline-none"
          />
          {input && suggestions.data && suggestions.data.length > 0 && (
            <div className="absolute z-10 mt-1 w-full rounded-lg border border-border bg-popover p-1 shadow-md">
              {suggestions.data.slice(0, 6).map((tag) => (
                <button
                  key={tag.id}
                  onMouseDown={(e) => {
                    e.preventDefault();
                    addTags.mutate({ tagIds: [tag.id] });
                    setInput("");
                    setAdding(false);
                  }}
                  className="flex w-full items-center justify-between rounded-md px-2 py-1 text-left text-sm hover:bg-muted"
                >
                  <span>{tag.name}</span>
                  {tag.usageCount != null && (
                    <span className="text-xs text-muted-foreground">{tag.usageCount}</span>
                  )}
                </button>
              ))}
            </div>
          )}
        </div>
      )}

      {!canEdit && asset.aiTags.length === 0 && (
        <p className="text-xs text-muted-foreground">No tags.</p>
      )}
    </div>
  );
}
