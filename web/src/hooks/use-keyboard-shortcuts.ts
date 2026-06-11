"use client";

import * as React from "react";
import { useRouter } from "next/navigation";

/**
 * Global keyboard shortcuts:
 *   /        focus the global search
 *   u        go to assets (upload lives there)
 *   g then a/c/w   go to assets / collections / workflows
 * Shortcuts are ignored while typing in a field (except they never fire there).
 */
export function useKeyboardShortcuts() {
  const router = useRouter();
  const gMode = React.useRef(false);
  const gTimer = React.useRef<ReturnType<typeof setTimeout> | null>(null);

  React.useEffect(() => {
    function isTyping(t: EventTarget | null): boolean {
      const el = t as HTMLElement | null;
      if (!el) return false;
      return (
        el.tagName === "INPUT" ||
        el.tagName === "TEXTAREA" ||
        el.tagName === "SELECT" ||
        el.isContentEditable
      );
    }

    function onKey(e: KeyboardEvent) {
      if (e.metaKey || e.ctrlKey || e.altKey) return;
      const typing = isTyping(e.target);

      // "g" then a/c/w
      if (gMode.current && !typing) {
        gMode.current = false;
        if (gTimer.current) clearTimeout(gTimer.current);
        const dest: Record<string, string> = {
          a: "/assets",
          c: "/collections",
          w: "/workflows",
        };
        const to = dest[e.key.toLowerCase()];
        if (to) {
          e.preventDefault();
          router.push(to);
          return;
        }
      }

      if (typing) return;

      if (e.key === "/") {
        e.preventDefault();
        document.getElementById("global-search")?.focus();
      } else if (e.key.toLowerCase() === "u") {
        e.preventDefault();
        router.push("/assets");
      } else if (e.key.toLowerCase() === "g") {
        gMode.current = true;
        if (gTimer.current) clearTimeout(gTimer.current);
        gTimer.current = setTimeout(() => {
          gMode.current = false;
        }, 1000);
      }
    }

    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [router]);
}
