"use client";

import * as React from "react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { ArrowLeft, Check, Loader2, X } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { ApiError } from "@/lib/api";
import { AssetStatusBadge } from "@/components/assets/asset-status-badge";
import { AssetPreview } from "@/components/assets/asset-preview";
import { WorkflowStepper } from "@/components/workflows/workflow-stepper";
import { useAsset } from "@/hooks/use-asset";
import { useWorkflowAction, useWorkflowInstance } from "@/hooks/use-workflows";
import { Badge } from "@/components/ui/badge";

export default function WorkflowReviewPage() {
  const { instance_id: instanceId } = useParams<{ instance_id: string }>();
  const detail = useWorkflowInstance(instanceId);
  const action = useWorkflowAction(instanceId);

  const assetId = detail.data?.instance.assetId ?? "";
  const asset = useAsset(assetId);

  const [comment, setComment] = React.useState("");
  const [error, setError] = React.useState<string | null>(null);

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
        <p className="text-sm text-destructive">Workflow not found.</p>
        <Link href="/workflows" className="mt-2 inline-block text-sm text-primary hover:underline">
          Back to workflows
        </Link>
      </div>
    );
  }

  const { instance, definition, actions } = detail.data;
  const inProgress = instance.status === "in_progress";

  function act(kind: "approve" | "reject") {
    setError(null);
    if (kind === "reject" && !comment.trim()) {
      setError("A comment is required when rejecting.");
      return;
    }
    action.mutate(
      { action: kind, comment: comment.trim() || undefined },
      {
        onSuccess: () => setComment(""),
        onError: (e) =>
          setError(
            e instanceof ApiError
              ? e.status === 403
                ? "You are not an assignee for the current step."
                : e.message
              : "Action failed.",
          ),
      },
    );
  }

  return (
    <div className="mx-auto max-w-6xl p-6">
      <div className="mb-4 flex items-center gap-2">
        <Link href="/workflows">
          <Button variant="ghost" size="icon" aria-label="Back">
            <ArrowLeft className="size-4" />
          </Button>
        </Link>
        <h1 className="flex-1 font-heading text-xl font-semibold tracking-tight">
          {definition.name}
        </h1>
        <StatusBadge status={instance.status} />
      </div>

      <div className="flex flex-col gap-6 lg:flex-row">
        {/* Preview */}
        <div className="min-w-0 flex-1">
          {asset.data ? (
            <AssetPreview asset={asset.data.asset} />
          ) : (
            <div className="flex h-64 items-center justify-center rounded-xl border border-border">
              <Loader2 className="size-5 animate-spin text-muted-foreground" />
            </div>
          )}
          {asset.data && (
            <div className="mt-4 flex items-center justify-between rounded-lg border border-border p-3">
              <div className="min-w-0">
                <p className="truncate text-sm font-medium">{asset.data.asset.filename}</p>
                <p className="text-xs text-muted-foreground">
                  <Link href={`/assets/${asset.data.asset.id}`} className="hover:underline">
                    Open asset detail
                  </Link>
                </p>
              </div>
              <AssetStatusBadge status={asset.data.asset.status} />
            </div>
          )}
        </div>

        {/* Timeline + actions */}
        <div className="lg:w-96 lg:shrink-0">
          <h2 className="mb-3 text-sm font-semibold">Approval timeline</h2>
          <WorkflowStepper steps={definition.steps} instance={instance} actions={actions} />

          {inProgress ? (
            <div className="mt-4 flex flex-col gap-2 rounded-xl border border-border p-3">
              <Textarea
                value={comment}
                onChange={(e) => setComment(e.target.value)}
                placeholder="Add a comment (required to reject)…"
                className="min-h-16"
              />
              {error && <p className="text-xs text-destructive">{error}</p>}
              <div className="flex gap-2">
                <Button
                  className="flex-1"
                  disabled={action.isPending}
                  onClick={() => act("approve")}
                >
                  {action.isPending ? (
                    <Loader2 className="size-4 animate-spin" />
                  ) : (
                    <Check className="size-4" />
                  )}
                  Approve
                </Button>
                <Button
                  variant="outline"
                  className="flex-1 text-destructive"
                  disabled={action.isPending}
                  onClick={() => act("reject")}
                >
                  <X className="size-4" />
                  Reject
                </Button>
              </div>
            </div>
          ) : (
            <div className="mt-4 rounded-xl border border-border p-3 text-sm text-muted-foreground">
              This workflow is {instance.status}.
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

function StatusBadge({ status }: { status: string }) {
  if (status === "approved") return <Badge variant="success">Approved</Badge>;
  if (status === "rejected") return <Badge variant="destructive">Rejected</Badge>;
  if (status === "in_progress") return <Badge variant="warning">In progress</Badge>;
  return <Badge variant="secondary">{status}</Badge>;
}
