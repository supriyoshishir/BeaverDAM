"use client";

import { Check, Circle, Dot, X } from "lucide-react";

import { cn } from "@/lib/utils";
import { formatRelativeTime } from "@/lib/format";
import type {
  WorkflowAction,
  WorkflowInstance,
  WorkflowStepDef,
} from "@/types";

export function WorkflowStepper({
  steps,
  instance,
  actions,
}: {
  steps: WorkflowStepDef[];
  instance: WorkflowInstance;
  actions: WorkflowAction[];
}) {
  const rejected = instance.status === "rejected";

  return (
    <ol className="flex flex-col">
      {steps.map((step, i) => {
        const isDone = i < instance.currentStep || instance.status === "approved";
        const isCurrent =
          i === instance.currentStep &&
          instance.status === "in_progress";
        const isRejectedHere = rejected && i === instance.currentStep;
        const stepActions = actions.filter((a) => a.stepIndex === i);

        return (
          <li key={i} className="flex gap-3">
            {/* Rail */}
            <div className="flex flex-col items-center">
              <span
                className={cn(
                  "flex size-7 items-center justify-center rounded-full border",
                  isRejectedHere
                    ? "border-destructive bg-destructive/10 text-destructive"
                    : isDone
                      ? "border-green-600 bg-green-600/10 text-green-600"
                      : isCurrent
                        ? "border-primary bg-primary/10 text-primary"
                        : "border-border text-muted-foreground",
                )}
              >
                {isRejectedHere ? (
                  <X className="size-4" />
                ) : isDone ? (
                  <Check className="size-4" />
                ) : isCurrent ? (
                  <Dot className="size-5" />
                ) : (
                  <Circle className="size-3" />
                )}
              </span>
              {i < steps.length - 1 && (
                <span className={cn("w-px flex-1", isDone ? "bg-green-600/40" : "bg-border")} />
              )}
            </div>

            {/* Content */}
            <div className="pb-6">
              <p className="text-sm font-medium">
                {step.name}
                {isCurrent && (
                  <span className="ml-2 rounded bg-primary/10 px-1.5 py-0.5 text-[10px] text-primary">
                    current
                  </span>
                )}
              </p>
              <p className="text-xs text-muted-foreground">
                {step.assignee_role
                  ? `Role: ${step.assignee_role}`
                  : step.assignee_users?.length
                    ? `${step.assignee_users.length} assignee(s)`
                    : "Unassigned"}
                {" · "}
                {step.required_approvals} approval
                {step.required_approvals === 1 ? "" : "s"}
              </p>

              {stepActions.map((a) => (
                <div key={a.id} className="mt-1 text-xs">
                  <span
                    className={cn(
                      "font-medium capitalize",
                      a.action === "approve"
                        ? "text-green-600"
                        : a.action === "reject"
                          ? "text-destructive"
                          : "text-muted-foreground",
                    )}
                  >
                    {a.action}d
                  </span>{" "}
                  <span className="text-muted-foreground">
                    by User {a.actedBy.slice(0, 6)} · {formatRelativeTime(a.createdAt)}
                  </span>
                  {a.comment && (
                    <p className="mt-0.5 rounded bg-muted px-2 py-1 text-muted-foreground">
                      {a.comment}
                    </p>
                  )}
                </div>
              ))}
            </div>
          </li>
        );
      })}
    </ol>
  );
}
