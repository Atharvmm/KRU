import { useQuery } from "@tanstack/react-query";
import { BuilderCard } from "@/components/BuilderCard";
import { Button } from "@/components/ui/Button";
import { Empty, Spinner } from "@/components/ui/Card";
import { Modal } from "@/components/ui/Modal";
import { useConfirm } from "@/components/ui/ConfirmDialog";
import { useAuth } from "@/hooks/useAuth";
import { useToast } from "@/hooks/useToast";
import { profileApi, safetyApi } from "@/lib/endpoints";
import { ApiError } from "@/lib/api";
import type { ProfileCard } from "@/types/api";

export function ProfilePreview({
  open,
  onClose,
  userId,
  card: preloaded,
}: {
  open: boolean;
  onClose: () => void;
  userId?: number | null;
  card?: ProfileCard;
}) {
  const id = userId ?? preloaded?.user_id ?? 0;
  const { profile } = useAuth();
  const toast = useToast();
  const { confirm, dialog } = useConfirm();
  const q = useQuery({
    queryKey: ["card", id],
    queryFn: async () => (await profileApi.card(id)).data,
    enabled: open && !!id && !preloaded,
  });
  const card = preloaded ?? q.data;

  return (
    <>
      <Modal open={open} onClose={onClose} title={card?.full_name ?? "Profile"} xl>
        {q.isLoading && !card ? (
          <Spinner label="Loading profile…" />
        ) : !card ? (
          <Empty title="Profile not found" />
        ) : (
          <div>
            <BuilderCard card={card} linkedName={false} />
            {profile?.user_id !== card.user_id ? (
              <Button
                className="mt-6"
                size="sm"
                variant="danger"
                onClick={() =>
                  confirm({
                    title: `Block ${card.full_name}?`,
                    body: "They won’t appear in your deck, and existing matches with them will be closed.",
                    confirmLabel: "Block",
                    action: async () => {
                      try {
                        await safetyApi.block(card.user_id);
                        toast("User blocked. They won’t appear in your deck.", "ok");
                        onClose();
                      } catch (e) {
                        toast(e instanceof ApiError ? e.message : "Could not block", "err");
                        throw e;
                      }
                    },
                  })
                }
              >
                Block this person
              </Button>
            ) : null}
          </div>
        )}
      </Modal>
      {dialog}
    </>
  );
}
