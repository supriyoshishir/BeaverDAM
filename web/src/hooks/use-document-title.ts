"use client";

import * as React from "react";

/**
 * Sets the document title for client pages (which can't export Next metadata).
 * Mirrors the root metadata template "%s · BeaverDAM".
 */
export function useDocumentTitle(title: string) {
  React.useEffect(() => {
    if (title) document.title = `${title} · BeaverDAM`;
  }, [title]);
}
