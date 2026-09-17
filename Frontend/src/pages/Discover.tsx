import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, ArrowRight, RefreshCw, SlidersHorizontal, Star } from "lucide-react";
import { BuilderCard } from "@/components/BuilderCard";
import { Button } from "@/components/ui/Button";
import { Card, Chip, Empty, Spinner } from "@/components/ui/Card";
import { Field, Input, Select } from "@/components/ui/Field";
import { Modal } from "@/components/ui/Modal";
import { useConfirm } from "@/components/ui/ConfirmDialog";
import { Avatar } from "@/components/ui/Avatar";
import { useMode } from "@/hooks/useMode";
import { useToast } from "@/hooks/useToast";
import { catalogApi, discoveryApi, hackathonApi, matchApi, projectApi } from "@/lib/endpoints";
import { ApiError } from "@/lib/api";
import { cn } from "@/lib/cn";
import { countdown, relativeTime } from "@/lib/format";
import type { DeckCard, DeckFilters } from "@/types/api";

export function DiscoverPage() {
  const qc = useQueryClient();
  const toast = useToast();
  const { confirm, dialog } = useConfirm();
  const { mode, setMode, hackathonId, setHackathonId, projectId, setProjectId, filters, setFilters } = useMode();
  const [index, setIndex] = useState(0);
  const [note, setNote] = useState("");
  const [filterOpen, setFilterOpen] = useState(false);
  const [pitchOpen, setPitchOpen] = useState(false);

  const quotaQ = useQuery({ queryKey: ["quota"], queryFn: async () => (await matchApi.quota()).data });
  const hacksQ = useQuery({ queryKey: ["hackathons", "mine"], queryFn: async () => (await hackathonApi.mine()).data });
  const allHacksQ = useQuery({ queryKey: ["hackathons"], queryFn: async () => (await hackathonApi.list()).data });
  const projectsQ = useQuery({ queryKey: ["projects", "mine"], queryFn: async () => (await projectApi.mine()).data });
  const incomingQ = useQuery({ queryKey: ["requests", "incoming"], queryFn: async () => (await matchApi.incoming()).data });
  const browseQ = useQuery({ queryKey: ["projects"], queryFn: async () => (await projectApi.browse()).data });

  const canFetch = mode === "project" || (mode === "hackathon" && !!hackathonId);
  const deckQ = useQuery({
    queryKey: ["deck", mode, hackathonId, projectId, filters],
    queryFn: async () =>
      (
        await discoveryApi.deck(mode, {
          ...filters,
          hackathon_id: mode === "hackathon" ? hackathonId ?? undefined : undefined,
          project_id: mode === "project" ? projectId ?? undefined : undefined,
        })
      ).data,
    enabled: canFetch,
  });

  const cards = deckQ.data?.cards ?? [];
  const card = cards[index] as DeckCard | undefined;

  useEffect(() => {
    setIndex(0);
  }, [mode, hackathonId, projectId, filters]);

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      const tag = (e.target as HTMLElement | null)?.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      if (e.key === "ArrowLeft") swipe("skip");
      if (e.key === "ArrowRight") swipe("like");
      if (e.key.toLowerCase() === "s") setPitchOpen(true);
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [card, mode, hackathonId, projectId]);

  const swipeMut = useMutation({
    mutationFn: async (action: "like" | "skip" | "super_like") => {
      if (!card) throw new Error("no card");
      return (
        await matchApi.swipe({
          target_id: card.user_id,
          action,
          mode,
          hackathon_id: mode === "hackathon" ? hackathonId ?? undefined : undefined,
          project_id: mode === "project" ? projectId ?? undefined : undefined,
          note: action === "like" || action === "super_like" ? note || undefined : undefined,
        })
      ).data;
    },
    onSuccess: (res, action) => {
      setNote("");
      setPitchOpen(false);
      qc.invalidateQueries({ queryKey: ["quota"] });
      qc.invalidateQueries({ queryKey: ["requests"] });
      if (res.matched) toast(`It's a match with ${card?.full_name}. They’re in Chat.`, "ok");
      else if (action !== "skip") toast("Build sent. They’ll see you in Matches.", "ok");
      if (index < cards.length - 1) setIndex((i) => i + 1);
      else qc.invalidateQueries({ queryKey: ["deck"] });
    },
    onError: (e) => toast(e instanceof ApiError ? e.message : "Could not swipe", "err"),
  });

  function swipe(action: "like" | "skip" | "super_like") {
    if (!card || swipeMut.isPending) return;
    swipeMut.mutate(action);
  }

  const quota = quotaQ.data;
  const likesLeft = quota ? Math.max(0, quota.likes_limit - quota.likes_used) : 0;
  const supersLeft = quota ? Math.max(0, quota.super_likes_limit - quota.super_likes_used) : 0;
  const activeHack = (hacksQ.data ?? []).find((h) => h.id === hackathonId) ?? (allHacksQ.data ?? []).find((h) => h.id === hackathonId);

  return (
    <div>
      <section className="px-4 py-5 sm:px-6">
        <div className="mx-auto flex max-w-[1560px] flex-col gap-3.5">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex flex-wrap items-center gap-2">
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-[12px] font-medium text-muted">Find teammates for</span>
                <div
                  className="flex items-center rounded-full border border-line/70 bg-surface/90 p-1 text-[12px] font-medium shadow-[var(--shadow-card)]"
                  role="group"
                  aria-label="Discovery mode"
                >
                  <button
                    type="button"
                    onClick={() => setMode("project")}
                    className={cn(
                      "rounded-full px-2.5 py-1",
                      mode === "project" ? "bg-primary-soft font-semibold text-primary-deep shadow-sm" : "text-muted hover:text-ink",
                    )}
                  >
                    a project
                  </button>
                  <button
                    type="button"
                    onClick={() => setMode("hackathon")}
                    className={cn(
                      "flex items-center gap-1.5 rounded-full px-2.5 py-1",
                      mode === "hackathon" ? "bg-primary-soft font-semibold text-primary-deep shadow-sm" : "text-muted hover:text-ink",
                    )}
                  >
                    {mode === "hackathon" ? <span className="h-1.5 w-1.5 rounded-full bg-primary" /> : null}
                    a hackathon
                  </button>
                </div>
              </div>
              {mode === "hackathon" ? (
                <select
                  className="h-9 rounded-full border border-line/80 bg-surface px-3 text-[13px] font-semibold shadow-[var(--shadow-card)]"
                  value={hackathonId ?? ""}
                  onChange={(e) => setHackathonId(e.target.value ? Number(e.target.value) : null)}
                  aria-label="Hackathon to recruit for"
                >
                  <option value="">Select a hackathon</option>
                  {(allHacksQ.data ?? []).map((h) => (
                    <option key={h.id} value={h.id}>
                      {h.name}
                      {h.joined ? "" : " (join first)"}
                    </option>
                  ))}
                </select>
              ) : (
                <select
                  className="h-9 rounded-full border border-line/80 bg-surface px-3 text-[13px] font-semibold shadow-[var(--shadow-card)]"
                  value={projectId ?? ""}
                  onChange={(e) => setProjectId(e.target.value ? Number(e.target.value) : null)}
                  aria-label="Project to recruit for"
                >
                  <option value="">Any project context</option>
                  {(projectsQ.data ?? []).map((p) => (
                    <option key={p.id} value={p.id}>
                      Recruit for: {p.title}
                    </option>
                  ))}
                </select>
              )}
              {activeHack ? (
                <span className="rounded-full border border-line/70 bg-surface px-2.5 py-0.5 text-[11px] font-medium text-muted">
                  {countdown(activeHack.starts_at)}
                </span>
              ) : null}
            </div>
            <div className="flex items-center gap-3 rounded-full border border-line/70 bg-surface/90 px-4 py-1.5 text-[13px] shadow-[var(--shadow-card)]">
              <span className="font-semibold tracking-tight">
                {likesLeft}/{quota?.likes_limit ?? "–"} Builds
              </span>
              <span className="text-[12px] text-faint">remaining today</span>
              <span className="h-1 w-1 rounded-full bg-line" />
              <span className="text-[12px] font-semibold text-amber-deep">{supersLeft} Superbuilds</span>
            </div>
          </div>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <button
              onClick={() => setFilterOpen(true)}
              className="inline-flex h-9 items-center gap-1.5 rounded-full border border-line/80 bg-surface px-3.5 text-[12px] font-medium shadow-[var(--shadow-card)] hover:bg-inset"
            >
              <SlidersHorizontal size={15} /> Filters
              {Object.values(filters).some((v) => (Array.isArray(v) ? v.length : v)) ? (
                <Chip tone="primary">on</Chip>
              ) : null}
            </button>
            <div className="flex items-center gap-2 text-[12px] text-faint">
              <span>Queue: {deckQ.data?.remaining ?? cards.length} profiles</span>
              <button
                className="rounded-full border border-line/80 p-1.5 hover:bg-inset"
                onClick={() => qc.invalidateQueries({ queryKey: ["deck"] })}
                aria-label="Refresh deck"
              >
                <RefreshCw size={14} />
              </button>
            </div>
          </div>
        </div>
      </section>

      <div className="grid grid-cols-1 gap-8 px-4 py-8 sm:px-6 lg:grid-cols-12">
        <div className="lg:col-span-8">
          {!canFetch ? (
            <Empty
              title="Join a hackathon to browse this mode"
              body="Hackathon discovery is scoped to people attending the same event. Pick one you joined, or join from the Hackathons tab."
              action={
                <Link to="/hackathons">
                  <Button>Browse hackathons</Button>
                </Link>
              }
            />
          ) : deckQ.isLoading ? (
            <Spinner label="Building your deck…" />
          ) : deckQ.isError ? (
            <Empty
              title="Couldn’t load the deck"
              body={deckQ.error instanceof ApiError ? deckQ.error.message : "Try completing your profile or joining the event."}
              action={
                <Button variant="secondary" onClick={() => deckQ.refetch()}>
                  Retry
                </Button>
              }
            />
          ) : !card ? (
            <Empty
              title="You’re caught up"
              body="No more builders match these filters. Loosen filters, switch mode, or check back after people join."
              action={
                <Button variant="secondary" onClick={() => setFilterOpen(true)}>
                  Adjust filters
                </Button>
              }
            />
          ) : (
            <div className="relative">
              <div className="pointer-events-none absolute -top-2 right-4 left-4 h-5 rounded-[1.35rem] border border-line/70 bg-inset/80 opacity-70" />
              <div className="pointer-events-none absolute -top-1 right-2 left-2 h-4 rounded-[1.35rem] border border-line/80 bg-recessed/90 opacity-90" />
              <Card className="relative p-6 sm:p-10">
                <BuilderCard card={card} score={card.compatibility_score} breakdown={card.score_breakdown} />
                <div className="mt-8 flex flex-wrap items-center justify-between gap-3 border-t border-line/70 pt-6">
                  <Button variant="secondary" onClick={() => swipe("skip")} disabled={swipeMut.isPending}>
                    <ArrowLeft size={16} /> Skip
                  </Button>
                  <Button variant="amber" onClick={() => setPitchOpen(true)} disabled={swipeMut.isPending || supersLeft <= 0}>
                    <Star size={16} /> Superbuild
                  </Button>
                  <Button className="min-w-[180px] flex-1 sm:flex-none" onClick={() => swipe("like")} disabled={swipeMut.isPending || likesLeft <= 0}>
                    Build with {card.full_name.split(" ")[0]} <ArrowRight size={16} />
                  </Button>
                </div>
              </Card>
              <div className="mt-3 flex justify-between px-2 text-[11px] text-faint">
                <span>
                  <kbd className="rounded-md border border-line/80 bg-surface px-1.5">←</kbd> Pass ·{" "}
                  <kbd className="rounded-md border border-line/80 bg-surface px-1.5">S</kbd> Superbuild ·{" "}
                  <kbd className="rounded-md border border-line/80 bg-surface px-1.5">→</kbd> Build
                </span>
                <span>
                  Candidate {index + 1} of {cards.length}
                  {cards[index + 1] ? ` · Next: ${cards[index + 1].full_name}` : ""}
                </span>
              </div>
            </div>
          )}
        </div>

        <aside className="flex flex-col gap-6 lg:col-span-4">
          <Card>
            <div className="mb-4 flex items-center justify-between">
              <h3 className="text-[15px] font-bold">Match requests</h3>
              <span className="rounded-full bg-primary-soft px-2 py-0.5 text-[11px] font-semibold text-primary-deep">
                {incomingQ.data?.length ?? 0} inbound
              </span>
            </div>
            {!incomingQ.data?.length ? (
              <p className="text-[13px] text-muted">When someone builds with you, they’ll land here.</p>
            ) : (
              <div className="flex flex-col gap-3">
                {incomingQ.data.slice(0, 3).map((r) => (
                  <div key={r.swipe_id} className="rounded-2xl border border-line/80 bg-inset/40 p-3">
                    <div className="flex items-center gap-2">
                      <Avatar src={r.from.avatar_url} name={r.from.full_name} size="sm" />
                      <div className="min-w-0">
                        <div className="truncate text-[13px] font-semibold">{r.from.full_name}</div>
                        <div className="text-[11px] text-sage-deep">{Math.round(r.compatibility_score)}% · {relativeTime(r.created_at)}</div>
                      </div>
                    </div>
                    {r.note ? <p className="mt-2 text-[12px] italic text-muted">“{r.note}”</p> : null}
                    <div className="mt-2 flex gap-2">
                      <Button size="sm" className="flex-1" onClick={() => matchApi.accept(r.swipe_id).then(() => qc.invalidateQueries())}>
                        Accept
                      </Button>
                      <Button
                        size="sm"
                        variant="secondary"
                        onClick={() =>
                          confirm({
                            title: `Decline ${r.from.full_name}?`,
                            body: "This build request will be dismissed. They won’t be notified.",
                            confirmLabel: "Decline",
                            action: async () => {
                              await matchApi.reject(r.swipe_id);
                              qc.invalidateQueries();
                            },
                          })
                        }
                      >
                        Decline
                      </Button>
                    </div>
                  </div>
                ))}
                <Link to="/matches" className="text-[12px] font-semibold text-primary-deep">
                  Open Matches →
                </Link>
              </div>
            )}
          </Card>

          <Card className="bg-inset/50">
            <div className="mb-3 text-[10px] font-semibold uppercase tracking-[0.08em] text-faint">Open projects</div>
            {(browseQ.data ?? []).slice(0, 3).map((p) => (
              <Link
                key={p.id}
                to={`/projects/${p.id}`}
                className="mb-2 block rounded-2xl border border-line/80 bg-surface p-3 last:mb-0 hover:border-line-strong"
              >
                <div className="flex justify-between gap-2">
                  <h4 className="text-[13px] font-bold">{p.title}</h4>
                  <span className="text-[10px] font-medium uppercase tracking-wide text-faint">{p.stage}</span>
                </div>
                <p className="mt-1 line-clamp-2 text-[12px] text-muted">{p.description}</p>
              </Link>
            ))}
            {!browseQ.data?.length ? <p className="text-[13px] text-muted">No open projects yet.</p> : null}
          </Card>
        </aside>
      </div>

      <FilterModal
        open={filterOpen}
        onClose={() => setFilterOpen(false)}
        value={filters}
        onApply={(f) => {
          setFilters(f);
          setFilterOpen(false);
        }}
      />

      <Modal open={pitchOpen} onClose={() => setPitchOpen(false)} title="Add a note with this Superbuild">
        <p className="mb-3 text-[13px] text-muted">Optional — a short pitch helps the other person decide. Superbuilds are limited each week.</p>
        <textarea
          className="min-h-[100px] w-full rounded-2xl border border-line/80 bg-inset/50 p-3 text-[14px] outline-none focus:border-primary focus:bg-surface"
          maxLength={500}
          value={note}
          onChange={(e) => setNote(e.target.value)}
          placeholder="Why you want to build together…"
        />
        <div className="mt-4 flex justify-end gap-2">
          <Button variant="ghost" onClick={() => setPitchOpen(false)}>
            Cancel
          </Button>
          <Button variant="amber" onClick={() => swipe("super_like")} disabled={swipeMut.isPending}>
            Send Superbuild
          </Button>
        </div>
      </Modal>
      {dialog}
    </div>
  );
}

