"use client";

import Link from "next/link";
import { FolderOpen, Globe, Lock } from "lucide-react";

import { Badge } from "@/components/ui/badge";
import type { Collection } from "@/types";

export function CollectionCard({ collection }: { collection: Collection }) {
  return (
    <Link
      href={`/collections/${collection.id}`}
      className="group flex flex-col overflow-hidden rounded-xl border border-border bg-card transition-shadow hover:shadow-md"
    >
      <div className="relative flex aspect-video items-center justify-center bg-muted">
        {collection.coverUrl ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={collection.coverUrl}
            alt={collection.name}
            className="size-full object-cover"
          />
        ) : (
          <FolderOpen className="size-8 text-muted-foreground/50" />
        )}
        <div className="absolute right-2 top-2">
          {collection.isPublic ? (
            <Badge variant="success">
              <Globe className="size-3" /> Public
            </Badge>
          ) : (
            <Badge variant="secondary">
              <Lock className="size-3" /> Private
            </Badge>
          )}
        </div>
      </div>
      <div className="flex flex-col gap-0.5 p-3">
        <span className="truncate text-sm font-medium">{collection.name}</span>
        <span className="text-xs text-muted-foreground">
          {collection.assetCount ?? 0}{" "}
          {(collection.assetCount ?? 0) === 1 ? "asset" : "assets"}
        </span>
      </div>
    </Link>
  );
}
