"use client";

import * as React from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";

import { api } from "@/lib/api";
import {
  Dialog,
  DialogBody,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";

type Raw = Record<string, unknown>;
interface CollectionOption {
  id: string;
  name: string;
}

export function AddToCollectionDialog({
  open,
  onOpenChange,
  assetIds,
  onAdded,
}: {
  open: boolean;
  onOpenChange: (v: boolean) => void;
  assetIds: string[];
  onAdded?: () => void;
}) {
  const qc = useQueryClient();
  const [selected, setSelected] = React.useState<string | null>(null);

  const collections = useQuery<CollectionOption[]>({
    queryKey: ["collections", "flat"],
    enabled: open,
    queryFn: async () => {
      const data = await api.get<Raw[]>("/api/v1/collections?flat=true");
      return (data ?? []).map((c) => ({
        id: String(c.ID ?? ""),
        name: String(c.Name ?? "Untitled"),
      }));
    },
  });

  const addMutation = useMutation({
    mutationFn: (collectionId: string) =>
      api.post(`/api/v1/collections/${collectionId}/assets`, {
        asset_ids: assetIds,
        sort_order_start: 0,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["collections"] });
      onAdded?.();
      onOpenChange(false);
      setSelected(null);
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogHeader>
        <DialogTitle>Add to collection</DialogTitle>
        <DialogDescription>
          Add {assetIds.length} {assetIds.length === 1 ? "asset" : "assets"} to a
          collection.
        </DialogDescription>
      </DialogHeader>
      <DialogBody>
        {collections.isLoading ? (
          <div className="flex justify-center py-6">
            <Loader2 className="size-5 animate-spin text-muted-foreground" />
          </div>
        ) : !collections.data || collections.data.length === 0 ? (
          <p className="py-6 text-center text-sm text-muted-foreground">
            No collections yet.
          </p>
        ) : (
          <div className="flex max-h-64 flex-col gap-1 overflow-y-auto">
            {collections.data.map((c) => (
              <button
                key={c.id}
                onClick={() => setSelected(c.id)}
                className={`rounded-lg px-3 py-2 text-left text-sm transition-colors ${
                  selected === c.id
                    ? "bg-primary/10 text-primary"
                    : "hover:bg-muted"
                }`}
              >
                {c.name}
              </button>
            ))}
          </div>
        )}
      </DialogBody>
      <DialogFooter>
        <Button variant="ghost" onClick={() => onOpenChange(false)}>
          Cancel
        </Button>
        <Button
          disabled={!selected || addMutation.isPending}
          onClick={() => selected && addMutation.mutate(selected)}
        >
          {addMutation.isPending && <Loader2 className="size-4 animate-spin" />}
          Add
        </Button>
      </DialogFooter>
    </Dialog>
  );
}
