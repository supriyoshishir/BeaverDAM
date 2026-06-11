import { beforeAll, describe, expect, it, vi } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";

// jsdom always reports offsetParent === null, which would make the dialog's
// visibility filter treat every control as hidden. Pretend elements are visible.
beforeAll(() => {
  Object.defineProperty(HTMLElement.prototype, "offsetParent", {
    configurable: true,
    get() {
      return this.parentNode;
    },
  });
});

import {
  Dialog,
  DialogBody,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";

function Harness({ onOpenChange }: { onOpenChange: (v: boolean) => void }) {
  return (
    <Dialog open onOpenChange={onOpenChange}>
      <DialogHeader>
        <DialogTitle>Confirm</DialogTitle>
      </DialogHeader>
      <DialogBody>
        <input aria-label="first" />
        <input aria-label="second" />
      </DialogBody>
      <DialogFooter>
        <Button>Last</Button>
      </DialogFooter>
    </Dialog>
  );
}

describe("Dialog accessibility", () => {
  it("is a modal dialog and moves focus inside on open", () => {
    render(<Harness onOpenChange={() => {}} />);
    const dialog = screen.getByRole("dialog");
    expect(dialog).toHaveAttribute("aria-modal", "true");
    // Focus moved into the dialog (the close button is the first focusable).
    expect(dialog.contains(document.activeElement)).toBe(true);
  });

  it("closes on Escape", () => {
    const onOpenChange = vi.fn();
    render(<Harness onOpenChange={onOpenChange} />);
    fireEvent.keyDown(document, { key: "Escape" });
    expect(onOpenChange).toHaveBeenCalledWith(false);
  });

  it("traps Tab focus within the dialog (wraps last → first)", () => {
    render(<Harness onOpenChange={() => {}} />);
    const dialog = screen.getByRole("dialog");
    const focusables = dialog.querySelectorAll<HTMLElement>(
      'a[href],button:not([disabled]),textarea,input,select,[tabindex]:not([tabindex="-1"])',
    );
    const last = focusables[focusables.length - 1];
    last.focus();
    expect(document.activeElement).toBe(last);
    // Tab on the last element wraps to the first (the close button).
    fireEvent.keyDown(document, { key: "Tab" });
    expect(document.activeElement).toBe(focusables[0]);
  });
});
