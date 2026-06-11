"use client";

import * as React from "react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import {
  ChevronRight,
  FolderPlus,
  Globe,
  Loader2,
  Lock,
  Plus,
  Trash2,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import { useHasPermission } from "@/lib/auth";
import {
  useAddAssetsToCollection,
  useCollection,
  useCollections,
  useDeleteCollection,
  useRemoveAssetsFromCollection,
  useReorderCollectionAssets,
  useUpdateCollection,
} from "@/hooks/use-collections";
import { CollectionCard } from "@/components/collections/collection-card";
import { CollectionAssets } from "@/components/collections/collection-assets";
import { AssetPickerDialog } from "@/components/collections/asset-picker-dialog";
import { CreateCollectionDialog } from "@/components/collections/create-collection-dialog";
import { ConfirmDialog } from "@/components/assets/confirm-dialog";
import type { Collection } from "@/types";

export default function CollectionDetailPage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();

  const detail = useCollection(id);
  const allCollections = useCollections();
  const canEdit = useHasPermission("collection:edit");
  const canDelete = useHasPermission("collection:delete");

  const update = useUpdateCollection(id);
  const del = useDeleteCollection();
  const addAssets = useAddAssetsToCollection(id);
  const removeAssets = useRemoveAssetsFromCollection(id);
  const reorder = useReorderCollectionAssets(id);

  const [pickerOpen, setPickerOpen] = React.useState(false);
  const [createSubOpen, setCreateSubOpen] = React.useState(false);
  const [deleteOpen, setDeleteOpen] = React.useState(false);
  const [editingName, setEditingName] = React.useState(false);
  const [nameDraft, setNameDraft] = React.useState("");

  if (detail.isLoading) {
    return (
      <div className="flex h-[60vh] items-center justify-center">
        <Loader2 className="size-6 animate-spin text-muted-foreground" />
      </div>
    );
  }
  if (detail.isError || !detail.data) {
    return (
      <div className="p-6 text-center">
        <p className="text-sm text-destructive">Collection not found.</p>
        <Link href="/collections" className="mt-2 inline-block text-sm text-primary hover:underline">
          Back to collections
        </Link>
      </div>
    );
  }

  const { collection, assets } = detail.data;
  const all = allCollections.data ?? [];
  const children = all.filter((c) => c.parentId === id);
  const breadcrumb = buildBreadcrumb(all, collection);

  function saveName() {
    const v = nameDraft.trim();
    setEditingName(false);
    if (v && v !== collection.name) update.mutate({ name: v });
  }

  return (
    <div className="mx-auto max-w-7xl p-6">
      {/* Breadcrumb */}
      <nav className="mb-4 flex items-center gap-1 text-sm text-muted-foreground">
        <Link href="/collections" className="hover:text-foreground">
          Collections
        </Link>
        {breadcrumb.map((c) => (
          <span key={c.id} className="flex items-center gap-1">
            <ChevronRight className="size-3.5" />
            {c.id === collection.id ? (
              <span className="text-foreground">{c.name}</span>
            ) : (
              <Link href={`/collections/${c.id}`} className="hover:text-foreground">
                {c.name}
              </Link>
            )}
          </span>
        ))}
      </nav>

      {/* Header */}
      <div className="mb-6 flex items-start justify-between gap-4">
        <div className="min-w-0">
          {editingName && canEdit ? (
            <input
              autoFocus
              value={nameDraft}
              onChange={(e) => setNameDraft(e.target.value)}
              onBlur={saveName}
              onKeyDown={(e) => {
                if (e.key === "Enter") saveName();
                if (e.key === "Escape") setEditingName(false);
              }}
              className="rounded-md border border-input bg-background px-2 py-1 font-heading text-2xl font-semibold"
            />
          ) : (
            <h1
              className={canEdit ? "cursor-text font-heading text-2xl font-semibold tracking-tight" : "font-heading text-2xl font-semibold tracking-tight"}
              onClick={() => {
                if (canEdit) {
                  setNameDraft(collection.name);
                  setEditingName(true);
                }
              }}
            >
              {collection.name}
            </h1>
          )}
          {collection.description && (
            <p className="mt-1 text-sm text-muted-foreground">{collection.description}</p>
          )}
        </div>

        <div className="flex items-center gap-2">
          {canEdit && (
            <Button
              variant="outline"
              size="sm"
              onClick={() => update.mutate({ isPublic: !collection.isPublic })}
            >
              {collection.isPublic ? (
                <>
                  <Globe className="size-4" /> Public
                </>
              ) : (
                <>
                  <Lock className="size-4" /> Private
                </>
              )}
            </Button>
          )}
          {canEdit && (
            <Button variant="outline" size="sm" onClick={() => setCreateSubOpen(true)}>
              <FolderPlus className="size-4" />
              Sub-collection
            </Button>
          )}
          {canEdit && (
            <Button size="sm" onClick={() => setPickerOpen(true)}>
              <Plus className="size-4" />
              Add assets
            </Button>
          )}
          {canDelete && (
            <Button
              variant="outline"
              size="sm"
              className="text-destructive"
              onClick={() => setDeleteOpen(true)}
            >
              <Trash2 className="size-4" />
            </Button>
          )}
        </div>
      </div>

      {/* Sub-collections */}
      {children.length > 0 && (
        <div className="mb-6">
          <h2 className="mb-2 text-xs font-semibold uppercase text-muted-foreground">
            Sub-collections
          </h2>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
            {children.map((c) => (
              <CollectionCard key={c.id} collection={c} />
            ))}
          </div>
        </div>
      )}

      {/* Assets */}
      <h2 className="mb-2 text-xs font-semibold uppercase text-muted-foreground">
        Assets ({assets.length})
      </h2>
      {assets.length === 0 ? (
        <div className="flex flex-col items-center gap-3 py-16 text-center">
          <p className="text-sm text-muted-foreground">No assets in this collection.</p>
          {canEdit && (
            <Button variant="outline" size="sm" onClick={() => setPickerOpen(true)}>
              <Plus className="size-3.5" />
              Add assets
            </Button>
          )}
        </div>
      ) : (
        <CollectionAssets
          assets={assets}
          canEdit={canEdit}
          onRemove={(assetId) => removeAssets.mutate([assetId])}
          onReorder={(ids) => reorder.mutate(ids)}
        />
      )}

      <AssetPickerDialog
        open={pickerOpen}
        onOpenChange={setPickerOpen}
        excludeIds={assets.map((a) => a.id)}
        busy={addAssets.isPending}
        onConfirm={(ids) =>
          addAssets.mutate(ids, { onSuccess: () => setPickerOpen(false) })
        }
      />
      <CreateCollectionDialog
        open={createSubOpen}
        onOpenChange={setCreateSubOpen}
        defaultParentId={id}
      />
      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="Delete collection?"
        description="The collection is removed but its assets are kept."
        confirmLabel="Delete"
        destructive
        loading={del.isPending}
        onConfirm={() =>
          del.mutate(id, { onSuccess: () => router.push("/collections") })
        }
      />
    </div>
  );
}

// Walk parentId links up to the root to build a breadcrumb trail.
function buildBreadcrumb(all: Collection[], current: Collection): Collection[] {
  const byId = new Map(all.map((c) => [c.id, c]));
  const trail: Collection[] = [];
  let node: Collection | undefined = current;
  const seen = new Set<string>();
  while (node && !seen.has(node.id)) {
    seen.add(node.id);
    trail.unshift(node);
    node = node.parentId ? byId.get(node.parentId) : undefined;
  }
  return trail;
}
