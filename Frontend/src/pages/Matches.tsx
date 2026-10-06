import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Flag, Github, Globe, Linkedin, MessageCircle, Sparkles, Trophy } from "lucide-react";
import { ScoreBar } from "@/components/BuilderCard";
import { ProfilePreview } from "@/components/ProfilePreview";
import { ReportDialog } from "@/components/ReportDialog";
import { Button } from "@/components/ui/Button";
import { Card, Chip, Empty, Spinner } from "@/components/ui/Card";
import { Avatar } from "@/components/ui/Avatar";
import { ResumeLink } from "@/components/ResumeLink";
import { matchApi } from "@/lib/endpoints";
import { PROFILE_MEDIA_ENABLED } from "@/lib/config";
import { cardHasResume } from "@/lib/media";
import { experienceLabel, relativeTime } from "@/lib/format";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";
import { cn } from "@/lib/cn";
import { useConfirm } from "@/components/ui/ConfirmDialog";
import type { IncomingRequest, MatchView } from "@/types/api";

export function MatchesPage() {
  const [tab, setTab] = useState<"incoming" | "matched">("incoming");
  const [mode, setMode] = useState("");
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
      <h1 className="text-[22px] font-semibold tracking-tight">Inbox</h1>
      <p className="mt-1 max-w-xl text-[14px] text-muted">
        Incoming requests to team up, plus people you’ve already matched with.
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
            <div className="flex max-w-5xl flex-col gap-4">
              {incoming.data.map((r) => (
                <IncomingCard key={r.swipe_id} request={r} />
              ))}
            </div>
          )
        ) : matches.isLoading ? (
          <Spinner />
        ) : !matches.data?.length ? (
          <Empty title="No mutual matches yet" body="Accept a request or wait for someone to build back." />
        ) : (
          <div className="flex max-w-5xl flex-col gap-4">
            {matches.data.map((m) => (
              <MutualCard key={m.id} match={m} />
            ))}
          </div>
        )}
      </div>
    </div>
  );
}

function nameButtonClass(extra?: string) {
  return cn("text-left font-semibold tracking-tight text-ink hover:text-primary-deep", extra);
}

function MutualCard({ match: m }: { match: MatchView }) {
  const qc = useQueryClient();
  const toast = useToast();
  const { confirm, dialog } = useConfirm();
  const [preview, setPreview] = useState(false);
  const isHackathon = m.mode === "hackathon";
  const committed = m.my_commitment === "committed";
  const loc = [m.other.location_city, m.other.location_country].filter(Boolean).join(", ");
  const hackName =
    isHackathon && m.context_id ? m.other.hackathons?.find((h) => h.id === m.context_id)?.name : undefined;

  async function unmatch() {
    try {
      await matchApi.unmatch(m.id);
      qc.invalidateQueries({ queryKey: ["matches"] });
      qc.invalidateQueries({ queryKey: ["chat"] });
      toast("Unmatched", "ok");
    } catch (e) {
      toast(e instanceof ApiError ? e.message : "Could not unmatch", "err");
      throw e;
    }
  }

  async function commit() {
    try {
      await matchApi.commit(m.id, { decision: "commit" });
      qc.invalidateQueries({ queryKey: ["matches"] });
      qc.invalidateQueries({ queryKey: ["profile"] });
      toast("Commitment saved on your profile", "ok");
    } catch (e) {
      toast(e instanceof ApiError ? e.message : "Could not update", "err");
      throw e;
    }
  }

  return (
    <Card className="p-5 sm:px-6 sm:py-5">
      <div className="flex flex-col gap-5 sm:flex-row sm:items-stretch sm:justify-between sm:gap-8">
        <div className="flex min-w-0 items-start gap-4">
          <button type="button" onClick={() => setPreview(true)} className="shrink-0" aria-label={`View ${m.other.full_name}`}>
            <Avatar src={m.other.avatar_url} name={m.other.full_name} size="lg" />
          </button>
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <button type="button" onClick={() => setPreview(true)} className={nameButtonClass("text-[17px]")}>
                {m.other.full_name}
              </button>
              {m.other.is_pro ? <Chip tone="primary">PRO</Chip> : null}
            </div>
            {m.other.headline ? (
              <p className="mt-0.5 truncate text-[13px] leading-snug text-muted">{m.other.headline}</p>
            ) : loc ? (
              <p className="mt-0.5 text-[13px] leading-snug text-muted">{loc}</p>
            ) : null}
            <div className="mt-2.5 flex flex-wrap items-center gap-1.5">
              <Chip tone={isHackathon ? "amber" : "primary"}>
                {isHackathon ? <Trophy size={12} /> : <Sparkles size={12} />}
                {hackName ?? (isHackathon ? "Hackathon" : "Project")}
              </Chip>
              <Chip>{Math.round(m.compatibility_score)}% match</Chip>
              {committed ? <Chip tone="sage">Committed</Chip> : null}
            </div>
            <p className="mt-2 text-[12px] text-faint">Matched {relativeTime(m.created_at)}</p>
          </div>
        </div>

        <div className="flex w-full shrink-0 flex-col justify-center gap-2 sm:w-[12rem] sm:border-l sm:border-line/70 sm:pl-6">
          {m.conversation_id ? (
            <Link
              to={`/chat/${m.conversation_id}`}
              className="inline-flex h-9 w-full items-center justify-center gap-2 rounded-full bg-primary text-[13px] font-semibold text-on-primary shadow-[0_10px_22px_-10px_rgba(240,109,42,0.7)] duration-200 ease-out hover:bg-primary-hover hover:shadow-[0_14px_28px_-12px_rgba(240,109,42,0.78)] active:scale-[0.98]"
            >
              <MessageCircle size={15} /> Open chat
            </Link>
          ) : null}
          {!committed ? (
            <Button
              size="sm"
              variant="secondary"
              className="w-full"
              onClick={() =>
                confirm({
                  title: "Commit to this match?",
                  body: "This shows on your profile so others know you’re building together.",
                  confirmLabel: "Commit",
                  variant: "primary",
                  action: commit,
                })
              }
            >
              Commit
            </Button>
          ) : null}
          <Button
            size="sm"
            variant="ghost"
            className="w-full text-muted hover:text-danger"
            onClick={() =>
              confirm({
                title: `Unmatch with ${m.other.full_name}?`,
                body: "Chat will close and you won’t stay matched. This can’t be undone.",
                confirmLabel: "Unmatch",
                action: unmatch,
              })
            }
          >
            Unmatch
          </Button>
        </div>
      </div>
      {dialog}
      <ProfilePreview open={preview} onClose={() => setPreview(false)} card={m.other} />
    </Card>
  );
}

