import { describe, expect, it } from "vitest";

import en from "@/messages/en.json";
import fr from "@/messages/fr.json";

// Recursively collect dotted key paths so the two locales must match exactly —
// catching any missing or extra translation key in either file.
function keyPaths(obj: Record<string, unknown>, prefix = ""): string[] {
  const out: string[] = [];
  for (const [k, v] of Object.entries(obj)) {
    const path = prefix ? `${prefix}.${k}` : k;
    if (v && typeof v === "object" && !Array.isArray(v)) {
      out.push(...keyPaths(v as Record<string, unknown>, path));
    } else {
      out.push(path);
    }
  }
  return out.sort();
}

describe("i18n message catalogs", () => {
  const enKeys = keyPaths(en as Record<string, unknown>);
  const frKeys = keyPaths(fr as Record<string, unknown>);

  it("fr has exactly the same keys as en (no missing/extra translations)", () => {
    const missingInFr = enKeys.filter((k) => !frKeys.includes(k));
    const extraInFr = frKeys.filter((k) => !enKeys.includes(k));
    expect(missingInFr, "keys missing from fr.json").toEqual([]);
    expect(extraInFr, "keys present only in fr.json").toEqual([]);
  });

  it("has no empty string values", () => {
    function assertNonEmpty(obj: Record<string, unknown>, locale: string) {
      for (const [k, v] of Object.entries(obj)) {
        if (v && typeof v === "object" && !Array.isArray(v)) {
          assertNonEmpty(v as Record<string, unknown>, locale);
        } else {
          expect(String(v).length, `${locale}: ${k} is empty`).toBeGreaterThan(0);
        }
      }
    }
    assertNonEmpty(en as Record<string, unknown>, "en");
    assertNonEmpty(fr as Record<string, unknown>, "fr");
  });
});
