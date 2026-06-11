"use client";

import * as React from "react";
import { Check, Loader2 } from "lucide-react";

import {
  Dialog,
  DialogBody,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { useStartWorkflow, useWorkflowDefinitions } from "@/hooks/use-asset";

export function StartWorkflowDialog({
  open,
  onOpenChange,
  assetId,
}: {
  open: boolean;
  onOpenChange: (v: boolean) => void;
  assetId: string;
}) {
  const defs = useWorkflowDefinitions();
  const start = useStartWorkflow(assetId);
  const [selected, setSelected] = React.useState<string | null>(null);
  const [started, setStarted] = React.useState(false);

  function submit() {
    if (!selected) return;
    start.mutate(selected, { onSuccess: () => setStarted(true) });
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(v) => {
        if (!v) {
          setSelected(null);
          setStarted(false);
        }
        onOpenChange(v);
      }}
    >
      <DialogHeader>
        <DialogTitle>Start workflow</DialogTitle>
        <DialogDescription>
          Begin an approval workflow for this asset.
        </DialogDescription>
      </DialogHeader>
      <DialogBody>
        {started ? (
          <div className="flex flex-col items-center gap-2 py-4 text-center">
            <div className="flex size-10 items-center justify-center rounded-full bg-green-600/10">
              <Check className="size-5 text-green-600" />
            </div>
            <p className="text-sm">Workflow started. Assignees have been notified.</p>
          </div>
        ) : defs.isLoading ? (
          <div className="flex justify-center py-6">
            <Loader2 className="size-5 animate-spin text-muted-foreground" />
          </div>
        ) : !defs.data || defs.data.length === 0 ? (
          <p className="py-6 text-center text-sm text-muted-foreground">
            No workflow definitions available.
          </p>
        ) : (
          <div className="flex flex-col gap-1">
            {defs.data.map((d) => (
              <button
                key={d.id}
                onClick={() => setSelected(d.id)}
                className={`rounded-lg px-3 py-2 text-left text-sm transition-colors ${
                  selected === d.id ? "bg-primary/10 text-primary" : "hover:bg-muted"
                }`}
              >
                <span className="font-medium">{d.name}</span>
                {d.description && (
                  <span className="block text-xs text-muted-foreground">
                    {d.description}
                  </span>
                )}
                <span className="block text-xs text-muted-foreground">
                  {d.steps.length} step{d.steps.length === 1 ? "" : "s"}
                </span>
              </button>
            ))}
          </div>
        )}
      </DialogBody>
      <DialogFooter>
        {started ? (
          <Button onClick={() => onOpenChange(false)}>Done</Button>
        ) : (
          <>
            <Button variant="ghost" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button disabled={!selected || start.isPending} onClick={submit}>
              {start.isPending && <Loader2 className="size-4 animate-spin" />}
              Start
            </Button>
          </>
        )}
      </DialogFooter>
    </Dialog>
  );
}
