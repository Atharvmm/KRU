import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { Field, Select, Textarea } from "@/components/ui/Field";
import { Button } from "@/components/ui/Button";
import { Modal } from "@/components/ui/Modal";
import { useConfirm } from "@/components/ui/ConfirmDialog";
import { safetyApi } from "@/lib/endpoints";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";

export function ReportDialog({
  userId,
  open,
  onClose,
}: {
  userId: number;
  open: boolean;
  onClose: () => void;
}) {
  const toast = useToast();
  const [reason, setReason] = useState("spam");
  const [details, setDetails] = useState("");
  const { confirm, dialog } = useConfirm();
  const mut = useMutation({
    mutationFn: () => safetyApi.report({ target_user_id: userId, reason, details }),
    onSuccess: () => {
      toast("Report submitted. Thank you.", "ok");
      onClose();
    },
    onError: (e) => toast(e instanceof ApiError ? e.message : "Could not send report", "err"),
  });

  return (
    <>
    <Modal open={open} onClose={onClose} title="Report this profile">
      <div className="flex flex-col gap-4">
        <p className="text-[13px] leading-5 text-muted">
          Reports are reviewed privately. Repeat reports can automatically hide a profile from discovery.
        </p>
        <Field label="Reason">
          <Select value={reason} onChange={(e) => setReason(e.target.value)}>
            <option value="fake_profile">Fake profile</option>
            <option value="spam">Spam</option>
            <option value="harassment">Harassment</option>
            <option value="inappropriate">Inappropriate</option>
            <option value="scam">Scam</option>
            <option value="other">Other</option>
          </Select>
        </Field>
        <Field label="Details (optional)">
          <Textarea value={details} onChange={(e) => setDetails(e.target.value)} maxLength={1000} />
        </Field>
        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={onClose}>
            Cancel
          </Button>
          <Button
            variant="danger"
            onClick={() =>
              confirm({
                title: "Submit this report?",
                body: "The report is reviewed privately. Repeat reports can hide a profile from discovery.",
                confirmLabel: "Submit report",
                action: () => mut.mutateAsync(),
              })
            }
            disabled={mut.isPending}
          >
            Submit report
          </Button>
        </div>
      </div>
    </Modal>
    {dialog}
    </>
  );
}
