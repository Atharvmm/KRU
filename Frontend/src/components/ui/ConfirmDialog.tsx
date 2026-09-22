import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/Button";
import { Modal } from "@/components/ui/Modal";

type ConfirmVariant = "danger" | "primary";

type ConfirmSpec = {
  title: string;
  body?: string;
  confirmLabel?: string;
  cancelLabel?: string;
  variant?: ConfirmVariant;
  action: () => void | Promise<unknown>;
};

export function ConfirmDialog({
  open,
  onClose,
  title,
  body,
  confirmLabel = "Confirm",
  cancelLabel = "Cancel",
  variant = "danger",
  onConfirm,
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  body?: string;
  confirmLabel?: string;
  cancelLabel?: string;
  variant?: ConfirmVariant;
  onConfirm: () => void | Promise<unknown>;
}) {
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!open) setBusy(false);
  }, [open]);

  async function run() {
    if (busy) return;
    setBusy(true);
    try {
      await onConfirm();
      onClose();
    } catch {
      setBusy(false);
    }
  }

  return (
    <Modal open={open} onClose={busy ? () => {} : onClose} title={title} layer="confirm">
      {body ? <p className="text-[14px] leading-6 text-muted">{body}</p> : null}
      <div className="mt-5 flex justify-end gap-2">
        <Button variant="ghost" onClick={onClose} disabled={busy}>
          {cancelLabel}
        </Button>
        <Button variant={variant} onClick={() => void run()} disabled={busy}>
          {busy ? "Please wait…" : confirmLabel}
        </Button>
      </div>
    </Modal>
  );
}

export function useConfirm() {
  const [spec, setSpec] = useState<ConfirmSpec | null>(null);
  const specRef = useRef(spec);
  specRef.current = spec;

  return {
    confirm: (next: ConfirmSpec) => setSpec(next),
    dialog: (
      <ConfirmDialog
        open={!!spec}
        title={spec?.title ?? ""}
        body={spec?.body}
        confirmLabel={spec?.confirmLabel}
        cancelLabel={spec?.cancelLabel}
        variant={spec?.variant}
        onClose={() => setSpec(null)}
        onConfirm={async () => {
          const current = specRef.current;
          if (!current) return;
          await current.action();
        }}
      />
    ),
  };
}
