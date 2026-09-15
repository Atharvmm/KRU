import { useState, type FormEvent } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { Button } from "@/components/ui/Button";
import { Field, Input } from "@/components/ui/Field";
import { authApi } from "@/lib/endpoints";
import { ApiError } from "@/lib/api";
import { AuthFrame } from "./Login";

export function ResetPasswordPage() {
  const [sp] = useSearchParams();
  const [token, setToken] = useState(sp.get("token") ?? "");
  const [password, setPassword] = useState("");
  const [msg, setMsg] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setErr("");
    setBusy(true);
    try {
      const { data } = await authApi.reset(token, password);
      setMsg(data.message);
    } catch (ex) {
      setErr(ex instanceof ApiError ? ex.message : "Could not reset password");
    } finally {
      setBusy(false);
    }
  }

  return (
    <AuthFrame title="Choose a new password" subtitle="Paste the token from your email, then pick a new password.">
      <form onSubmit={onSubmit} className="flex flex-col gap-4">
        {err ? <p className="rounded-lg bg-danger-soft px-3 py-2 text-[13px] text-danger">{err}</p> : null}
        {msg ? (
          <p className="rounded-lg bg-sage-soft px-3 py-2 text-[13px] text-sage-deep">
            {msg}{" "}
            <Link to="/login" className="font-semibold">
              Sign in
            </Link>
          </p>
        ) : null}
        <Field label="Reset token">
          <Input required value={token} onChange={(e) => setToken(e.target.value)} />
        </Field>
        <Field label="New password">
          <Input type="password" required minLength={8} value={password} onChange={(e) => setPassword(e.target.value)} />
        </Field>
        <Button type="submit" disabled={busy}>
          {busy ? "Updating…" : "Update password"}
        </Button>
      </form>
    </AuthFrame>
  );
}
