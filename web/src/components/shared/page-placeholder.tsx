import * as React from "react";

/** Simple page scaffold used by sections not yet built out in this phase. */
export function PagePlaceholder({
  title,
  description,
  children,
}: {
  title: string;
  description?: string;
  children?: React.ReactNode;
}) {
  return (
    <div className="mx-auto max-w-6xl p-6">
      <h1 className="font-heading text-2xl font-semibold tracking-tight">{title}</h1>
      {description && (
        <p className="mt-1 text-sm text-muted-foreground">{description}</p>
      )}
      <div className="mt-6 flex items-center justify-center rounded-xl border border-dashed border-border bg-muted/20 py-20 text-sm text-muted-foreground">
        {children ?? "Coming in a later phase."}
      </div>
    </div>
  );
}
