import "@testing-library/jest-dom/vitest";
import type { ReactNode } from "react";
import { vi } from "vitest";

// Render translated components in unit tests without a NextIntlClientProvider.
// t(key, values) returns the key with {var} placeholders interpolated, which is
// enough for behavioural assertions (text-content tests use real data, not keys).
vi.mock("next-intl", () => {
  const translate =
    () =>
    (key: string, values?: Record<string, unknown>) =>
      values
        ? key.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`))
        : key;
  return {
    useTranslations: translate,
    useLocale: () => "en",
    useFormatter: () => ({
      dateTime: (d: Date) => String(d),
      number: (n: number) => String(n),
      relativeTime: (d: Date) => String(d),
    }),
    useMessages: () => ({}),
    NextIntlClientProvider: ({ children }: { children: ReactNode }) => children,
  };
});
