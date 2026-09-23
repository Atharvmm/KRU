import { useState, type FormEvent, type ReactNode } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Github } from "lucide-react";
import { Logo } from "@/components/Logo";
import { Button } from "@/components/ui/Button";
import { Field, Input } from "@/components/ui/Field";
import { oauthStart, useAuth } from "@/hooks/useAuth";
import { authApi } from "@/lib/endpoints";
import { ApiError } from "@/lib/api";

export function LoginPage() {
  const { login } = useAuth();
  const nav = useNavigate();
  const loc = useLocation();
  const from = (loc.state as { from?: string } | null)?.from;
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const providers = useQuery({
    queryKey: ["oauth-providers"],
    queryFn: async () => (await authApi.providers()).data.providers,
  });

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setErr("");
    setBusy(true);
    try {
      await login(email, password);
      nav(from && from !== "/login" ? from : "/discover", { replace: true });
    } catch (ex) {
      setErr(ex instanceof ApiError ? ex.message : "Could not sign in");
    } finally {
      setBusy(false);
    }
  }

  return (
    <AuthFrame title="Welcome back" subtitle="Sign in to keep matching with builders.">
      <form onSubmit={onSubmit} className="flex flex-col gap-4">
        {err ? <p className="rounded-lg bg-danger-soft px-3 py-2 text-[13px] text-danger">{err}</p> : null}
        <Field label="Email">
          <Input type="email" required value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" />
        </Field>
        <Field label="Password">
          <Input
            type="password"
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete="current-password"
          />
        </Field>
        <div className="flex justify-end">
          <Link to="/forgot-password" className="text-[13px] text-primary-deep hover:underline">
            Forgot password?
          </Link>
        </div>
        <Button type="submit" disabled={busy}>
          {busy ? "Signing in…" : "Sign in"}
        </Button>
        {providers.data?.length ? (
          <div className="flex flex-col gap-2">
            <p className="text-center text-[12px] text-faint">or continue with</p>
            <div className="flex gap-2">
              {providers.data.map((p) => (
                <Button
                  key={p}
                  type="button"
                  variant="secondary"
                  className="flex-1 inline-flex items-center justify-center gap-2 capitalize"
                  onClick={() => oauthStart(p)}
                >
                  {p === "github" ? <Github size={16} strokeWidth={1.75} aria-hidden /> : null}
                  {p}
                </Button>
              ))}
            </div>
          </div>
        ) : null}
        <p className="text-center text-[13px] text-muted">
          New here?{" "}
          <Link to="/register" className="font-semibold text-primary-deep">
            Create an account
          </Link>
        </p>
      </form>
    </AuthFrame>
  );
}

export function AuthFrame({
  title,
  subtitle,
  children,
}: {
  title: string;
  subtitle: string;
  children: ReactNode;
}) {
  return (
    <div className="grain flex min-h-screen flex-col items-center bg-canvas px-4 py-10">
      <Logo />
      <div className="mt-10 w-full max-w-md rounded-[1.5rem] border border-line/80 bg-surface p-6 shadow-[var(--shadow-float)] sm:p-8">
        <h1 className="text-[22px] font-semibold tracking-tight">{title}</h1>
        <p className="mt-1 text-[14px] text-muted">{subtitle}</p>
        <div className="mt-6">{children}</div>
      </div>
    </div>
  );
}
