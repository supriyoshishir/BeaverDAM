import { describe, expect, it } from "vitest";
import { render, screen } from "@testing-library/react";

import { WorkflowStepper } from "@/components/workflows/workflow-stepper";
import type { WorkflowInstance, WorkflowStepDef } from "@/types";

const steps: WorkflowStepDef[] = [
  { name: "Manager Review", type: "approval", assignee_role: "admin", required_approvals: 1 },
  { name: "Legal Review", type: "approval", assignee_role: "admin", required_approvals: 1 },
  { name: "Final Sign-off", type: "approval", assignee_role: "owner", required_approvals: 1 },
];

function instance(over: Partial<WorkflowInstance>): WorkflowInstance {
  return {
    id: "wf",
    definitionId: "def",
    assetId: "a",
    status: "in_progress",
    currentStep: 1,
    initiatedBy: "u",
    completedAt: null,
    createdAt: "2026-01-01T00:00:00Z",
    ...over,
  };
}

describe("WorkflowStepper", () => {
  it("renders every step and marks the current one", () => {
    render(
      <WorkflowStepper steps={steps} instance={instance({ currentStep: 1 })} actions={[]} />,
    );
    expect(screen.getByText("Manager Review")).toBeInTheDocument();
    expect(screen.getByText("Legal Review")).toBeInTheDocument();
    expect(screen.getByText("Final Sign-off")).toBeInTheDocument();
    expect(screen.getByText("current")).toBeInTheDocument();
  });

  it("shows recorded actions with their comments", () => {
    render(
      <WorkflowStepper
        steps={steps}
        instance={instance({ currentStep: 1 })}
        actions={[
          {
            id: "act-1",
            instanceId: "wf",
            stepIndex: 0,
            action: "approve",
            actedBy: "abcdef123456",
            comment: "Looks good",
            createdAt: "2026-01-01T01:00:00Z",
          },
        ]}
      />,
    );
    expect(screen.getByText("Looks good")).toBeInTheDocument();
  });
});
