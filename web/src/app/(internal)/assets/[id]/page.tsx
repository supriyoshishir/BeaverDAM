"use client";

import * as React from "react";
import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import {
  ArrowLeft,
  Download,
  GitPullRequest,
  Loader2,
  Share2,
  Trash2,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { useAsset, useDeleteAsset } from "@/hooks/use-asset";
import { useHasPermission, useRole } from "@/lib/auth";
import { downloadAssets } from "@/lib/download";

import { AssetPreview } from "@/components/assets/asset-preview";
import { MetadataSidebar } from "@/components/assets/metadata-sidebar";
import { VersionHistory } from "@/components/assets/version-history";
import { CommentsTab } from "@/components/assets/comments-tab";
import { ShareDialog } from "@/components/assets/share-dialog";
import { StartWorkflowDialog } from "@/components/assets/start-workflow-dialog";
import { ConfirmDialog } from "@/components/assets/confirm-dialog";

export default function AssetDetailPage() {
  const params = useParams<{ id: string }>();
  const id = params.id;
  const router = useRouter();

  const { data, isLoading, isError } = useAsset(id);
  const deleteAsset = useDeleteAsset();

  const canEdit = useHasPermission("asset:edit");
  const canDelete = useHasPermission("asset:delete");
  const canShare = useHasPermission("asset:share");
  const canWorkflow = useHasPermission("workflow:create");
  const isExternal = useRole() === "external_viewer";

  const [tab, setTab] = React.useState("details");
  const [shareOpen, setShareOpen] = React.useState(false);
  const [workflowOpen, setWorkflowOpen] = React.useState(false);
  const [deleteOpen, setDeleteOpen] = React.useState(false);

  if (isLoading) {
    return (
      <div className="flex h-[60vh] items-center justify-center">
        <Loader2 className="size-6 animate-spin text-muted-foreground" />
      </div>
    );
  }
  if (isError || !data) {
    return (
      <div className="mx-auto max-w-3xl p-6 text-center">
        <p className="text-sm text-destructive">Asset not found.</p>
        <Link href="/assets" className="mt-2 inline-block text-sm text-primary hover:underline">
          Back to assets
        </Link>
      </div>
    );
  }

  const { asset } = data;

  async function confirmDelete() {
    await deleteAsset.mutateAsync({ id });
    router.push("/assets");
  }

  return (
    <div className="mx-auto max-w-7xl p-6">
      {/* Header */}
      <div className="mb-4 flex items-center gap-2">
        <Link href="/assets">
          <Button variant="ghost" size="icon" aria-label="Back">
            <ArrowLeft className="size-4" />
          </Button>
        </Link>
        <h1 className="min-w-0 flex-1 truncate font-heading text-xl font-semibold tracking-tight">
          {asset.filename}
        </h1>
        <div className="flex items-center gap-2">
          <Button variant="outline" size="sm" onClick={() => downloadAssets([asset.id])}>
            <Download className="size-4" />
            Download
          </Button>
          {canShare && (
            <Button variant="outline" size="sm" onClick={() => setShareOpen(true)}>
              <Share2 className="size-4" />
              Share
            </Button>
          )}
          {canWorkflow && (
            <Button variant="outline" size="sm" onClick={() => setWorkflowOpen(true)}>
              <GitPullRequest className="size-4" />
              Workflow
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
              Delete
            </Button>
          )}
        </div>
      </div>

      <div className="flex flex-col gap-6 lg:flex-row">
        {/* Preview + tabs */}
        <div className="min-w-0 flex-1">
          <AssetPreview asset={asset} />

          <Tabs value={tab} onValueChange={setTab} className="mt-6">
            <TabsList>
              <TabsTrigger value="details">Details</TabsTrigger>
              <TabsTrigger value="versions">Versions</TabsTrigger>
              <TabsTrigger value="comments">Comments</TabsTrigger>
            </TabsList>
            <TabsContent value="details" className="py-4">
              <p className="text-sm text-muted-foreground">
                File metadata and tags are shown in the sidebar.
              </p>
            </TabsContent>
            <TabsContent value="versions" className="py-4">
              <VersionHistory asset={asset} canEdit={canEdit} />
            </TabsContent>
            <TabsContent value="comments" className="py-4">
              <CommentsTab assetId={asset.id} isExternal={isExternal} />
            </TabsContent>
          </Tabs>
        </div>

        {/* Sidebar */}
        <MetadataSidebar asset={asset} canEdit={canEdit} />
      </div>

      <ShareDialog open={shareOpen} onOpenChange={setShareOpen} assetId={asset.id} />
      <StartWorkflowDialog
        open={workflowOpen}
        onOpenChange={setWorkflowOpen}
        assetId={asset.id}
      />
      <ConfirmDialog
        open={deleteOpen}
        onOpenChange={setDeleteOpen}
        title="Delete asset?"
        description="The asset will be archived. This can be undone by an administrator."
        confirmLabel="Delete"
        destructive
        loading={deleteAsset.isPending}
        onConfirm={confirmDelete}
      />
    </div>
  );
}