function IncomingCard({ request: r }: { request: IncomingRequest }) {
  const qc = useQueryClient();
  const toast = useToast();
  const nav = useNavigate();
  const [preview, setPreview] = useState(false);
  const [report, setReport] = useState(false);
  const from = r.from;
  const accept = useMutation({
    mutationFn: () => matchApi.accept(r.swipe_id),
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
    mutationFn: () => matchApi.reject(r.swipe_id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["requests"] });
      toast("Request declined");
    },
  });
  const { confirm, dialog } = useConfirm();
  const isHackathon = r.mode === "hackathon";
  const loc = [from.location_city, from.location_country].filter(Boolean).join(", ");
  const hackName =
    isHackathon && r.context_id ? from.hackathons?.find((h) => h.id === r.context_id)?.name : undefined;
  const hasLinks = Boolean(
    (PROFILE_MEDIA_ENABLED && cardHasResume(from)) || from.github_url || from.linkedin_url || from.portfolio_url,
  );

  return (
    <Card className="p-5 sm:px-6 sm:py-5">
      <div className="flex flex-col gap-5 lg:flex-row lg:items-stretch lg:justify-between lg:gap-8">
        <div className="min-w-0 flex-1">
          <div className="flex min-w-0 items-start gap-4">
            <button type="button" onClick={() => setPreview(true)} className="shrink-0" aria-label={`View ${from.full_name}`}>
              <Avatar src={from.avatar_url} name={from.full_name} size="lg" />
            </button>
            <div className="min-w-0">
              <div className="flex flex-wrap items-center gap-2">
                <button type="button" onClick={() => setPreview(true)} className={nameButtonClass("text-[17px]")}>
                  {from.full_name}
                </button>
                {from.is_pro ? <Chip tone="primary">PRO</Chip> : null}
              </div>
              {from.headline ? (
                <p className="mt-0.5 truncate text-[13px] leading-snug text-muted">{from.headline}</p>
              ) : loc ? (
                <p className="mt-0.5 text-[13px] leading-snug text-muted">{loc}</p>
              ) : null}
              <div className="mt-2.5 flex flex-wrap items-center gap-1.5">
                <Chip tone={isHackathon ? "amber" : "primary"}>
                  {isHackathon ? <Trophy size={12} /> : <Sparkles size={12} />}
                  {hackName ?? (isHackathon ? "Hackathon" : "Project")}
                </Chip>
                <Chip>{experienceLabel(from.experience_level)}</Chip>
                {loc ? <Chip>{loc}{from.is_remote_ok ? " · remote ok" : ""}</Chip> : null}
              </div>
              <p className="mt-2 text-[12px] text-faint">
                {hackName
                  ? `Wants to team up at ${hackName}`
                  : isHackathon
                    ? "Wants to team up at a hackathon"
                    : "Wants to team up on a project"}
                {r.created_at ? ` · ${relativeTime(r.created_at)}` : ""}
              </p>
            </div>
          </div>

          <div className="mt-4">
            <ScoreBar score={r.compatibility_score} breakdown={r.score_breakdown} compact />
          </div>

          {from.bio ? (
            <blockquote className="hand-note mt-4 line-clamp-3 min-w-0 max-w-full overflow-hidden rounded-r-xl border-l-2 border-primary-deep bg-amber-soft/60 py-2 pl-4 pr-3 text-[14px] leading-relaxed break-words text-ink [overflow-wrap:anywhere]">
              {from.bio}
            </blockquote>
          ) : null}

          {from.roles?.length || from.skills?.length ? (
            <div className="mt-4 flex flex-wrap gap-1.5">
              {from.roles?.map((role) => (
                <Chip key={`role-${role.id}`} tone="primary">
                  {role.name}
                </Chip>
              ))}
              {from.skills?.slice(0, 6).map((skill) => (
                <Chip key={`skill-${skill.id}`}>#{skill.name}</Chip>
              ))}
            </div>
          ) : null}

          {r.note ? (
            <p className="mt-4 rounded-2xl bg-inset/70 px-3.5 py-2.5 text-[13px] leading-snug italic text-ink">
              “{r.note}”
            </p>
          ) : null}

          {hasLinks ? (
            <div className="mt-4 flex flex-wrap items-center gap-2">
              {PROFILE_MEDIA_ENABLED && cardHasResume(from) ? (
                <ResumeLink
                  userId={from.user_id}
                  legacyUrl={from.resume_url}
                  className="inline-flex h-8 items-center rounded-full border border-line/80 bg-surface px-3 text-[12px] font-medium hover:bg-inset disabled:opacity-60"
                >
                  View resume
                </ResumeLink>
              ) : null}
              {from.github_url ? (
                <a
                  href={from.github_url}
                  target="_blank"
                  rel="noreferrer"
                  className="rounded-full border border-line/80 p-1.5 text-muted hover:bg-inset hover:text-ink"
                >
                  <Github size={15} />
                </a>
              ) : null}
              {from.linkedin_url ? (
                <a
                  href={from.linkedin_url}
                  target="_blank"
                  rel="noreferrer"
                  className="rounded-full border border-line/80 p-1.5 text-muted hover:bg-inset hover:text-ink"
                >
                  <Linkedin size={15} />
                </a>
              ) : null}
              {from.portfolio_url ? (
                <a
                  href={from.portfolio_url}
                  target="_blank"
                  rel="noreferrer"
                  className="rounded-full border border-line/80 p-1.5 text-muted hover:bg-inset hover:text-ink"
                >
                  <Globe size={15} />
                </a>
              ) : null}
            </div>
          ) : null}
        </div>

        <div className="relative flex w-full shrink-0 flex-col justify-center gap-2 sm:flex-row lg:w-[12rem] lg:flex-col lg:border-l lg:border-line/70 lg:pl-6">
          <Button className="w-full sm:flex-1 lg:flex-none" size="sm" onClick={() => accept.mutate()} disabled={accept.isPending}>
            Match
          </Button>
          <Button
            className="w-full sm:flex-1 lg:flex-none"
            size="sm"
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
          <button
            type="button"
            onClick={() => setReport(true)}
            className="inline-flex items-center gap-1 self-end text-[12px] text-muted hover:text-danger sm:basis-full sm:justify-end lg:absolute lg:bottom-0 lg:right-0 lg:basis-auto"
          >
            <Flag size={14} /> Report
          </button>
        </div>
      </div>
      {dialog}
      <ReportDialog userId={from.user_id} open={report} onClose={() => setReport(false)} />
      <ProfilePreview open={preview} onClose={() => setPreview(false)} card={from} />
    </Card>
  );
}

