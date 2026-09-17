import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/Button";
import { Empty, Spinner } from "@/components/ui/Card";
import { notifyApi } from "@/lib/endpoints";
import { relativeTime } from "@/lib/format";

export function NotificationsPage() {
  const qc = useQueryClient();
  const q = useQuery({ queryKey: ["notifications"], queryFn: () => notifyApi.list() });
  const items = q.data?.data ?? [];
  return (
    <div className="mx-auto max-w-2xl px-4 py-8">
      <div className="mb-4 flex items-center justify-between">
        <h1 className="text-[22px] font-semibold">Notifications</h1>
        <Button
          size="sm"
          variant="ghost"
          onClick={async () => {
            await notifyApi.readAll();
            qc.invalidateQueries({ queryKey: ["notifications"] });
          }}
        >
          Mark all read
        </Button>
      </div>
      {q.isLoading ? <Spinner /> : null}
      {!items.length && !q.isLoading ? <Empty title="You’re all caught up" /> : null}
      <ul className="divide-y divide-line/80 overflow-hidden rounded-[1.35rem] border border-line/80 bg-surface shadow-[var(--shadow-card)]">
        {items.map((n) => (
          <li key={n.id}>
            <button
              className={`flex w-full flex-col items-start px-4 py-3 text-left hover:bg-recessed ${n.is_read ? "opacity-70" : ""}`}
              onClick={async () => {
                if (!n.is_read) {
                  await notifyApi.read(n.id);
                  qc.invalidateQueries({ queryKey: ["notifications"] });
                }
              }}
            >
              <div className="text-[14px] font-semibold">{n.title}</div>
              {n.body ? <p className="text-[13px] text-muted">{n.body}</p> : null}
              <span className="mt-1 text-[11px] text-faint">{relativeTime(n.created_at)}</span>
            </button>
          </li>
        ))}
      </ul>
    </div>
  );
}
