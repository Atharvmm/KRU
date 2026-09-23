import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Github } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Field, Input } from "@/components/ui/Field";
import { oauthStart, useAuth } from "@/hooks/useAuth";
import { authApi } from "@/lib/endpoints";
import { ApiError } from "@/lib/api";
import { AuthFrame } from "./Login";

export function RegisterPage() {
  const { register } = useAuth();
  const nav = useNavigate();
  const [fullName, setFullName] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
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
    if (password.length < 8) {
      setErr("Password must be at least 8 characters.");
      return;
    }
    setBusy(true);
    try {
      await register({ email, password, full_name: fullName, phone: phone || undefined });
      nav("/onboarding", { replace: true });
    } catch (ex) {
      setErr(ex instanceof ApiError ? ex.message : "Could not create account");
    } finally {
      setBusy(false);
    }
  }

  return (
    <AuthFrame title="Create your KRU account" subtitle="Name, email, and a password — then we’ll build your collaboration profile.">
      <form onSubmit={onSubmit} className="flex flex-col gap-4">
        {err ? <p className="rounded-lg bg-danger-soft px-3 py-2 text-[13px] text-danger">{err}</p> : null}
        <Field label="Full name">
          <Input required minLength={2} value={fullName} onChange={(e) => setFullName(e.target.value)} autoComplete="name" />
        </Field>
        <Field label="Email">
          <Input type="email" required value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" />
        </Field>
        <Field label="Phone (optional)">
          <Input value={phone} onChange={(e) => setPhone(e.target.value)} autoComplete="tel" />
        </Field>
        <Field label="Password" hint="At least 8 characters.">
          <Input
            type="password"
            required
            minLength={8}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            autoComplete="new-password"
          />
        </Field>
        <Button type="submit" disabled={busy}>
          {busy ? "Creating…" : "Continue"}
        </Button>
        {providers.data?.length ? (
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
        ) : null}
        <p className="text-center text-[13px] text-muted">
          Already have an account?{" "}
          <Link to="/login" className="font-semibold text-primary-deep">
            Sign in
          </Link>
        </p>
      </form>
    </AuthFrame>
  );
}
