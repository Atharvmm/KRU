import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Sparkles, Trophy } from "lucide-react";
import { BuilderCard } from "@/components/BuilderCard";
import { Button } from "@/components/ui/Button";
import { Card, Empty, Spinner } from "@/components/ui/Card";
import { Avatar } from "@/components/ui/Avatar";
import { matchApi } from "@/lib/endpoints";
import { relativeTime } from "@/lib/format";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";
import { cn } from "@/lib/cn";
import { useConfirm } from "@/components/ui/ConfirmDialog";

export function MatchesPage() {
  const [tab, setTab] = useState<"incoming" | "matched">("incoming");
  const [mode, setMode] = useState("");
  const qc = useQueryClient();
  const toast = useToast();
  const { confirm, dialog } = useConfirm();
  const incoming = useQuery({
    queryKey: ["requests", "incoming", mode],
    queryFn: async () => (await matchApi.incoming(mode || undefined)).data,
  });
  const matches = useQuery({
    queryKey: ["matches", mode],
    queryFn: async () => (await matchApi.list(mode || undefined)).data,
  });

  return (
    <div className="px-4 py-8 sm:px-6">
      <h1 className="text-[22px] font-semibold tracking-tight">Matches</h1>
      <p className="mt-1 max-w-xl text-[14px] text-muted">
        People who built with you appear here first. Accept to open chat. Mutual matches live in the second tab.
      </p>
      <div className="mt-5 flex flex-wrap gap-2">
        {["", "project", "hackathon"].map((m) => (
          <button
            key={m || "all"}
            onClick={() => setMode(m)}
            className={cn(
              "rounded-full border px-3 py-1 text-[12px] font-medium",
              mode === m ? "border-transparent bg-primary-soft text-primary-deep" : "border-line/80 text-muted hover:bg-inset",
            )}
          >
            {m === "" ? "All" : m === "project" ? "Projects" : "Hackathons"}
          </button>
        ))}
      </div>
      <div className="mt-4 flex w-fit gap-1 rounded-full border border-line/70 bg-surface/80 p-1 shadow-[var(--shadow-card)]">
        <button
          className={cn("rounded-full px-4 py-1.5 text-[13px] font-medium", tab === "incoming" ? "bg-primary-soft text-primary-deep shadow-sm" : "text-muted hover:text-ink")}
          onClick={() => setTab("incoming")}
        >
          Requests ({incoming.data?.length ?? 0})
        </button>
        <button
          className={cn("rounded-full px-4 py-1.5 text-[13px] font-medium", tab === "matched" ? "bg-primary-soft text-primary-deep shadow-sm" : "text-muted hover:text-ink")}
          onClick={() => setTab("matched")}
        >
          Mutual ({matches.data?.length ?? 0})
        </button>
      </div>

      <div className="mt-6">
        {tab === "incoming" ? (
          incoming.isLoading ? (
            <Spinner />
          ) : !incoming.data?.length ? (
            <Empty title="No incoming builds" body="When someone likes you, you can review their card, resume, and note here." />
          ) : (
            <div className="grid gap-6 lg:grid-cols-2">
              {incoming.data.map((r) => (
                <IncomingCard
                  key={r.swipe_id}
                  swipeId={r.swipe_id}
                  note={r.note}
                  created={r.created_at}
                  score={r.compatibility_score}
                  breakdown={r.score_breakdown}
                  from={r.from}
                  mode={r.mode}
                  contextId={r.context_id}
                />
              ))}
            </div>
          )
        ) : matches.isLoading ? (
          <Spinner />
        ) : !matches.data?.length ? (
          <Empty title="No mutual matches yet" body="Accept a request or wait for someone to build back." />
        ) : (
          <div className="flex flex-col gap-3">
            {matches.data.map((m) => (
              <Card key={m.id} className="flex flex-wrap items-center justify-between gap-3 p-4">
                <div className="flex items-center gap-3">
                  <Avatar src={m.other.avatar_url} name={m.other.full_name} />
                  <div>
                    <Link to={`/people/${m.other.user_id}`} className="font-semibold hover:text-primary-deep">
                      {m.other.full_name}
                    </Link>
                    <div className="text-[12px] text-muted">
                      {m.mode} · {Math.round(m.compatibility_score)}% · {m.my_commitment || "not committed"}
                    </div>
                  </div>
                </div>
                <div className="flex gap-2">
                  {m.conversation_id ? (
                    <Link to={`/chat/${m.conversation_id}`}>
                      <Button size="sm">Open chat</Button>
                    </Link>
                  ) : null}
                  {m.my_commitment !== "committed" ? (
                    <CommitButtons matchId={m.id} />
                  ) : (
                    <span className="text-[12px] font-medium text-sage-deep">Committed</span>
                  )}
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() =>
                      confirm({
                        title: `Unmatch with ${m.other.full_name}?`,
                        body: "Chat will close and you won’t stay matched. This can’t be undone.",
                        confirmLabel: "Unmatch",
                        action: async () => {
                          try {
                            await matchApi.unmatch(m.id);
                            qc.invalidateQueries({ queryKey: ["matches"] });
                            qc.invalidateQueries({ queryKey: ["chat"] });
                            toast("Unmatched", "ok");
                          } catch (e) {
                            toast(e instanceof ApiError ? e.message : "Could not unmatch", "err");
                            throw e;
                          }
                        },
                      })
                    }
                  >
                    Unmatch
                  </Button>
                </div>
              </Card>
            ))}
          </div>
        )}
      </div>
      {dialog}
    </div>
  );
}

