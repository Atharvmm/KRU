import { useState, type FormEvent } from "react";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Field, Input } from "@/components/ui/Field";
import { useConfirm } from "@/components/ui/ConfirmDialog";
import { authApi } from "@/lib/endpoints";
import { useAuth } from "@/hooks/useAuth";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";

export function SettingsPage() {
  const { user, logout } = useAuth();
  const toast = useToast();
  const { confirm, dialog } = useConfirm();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    try {
      await authApi.changePassword({ current_password: current, new_password: next });
      toast("Password updated", "ok");
      setCurrent("");
      setNext("");
    } catch (err) {
      toast(err instanceof ApiError ? err.message : "Could not update password", "err");
    }
  }

  return (
    <div className="mx-auto max-w-lg px-4 py-8">
      <h1 className="text-[22px] font-semibold">Account</h1>
      <Card className="mt-4 space-y-2 text-[14px]">
        <div>
          <span className="text-muted">Name</span>
          <div className="font-medium">{user?.full_name}</div>
        </div>
        <div>
          <span className="text-muted">Email</span>
          <div className="font-medium">{user?.email}</div>
        </div>
      </Card>
      <Card className="mt-4">
        <h2 className="mb-3 text-[16px] font-semibold">Change password</h2>
        <form onSubmit={onSubmit} className="flex flex-col gap-3">
          {user?.has_password ? (
            <Field label="Current password">
              <Input type="password" value={current} onChange={(e) => setCurrent(e.target.value)} />
            </Field>
          ) : (
            <p className="text-[13px] text-muted">You signed in with OAuth. Set a password to also use email login.</p>
          )}
          <Field label="New password">
            <Input type="password" minLength={8} required value={next} onChange={(e) => setNext(e.target.value)} />
          </Field>
          <Button type="submit">Update password</Button>
        </form>
      </Card>
      <Button
        className="mt-4"
        variant="danger"
        onClick={() =>
          confirm({
            title: "Sign out everywhere?",
            body: "This will log you out on this device and every other session.",
            confirmLabel: "Sign out everywhere",
            action: async () => {
              await authApi.logoutAll();
              await logout();
            },
          })
        }
      >
        Sign out everywhere
      </Button>
      {dialog}
    </div>
  );
}