function FilterModal({
  open,
  onClose,
  value,
  onApply,
}: {
  open: boolean;
  onClose: () => void;
  value: DeckFilters;
  onApply: (f: DeckFilters) => void;
}) {
  const [draft, setDraft] = useState<DeckFilters>(value);
  const skills = useQuery({ queryKey: ["catalog", "skills"], queryFn: async () => (await catalogApi.skills()).data, enabled: open });
  const roles = useQuery({ queryKey: ["catalog", "roles"], queryFn: async () => (await catalogApi.roles()).data, enabled: open });
  const interests = useQuery({
    queryKey: ["catalog", "interests"],
    queryFn: async () => (await catalogApi.interests()).data,
    enabled: open,
  });

  function toggle(key: "skill_ids" | "role_ids" | "interest_ids", id: number) {
    const cur = draft[key] ?? [];
    setDraft({ ...draft, [key]: cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id] });
  }

  return (
    <Modal open={open} onClose={onClose} title="Smart filters" wide>
      <div className="flex flex-col gap-4">
        <Field label="They…">
          <Select
            value={draft.project_intent ?? ""}
            onChange={(e) => setDraft({ ...draft, project_intent: e.target.value || undefined })}
          >
            <option value="">Anyone</option>
            <option value="want_project">Want a project</option>
            <option value="have_project">Have a project</option>
          </Select>
        </Field>
        <Field label="Experience">
          <Select
            value={draft.experience?.[0] ?? ""}
            onChange={(e) => setDraft({ ...draft, experience: e.target.value ? [e.target.value] : undefined })}
          >
            <option value="">Any</option>
            <option value="beginner">Beginner</option>
            <option value="intermediate">Intermediate</option>
            <option value="advanced">Advanced</option>
            <option value="expert">Expert</option>
          </Select>
        </Field>
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="City">
            <Input value={draft.city ?? ""} onChange={(e) => setDraft({ ...draft, city: e.target.value || undefined })} />
          </Field>
          <Field label="Country">
            <Input value={draft.country ?? ""} onChange={(e) => setDraft({ ...draft, country: e.target.value || undefined })} />
          </Field>
        </div>
        <label className="flex items-center gap-2 text-[14px]">
          <input
            type="checkbox"
            checked={!!draft.remote_only}
            onChange={(e) => setDraft({ ...draft, remote_only: e.target.checked || undefined })}
          />
          Remote only
        </label>
        <Multi label="Roles" items={roles.data ?? []} selected={draft.role_ids ?? []} onToggle={(id) => toggle("role_ids", id)} />
        <Multi label="Skills" items={skills.data ?? []} selected={draft.skill_ids ?? []} onToggle={(id) => toggle("skill_ids", id)} />
        <Multi
          label="Interests"
          items={interests.data ?? []}
          selected={draft.interest_ids ?? []}
          onToggle={(id) => toggle("interest_ids", id)}
        />
        <div className="flex justify-between">
          <Button variant="ghost" onClick={() => setDraft({})}>
            Clear
          </Button>
          <Button onClick={() => onApply(draft)}>Apply filters</Button>
        </div>
      </div>
    </Modal>
  );
}

function Multi({
  label,
  items,
  selected,
  onToggle,
}: {
  label: string;
  items: { id: number; name: string }[];
  selected: number[];
  onToggle: (id: number) => void;
}) {
  return (
    <div>
      <div className="mb-2 text-[12px] font-semibold">{label}</div>
      <div className="flex max-h-28 flex-wrap gap-1.5 overflow-y-auto">
        {items.map((i) => (
          <button
            key={i.id}
            type="button"
            onClick={() => onToggle(i.id)}
            className={`rounded-full border px-2.5 py-0.5 text-[11px] font-medium ${selected.includes(i.id) ? "border-transparent bg-primary-soft text-primary-deep" : "border-line/80 text-muted"}`}
          >
            {i.name}
          </button>
        ))}
      </div>
    </div>
  );
}
