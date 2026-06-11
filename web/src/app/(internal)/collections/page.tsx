"use client";

import * as React from "react";
import { FolderPlus } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { useCollections } from "@/hooks/use-collections";
import { useHasPermission } from "@/lib/auth";
import { CollectionCard } from "@/components/collections/collection-card";
import { CreateCollectionDialog } from "@/components/collections/create-collection-dialog";

export default function CollectionsPage() {
  const { data, isLoading, isError } = useCollections();
  const canCreate = useHasPermission("collection:create");
  const [createOpen, setCreateOpen] = React.useState(false);

  // Only show top-level collections in the browser; nesting is shown inside each.
  const roots = (data ?? []).filter((c) => !c.parentId);

  return (
    <div className="mx-auto max-w-7xl p-6">
      <div className="mb-6 flex items-center justify-between">
        <div>
          <h1 className="font-heading text-2xl font-semibold tracking-tight">
            Collections
          </h1>
          <p className="text-sm text-muted-foreground">
            Organize assets into nested collections.
          </p>
        </div>
        {canCreate && (
          <Button onClick={() => setCreateOpen(true)}>
            <FolderPlus className="size-4" />
            Create collection
          </Button>
        )}
      </div>

      {isLoading ? (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
          {Array.from({ length: 8 }).map((_, i) => (
            <Skeleton key={i} className="aspect-[4/3] rounded-xl" />
          ))}
        </div>
      ) : isError ? (
        <p className="py-20 text-center text-sm text-destructive">
          Failed to load collections.
        </p>
      ) : roots.length === 0 ? (
        <div className="flex flex-col items-center gap-3 py-24 text-center">
          <p className="text-sm text-muted-foreground">No collections yet.</p>
          {canCreate && (
            <Button variant="outline" size="sm" onClick={() => setCreateOpen(true)}>
              <FolderPlus className="size-3.5" />
              Create your first collection
            </Button>
          )}
        </div>
      ) : (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
          {roots.map((c) => (
            <CollectionCard key={c.id} collection={c} />
          ))}
        </div>
      )}

      <CreateCollectionDialog open={createOpen} onOpenChange={setCreateOpen} />
    </div>
  );
}
