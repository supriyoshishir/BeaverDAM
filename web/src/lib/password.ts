// Lightweight password strength heuristic for the register form.
// (The backend enforces a minimum length of 8; this is UX guidance only.)

export interface PasswordCheck {
  label: string;
  met: boolean;
}

export interface PasswordStrength {
  score: 0 | 1 | 2 | 3 | 4;
  label: "Too weak" | "Weak" | "Fair" | "Good" | "Strong";
  checks: PasswordCheck[];
}

export function scorePassword(pw: string): PasswordStrength {
  const checks: PasswordCheck[] = [
    { label: "At least 8 characters", met: pw.length >= 8 },
    { label: "Upper & lower case", met: /[a-z]/.test(pw) && /[A-Z]/.test(pw) },
    { label: "A number", met: /\d/.test(pw) },
    { label: "A symbol", met: /[^A-Za-z0-9]/.test(pw) },
  ];
  const met = checks.filter((c) => c.met).length;
  const score = (pw.length === 0 ? 0 : met) as PasswordStrength["score"];
  const labels: PasswordStrength["label"][] = [
    "Too weak",
    "Weak",
    "Fair",
    "Good",
    "Strong",
  ];
  return { score, label: labels[score], checks };
}
