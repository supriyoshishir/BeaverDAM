import { redirect } from "next/navigation";

// The dashboard lives behind RequireAuth, which bounces unauthenticated
// visitors to /login.
export default function Home() {
  redirect("/dashboard");
}
