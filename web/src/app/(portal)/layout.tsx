import Link from "next/link";
import { getTranslations } from "next-intl/server";

import { LanguageSwitcher } from "@/components/language-switcher";

// Public portal chrome: a slim top bar with a visible language toggle, no app
// sidebar, no auth.
export default async function PortalLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const t = await getTranslations("portal");
  return (
    <div className="flex min-h-screen flex-col bg-background">
      <header className="flex h-14 items-center gap-3 border-b border-border px-6">
        <Link href="/browse" className="flex items-center gap-2">
          <div className="flex size-7 items-center justify-center rounded-lg bg-primary text-primary-foreground font-heading text-sm font-bold">
            B
          </div>
          <span className="font-heading text-base font-semibold">BeaverDAM</span>
        </Link>
        <div className="ml-auto">
          <LanguageSwitcher />
        </div>
      </header>
      <main className="flex-1">{children}</main>
      <footer className="border-t border-border py-4 text-center text-xs text-muted-foreground">
        {t("poweredBy")}
      </footer>
    </div>
  );
}
