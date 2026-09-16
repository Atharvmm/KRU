import { useState, type FormEvent } from "react";
import { Link } from "react-router-dom";
import { Button } from "@/components/ui/Button";
import { Field, Input } from "@/components/ui/Field";
import { authApi } from "@/lib/endpoints";
import { ApiError } from "@/lib/api";
import { AuthFrame } from "./Login";

export function ForgotPasswordPage() {
  const [email, setEmail] = useState("");
  const [msg, setMsg] = useState("");
  const [dev, setDev] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    setErr("");
    setBusy(true);
    try {
      const { data } = await authApi.forgot(email);
      setMsg(data.message);
      setDev(data.dev_reset_token ?? "");
    } catch (ex) {
      setErr(ex instanceof ApiError ? ex.message : "Could not start reset");
    } finally {
      setBusy(false);
    }
  }

  return (
    <AuthFrame title="Reset your password" subtitle="We’ll send a reset link if that email is on KRU.">
      <form onSubmit={onSubmit} className="flex flex-col gap-4">
        {err ? <p className="rounded-lg bg-danger-soft px-3 py-2 text-[13px] text-danger">{err}</p> : null}
        {msg ? <p className="rounded-lg bg-sage-soft px-3 py-2 text-[13px] text-sage-deep">{msg}</p> : null}
        {dev ? (
          <p className="rounded-lg bg-inset px-3 py-2 font-mono text-[12px] text-muted">
            Dev token: {dev}. Use it on the{" "}
            <Link className="text-primary-deep" to={`/reset-password?token=${encodeURIComponent(dev)}`}>
              reset page
            </Link>
            .
          </p>
        ) : null}
        <Field label="Email">
          <Input type="email" required value={email} onChange={(e) => setEmail(e.target.value)} />
        </Field>
        <Button type="submit" disabled={busy}>
          {busy ? "Sending…" : "Send reset link"}
        </Button>
        <Link to="/login" className="text-center text-[13px] text-primary-deep">
          Back to sign in
        </Link>
      </form>
    </AuthFrame>
  );
}