function IncomingCard({
  swipeId,
  note,
  created,
  score,
  breakdown,
  from,
  mode,
  contextId,
}: {
  swipeId: number;
  note?: string;
  created: string;
  score: number;
  breakdown?: import("@/types/api").ScoreBreakdown;
  from: import("@/types/api").ProfileCard;
  mode: string;
  contextId?: number;
}) {
  const qc = useQueryClient();
  const toast = useToast();
  const nav = useNavigate();
  const accept = useMutation({
    mutationFn: () => matchApi.accept(swipeId),
    onSuccess: (res) => {
      qc.invalidateQueries({ queryKey: ["requests"] });
      qc.invalidateQueries({ queryKey: ["matches"] });
      qc.invalidateQueries({ queryKey: ["chat"] });
      toast("Matched — opening chat", "ok");
      const cid = res.data.match?.conversation_id;
      if (cid) nav(`/chat/${cid}`);
    },
    onError: (e) => toast(e instanceof ApiError ? e.message : "Could not accept", "err"),
  });
  const reject = useMutation({
    mutationFn: () => matchApi.reject(swipeId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["requests"] });
      toast("Request declined");
    },
  });
  const { confirm, dialog } = useConfirm();
  const isHackathon = mode === "hackathon";
  const hackName = isHackathon && contextId ? from.hackathons?.find((h) => h.id === contextId)?.name : undefined;
  return (
    <Card className="p-6">
      <div className="mb-5 flex items-start justify-between gap-3">
        <div className="flex min-w-0 items-start gap-2.5">
          <span
            className={cn(
              "mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full",
              isHackathon ? "bg-amber-soft text-amber-deep" : "bg-primary-soft text-primary-deep",
            )}
          >
            {isHackathon ? <Trophy size={15} /> : <Sparkles size={15} />}
          </span>
          <div className="min-w-0">
            <div className="text-[14px] font-semibold tracking-tight">
              {isHackathon ? "Hackathon request" : "Project request"}
            </div>
            <p className="mt-0.5 text-[12px] leading-snug text-muted">
              {hackName
                ? `Wants to team up at ${hackName}`
                : isHackathon
                  ? "Wants to team up at a hackathon"
                  : "Wants to team up on a project"}
            </p>
          </div>
        </div>
        <span className="shrink-0 pt-1 text-[12px] text-faint">{relativeTime(created)}</span>
      </div>
      <BuilderCard card={from} score={score} breakdown={breakdown} compact />
      {note ? <p className="mt-4 rounded-2xl bg-inset/70 p-3 text-[13px] italic">“{note}”</p> : null}
      <div className="mt-5 flex gap-2">
        <Button className="flex-1" onClick={() => accept.mutate()} disabled={accept.isPending}>
          Match
        </Button>
        <Button
          variant="secondary"
          onClick={() =>
            confirm({
              title: `Pass on ${from.full_name}?`,
              body: "This build request will be dismissed. They won’t be notified.",
              confirmLabel: "Pass",
              action: () => reject.mutateAsync(),
            })
          }
          disabled={reject.isPending}
        >
          Pass
        </Button>
      </div>
      {dialog}
    </Card>
  );
}

function CommitButtons({ matchId }: { matchId: number }) {
  const qc = useQueryClient();
  const toast = useToast();
  const { confirm, dialog } = useConfirm();
  async function decide(decision: "commit" | "decline") {
    try {
      await matchApi.commit(matchId, { decision });
      qc.invalidateQueries({ queryKey: ["matches"] });
      qc.invalidateQueries({ queryKey: ["profile"] });
      toast(decision === "commit" ? "Commitment saved on your profile" : "Declined quietly", "ok");
    } catch (e) {
      toast(e instanceof ApiError ? e.message : "Could not update", "err");
      throw e;
    }
  }
  return (
    <>
      <Button
        size="sm"
        variant="secondary"
        onClick={() =>
          confirm({
            title: "Commit to this match?",
            body: "This shows on your profile so others know you’re building together.",
            confirmLabel: "Commit",
            variant: "primary",
            action: () => decide("commit"),
          })
        }
      >
        Commit
      </Button>
      <Button
        size="sm"
        variant="ghost"
        onClick={() =>
          confirm({
            title: "Decline this commitment?",
            body: "You can still chat. They won’t see a public commitment from you.",
            confirmLabel: "Decline",
            action: () => decide("decline"),
          })
        }
      >
        Decline
      </Button>
      {dialog}
    </>
  );
}
