"use client";

import * as React from "react";
import { Loader2 } from "lucide-react";

import {
  Dialog,
  DialogBody,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import { useCollections, useCreateCollection } from "@/hooks/use-collections";

export function CreateCollectionDialog({
  open,
  onOpenChange,
  defaultParentId = null,
}: {
  open: boolean;
  onOpenChange: (v: boolean) => void;
  defaultParentId?: string | null;
}) {
  const collections = useCollections();
  const create = useCreateCollection();

  const [name, setName] = React.useState("");
  const [description, setDescription] = React.useState("");
  const [parentId, setParentId] = React.useState<string | null>(defaultParentId);
  const [isPublic, setIsPublic] = React.useState(false);

  // Preselect the parent each time the dialog opens (render-time prop sync,
  // avoiding setState-in-effect).
  const [wasOpen, setWasOpen] = React.useState(open);
  if (open !== wasOpen) {
    setWasOpen(open);
    if (open) setParentId(defaultParentId);
  }

  function submit() {
    if (!name.trim()) return;
    create.mutate(
      { name: name.trim(), description, parentId, isPublic },
      {
        onSuccess: () => {
          setName("");
          setDescription("");
          setIsPublic(false);
          onOpenChange(false);
        },
      },
    );
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogHeader>
        <DialogTitle>Create collection</DialogTitle>
        <DialogDescription>Group related assets together.</DialogDescription>
      </DialogHeader>
      <DialogBody className="flex flex-col gap-4">
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="c-name">Name</Label>
          <Input
            id="c-name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Brand assets"
            autoFocus
          />
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="c-desc">Description</Label>
          <Textarea
            id="c-desc"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder="Optional"
          />
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="c-parent">Parent collection</Label>
          <select
            id="c-parent"
            value={parentId ?? ""}
            onChange={(e) => setParentId(e.target.value || null)}
            className="h-9 rounded-lg border border-input bg-background px-2 text-sm"
          >
            <option value="">None (top level)</option>
            {collections.data?.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        </div>
        <label className="flex items-center gap-2 text-sm">
          <Checkbox checked={isPublic} onCheckedChange={setIsPublic} />
          Public (visible on the portal)
        </label>
        {create.isError && (
          <p className="text-xs text-destructive">Failed to create collection.</p>
        )}
      </DialogBody>
      <DialogFooter>
        <Button variant="ghost" onClick={() => onOpenChange(false)}>
          Cancel
        </Button>
        <Button disabled={!name.trim() || create.isPending} onClick={submit}>
          {create.isPending && <Loader2 className="size-4 animate-spin" />}
          Create
        </Button>
      </DialogFooter>
    </Dialog>
  );
}
