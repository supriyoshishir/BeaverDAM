"use client";

import * as React from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { Loader2 } from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useAuthStore } from "@/lib/auth";
import { ApiError, API_BASE } from "@/lib/api";

const SSO_PROVIDER = process.env.NEXT_PUBLIC_SSO_PROVIDER;
const SSO_LABELS: Record<string, string> = {
  entra_id: "Microsoft Entra ID",
  okta: "Okta",
  public_secure: "Secure Sign-In",
};

export default function LoginPage() {
  const router = useRouter();
  const login = useAuthStore((s) => s.login);
  const t = useTranslations("auth");

  const [email, setEmail] = React.useState("");
  const [password, setPassword] = React.useState("");
  const [remember, setRemember] = React.useState(true);
  const [error, setError] = React.useState<string | null>(null);
  const [submitting, setSubmitting] = React.useState(false);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      await login(email, password);
      router.replace("/dashboard");
    } catch (err) {
      if (err instanceof ApiError) {
        setError(
          err.status === 401
            ? t("incorrectCredentials")
            : err.status === 403
              ? t("accountDisabled")
              : err.message,
        );
      } else {
        setError(t("incorrectCredentials"));
      }
      setSubmitting(false);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-lg">{t("welcomeBack")}</CardTitle>
        <CardDescription>{t("signInSubtitle")}</CardDescription>
      </CardHeader>
      <CardContent>
        {/* SSO is shown when configured; the email/password path always remains. */}
        {SSO_PROVIDER && (
          <div className="mb-4 flex flex-col gap-3">
            <a
              href={`${API_BASE}/api/v1/auth/sso/${SSO_PROVIDER}`}
              className="inline-flex h-9 w-full items-center justify-center rounded-lg border border-border bg-background text-sm font-medium hover:bg-muted"
            >
              {t("signInWith", { provider: SSO_LABELS[SSO_PROVIDER] ?? SSO_PROVIDER })}
            </a>
            <div className="relative text-center text-xs text-muted-foreground">
              <span className="bg-card px-2">{t("orContinueWith")}</span>
              <span className="absolute inset-x-0 top-1/2 -z-10 h-px bg-border" />
            </div>
          </div>
        )}

        <form onSubmit={onSubmit} className="flex flex-col gap-4" aria-busy={submitting}>
          {error && (
            <div
              role="alert"
              className="rounded-lg border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive"
            >
              {error}
            </div>
          )}

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="email">
              {t("email")} <span className="text-destructive" aria-hidden="true">*</span>
            </Label>
            <Input
              id="email"
              type="email"
              autoComplete="email"
              required
              aria-required="true"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="you@company.com"
            />
          </div>

          <div className="flex flex-col gap-1.5">
            <div className="flex items-center justify-between">
              <Label htmlFor="password">
                {t("password")} <span className="text-destructive" aria-hidden="true">*</span>
              </Label>
              <Link href="/forgot-password" className="text-xs text-primary hover:underline">
                {t("forgotPassword")}
              </Link>
            </div>
            <Input
              id="password"
              type="password"
              autoComplete="current-password"
              required
              aria-required="true"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>

          <label className="flex items-center gap-2 text-sm text-muted-foreground">
            <input
              type="checkbox"
              checked={remember}
              onChange={(e) => setRemember(e.target.checked)}
              className="size-4 rounded border-input accent-primary"
            />
            {t("rememberMe")}
          </label>

          <Button type="submit" disabled={submitting} aria-busy={submitting} className="w-full">
            {submitting && <Loader2 className="size-4 animate-spin" />}
            {t("signIn")}
          </Button>
        </form>

        <p className="mt-4 text-center text-sm text-muted-foreground">
          {t("noAccount")}{" "}
          <Link href="/register" className="text-primary hover:underline">
            {t("createOne")}
          </Link>
        </p>
      </CardContent>
    </Card>
  );
}
