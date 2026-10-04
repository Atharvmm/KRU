import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Plus, Send } from "lucide-react";
import { Avatar } from "@/components/ui/Avatar";
import { Button } from "@/components/ui/Button";
import { Empty, Spinner } from "@/components/ui/Card";
import { Field, Input } from "@/components/ui/Field";
import { Modal } from "@/components/ui/Modal";
import { useConfirm } from "@/components/ui/ConfirmDialog";
import { chatApi, matchApi } from "@/lib/endpoints";
import { useAuth } from "@/hooks/useAuth";
import { useChatSocket } from "@/hooks/useChatSocket";
import { useToast } from "@/hooks/useToast";
import { relativeTime } from "@/lib/format";
import { cn } from "@/lib/cn";
import { ApiError } from "@/lib/api";
import type { Conversation } from "@/types/api";

export function ChatPage() {
  const { conversationId } = useParams();
  const { user } = useAuth();
  const [mode, setMode] = useState("");
  const [rules, setRules] = useState(false);
  const [groupOpen, setGroupOpen] = useState(false);
  const list = useQuery({
    queryKey: ["chat", "conversations", mode],
    queryFn: async () => (await chatApi.conversations(undefined, mode || undefined)).data,
  });
  const pending = (list.data ?? []).filter((c) => c.my_status === "pending");
  const active = (list.data ?? []).filter((c) => c.my_status !== "pending");
  const selected = Number(conversationId) || active[0]?.id;

  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
    <div className="grid min-h-0 flex-1 grid-rows-[minmax(0,38%)_minmax(0,1fr)] overflow-hidden lg:grid-cols-[340px_minmax(0,1fr)] lg:grid-rows-1">
      <aside className="flex min-h-0 flex-col overflow-hidden border-b border-line/70 bg-surface/40 lg:border-r lg:border-b-0">
        <div className="flex shrink-0 items-center justify-between px-4 py-4">
          <h1 className="text-[16px] font-semibold">Chat</h1>
          <div className="flex gap-1">
            <Button size="sm" variant="ghost" onClick={() => setRules(true)}>
              Rules
            </Button>
            <Button size="sm" variant="secondary" onClick={() => setGroupOpen(true)} aria-label="New group">
              <Plus size={16} />
            </Button>
          </div>
        </div>
        <div className="flex shrink-0 gap-1 px-3 pb-3">
          {["", "project", "hackathon"].map((m) => (
            <button
              key={m || "all"}
              onClick={() => setMode(m)}
              className={cn(
                "rounded-full border px-2.5 py-1 text-[11px] font-medium",
                mode === m ? "border-transparent bg-primary-soft text-primary-deep" : "border-line/80 text-muted hover:bg-inset",
              )}
            >
              {m || "All"}
            </button>
          ))}
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain">
          {pending.length ? (
            <div className="px-3 pb-2">
              <div className="mb-1 text-[10px] font-semibold uppercase tracking-[0.08em] text-faint">Invites</div>
              {pending.map((c) => (
                <InviteRow key={c.id} conv={c} />
              ))}
            </div>
          ) : null}
          {list.isLoading ? <Spinner /> : null}
          {!active.length && !list.isLoading ? (
            <p className="px-4 py-8 text-center text-[13px] text-muted">Matches open a thread here.</p>
          ) : null}
          {active.map((c) => (
            <Link
              key={c.id}
              to={`/chat/${c.id}`}
              className={cn("flex items-center gap-3 px-4 py-3 hover:bg-recessed/70", selected === c.id && "bg-recessed/80")}
            >
              <Avatar src={other(c, user?.id)?.avatar_url} name={titleOf(c, user?.id)} size="sm" className="rounded-full" />
              <div className="min-w-0 flex-1">
                <div className="flex justify-between gap-2">
                  <span className="truncate text-[14px] font-semibold">{titleOf(c, user?.id)}</span>
                  <span className="shrink-0 text-[10px] text-faint">{relativeTime(c.last_message_at)}</span>
                </div>
              <div className="truncate text-[12px] text-muted">
                {c.last_message?.type === "system" && c.last_message.body.startsWith("You matched!")
                  ? "New match"
                  : (c.last_message?.body ?? c.match_mode ?? c.type)}
              </div>
              </div>
              {c.unread_count > 0 ? (
                <span className="rounded-full bg-primary px-1.5 text-[10px] font-bold text-on-primary">{c.unread_count}</span>
              ) : null}
            </Link>
          ))}
        </div>
      </aside>
      <section className="flex min-h-0 min-w-0 flex-col overflow-hidden">
        {selected ? (
          <Thread id={selected} />
        ) : (
          <div className="flex min-h-0 flex-1 items-center justify-center p-6">
            <Empty title="Pick a conversation" />
          </div>
        )}
      </section>
    </div>
      <Modal open={rules} onClose={() => setRules(false)} title="Chat rules">
        <ul className="list-disc space-y-2 pl-5 text-[14px] leading-6 text-muted">
          <li>Keep the conversation about the work. Be direct and kind.</li>
          <li>Don’t share personal contact details until you trust the other person.</li>
          <li>No harassment, spam, or recruiting for unrelated jobs.</li>
          <li>If something feels off, use Report on their profile and leave the chat.</li>
        </ul>
      </Modal>
      <CreateGroup open={groupOpen} onClose={() => setGroupOpen(false)} />
    </div>
  );
}

function other(c: Conversation, me?: number) {
  return c.participants.find((p) => p.user_id !== me);
}
function titleOf(c: Conversation | undefined, me?: number) {
  if (!c) return "Conversation";
  if (c.title) return c.title;
  return other(c, me)?.full_name ?? "Conversation";
}

function InviteRow({ conv }: { conv: Conversation }) {
  const qc = useQueryClient();
  const { confirm, dialog } = useConfirm();
  return (
    <div className="mb-2 rounded-2xl border border-line/80 bg-surface p-3">
      <div className="text-[13px] font-semibold">{conv.title ?? "Group invite"}</div>
      <div className="mt-2 flex gap-2">
        <Button
          size="sm"
          onClick={async () => {
            await chatApi.respond(conv.id, true);
            qc.invalidateQueries({ queryKey: ["chat"] });
          }}
        >
          Join
        </Button>
        <Button
          size="sm"
          variant="secondary"
          onClick={() =>
            confirm({
              title: "Decline this invite?",
              body: "You won’t join this group chat.",
              confirmLabel: "Decline",
              action: async () => {
                await chatApi.respond(conv.id, false);
                qc.invalidateQueries({ queryKey: ["chat"] });
              },
            })
          }
        >
          Decline
        </Button>
      </div>
      {dialog}
    </div>
  );
}

function Thread({ id }: { id: number }) {
  const { user } = useAuth();
  const qc = useQueryClient();
  const toast = useToast();
  const nav = useNavigate();
  const sock = useChatSocket();
  const { confirm, dialog } = useConfirm();
  const [text, setText] = useState("");
  const bottom = useRef<HTMLDivElement>(null);
  const conv = useQuery({ queryKey: ["chat", "conv", id], queryFn: async () => (await chatApi.get(id)).data });
  const msgs = useQuery({ queryKey: ["chat", "messages", id], queryFn: async () => (await chatApi.messages(id)).data });
  const prompts = useQuery({ queryKey: ["chat", "prompts"], queryFn: async () => (await chatApi.prompts()).data });
  const matchId = conv.data?.match_id;
  // The API pages newest-first. Chat reads top-to-bottom, so keep chronological order.
  const ordered = useMemo(
    () => [...(msgs.data ?? [])].sort((a, b) => a.id - b.id),
    [msgs.data],
  );

  useEffect(() => {
    bottom.current?.scrollIntoView({ behavior: "smooth" });
    const last = ordered[ordered.length - 1];
    if (last) {
      chatApi.read(id, last.id).catch(() => {});
      sock.read(id, last.id);
      qc.invalidateQueries({ queryKey: ["chat", "conversations"] });
    }
  }, [ordered, id, sock, qc]);

  async function send(e?: FormEvent, body?: string, type?: string) {
    e?.preventDefault();
    const payload = (body ?? text).trim();
    if (!payload) return;
    setText("");
    if (!sock.send(id, payload)) {
      try {
        await chatApi.send(id, payload, type);
        qc.invalidateQueries({ queryKey: ["chat", "messages", id] });
      } catch (err) {
        toast(err instanceof ApiError ? err.message : "Could not send", "err");
      }
    }
  }

  const name = titleOf(conv.data, user?.id);
  const isMatchWelcome = (m: { type: string; body: string }) =>
    m.type === "system" && m.body.startsWith("You matched!");
  // Legacy rows that were stored as messages — treat as empty-state note, not chat history.
  const messages = ordered.filter((m) => !isMatchWelcome(m));
  const hasUserMessages = messages.some((m) => m.type !== "system");
  const showMatchNote = Boolean(conv.data?.match_id) && !hasUserMessages;

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <header className="flex shrink-0 flex-wrap items-center justify-between gap-x-3 gap-y-2 border-b border-line/70 px-4 py-3">
        <div className="min-w-0">
          <div className="truncate font-semibold">{name}</div>
          <div className="truncate text-[12px] capitalize text-muted">{conv.data?.match_mode || conv.data?.type}</div>
        </div>
        <div className="flex max-w-full flex-wrap items-center justify-end gap-1.5">
          {matchId ? <CommitBar matchId={matchId} /> : null}
          {matchId ? (
            <Button
              size="sm"
              variant="ghost"
              onClick={() =>
                confirm({
                  title: `Unmatch with ${name}?`,
                  body: "This chat will close and you won’t stay matched. This can’t be undone.",
                  confirmLabel: "Unmatch",
                  action: async () => {
                    try {
                      await matchApi.unmatch(matchId);
                      qc.invalidateQueries({ queryKey: ["matches"] });
                      qc.invalidateQueries({ queryKey: ["chat"] });
                      toast("Unmatched", "ok");
                      nav("/chat");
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
          ) : conv.data && conv.data.type !== "direct" ? (
            <Button
              size="sm"
              variant="ghost"
              onClick={() =>
                confirm({
                  title: "Leave this chat?",
                  body: "You’ll be removed from the conversation. Others will stay.",
                  confirmLabel: "Leave chat",
                  action: async () => {
                    try {
                      await chatApi.leave(id);
                      qc.invalidateQueries({ queryKey: ["chat"] });
                      toast("Left the chat", "ok");
                      nav("/chat");
                    } catch (e) {
                      toast(e instanceof ApiError ? e.message : "Could not leave", "err");
                      throw e;
                    }
                  },
                })
              }
            >
              Leave
            </Button>
          ) : null}
        </div>
      </header>
      <div className="min-h-0 flex-1 space-y-3 overflow-y-auto overscroll-contain px-4 py-4">
        {msgs.isLoading ? <Spinner /> : null}
        {showMatchNote ? (
          <p className="mx-auto max-w-sm px-4 py-10 text-center text-[13px] leading-5 text-muted">
            You matched! Say hi and share what you want to build.
          </p>
        ) : null}
        {messages.map((m) => {
          if (m.type === "system") {
            return (
              <p key={m.id} className="px-6 py-1 text-center text-[12px] leading-4 text-faint">
                {m.body}
              </p>
            );
          }
          const mine = m.sender_id === user?.id;
          return (
            <div key={m.id} className={cn("flex", mine ? "justify-end" : "justify-start")}>
              <div
                className={cn(
                  "max-w-[80%] rounded-[1.15rem] px-3.5 py-2 text-[14px] leading-5",
                  mine ? "bg-primary text-on-primary shadow-[0_8px_18px_-10px_rgba(240,109,42,0.7)]" : "bg-inset text-ink",
                )}
              >
                {!mine && conv.data?.type !== "direct" ? (
                  <div className="mb-0.5 text-[11px] font-semibold opacity-80">{m.sender_name}</div>
                ) : null}
                {m.body}
              </div>
            </div>
          );
        })}
        <div ref={bottom} />
      </div>
      {(messages.filter((m) => m.type !== "system").length ?? 0) < 3 && prompts.data?.length ? (
        <div className="flex shrink-0 gap-2 overflow-x-auto px-4 pb-2">
          {prompts.data.slice(0, 4).map((p) => (
            <button
              key={p}
              onClick={() => send(undefined, p, "pitch_prompt")}
              className="shrink-0 rounded-full border border-line/80 bg-surface px-3 py-1 text-[12px] text-muted hover:bg-inset hover:text-ink"
            >
              {p.slice(0, 42)}…
            </button>
          ))}
        </div>
      ) : null}
      <form onSubmit={send} className="flex shrink-0 gap-2 border-t border-line/70 bg-surface/50 p-3">
        <input
          value={text}
          onChange={(e) => {
            setText(e.target.value);
            sock.typing(id);
          }}
          placeholder="Message"
          className="h-11 min-w-0 flex-1 rounded-full border border-line/80 bg-surface px-4 text-[14px] outline-none focus:border-primary focus:ring-[4px] focus:ring-ring/15"
        />
        <Button type="submit" disabled={!text.trim()}>
          <Send size={16} />
        </Button>
      </form>
      {dialog}
    </div>
  );
}

function CommitBar({ matchId }: { matchId: number }) {
  const qc = useQueryClient();
  const toast = useToast();
  const { confirm, dialog } = useConfirm();
  const match = useQuery({ queryKey: ["match", matchId], queryFn: async () => (await matchApi.get(matchId)).data });
  if (!match.data || match.data.my_commitment === "committed") return null;
  return (
    <div className="flex flex-wrap gap-2">
      <Button
        size="sm"
        onClick={() =>
          confirm({
            title: "Commit to this match?",
            body: "This shows on your profile so others know you’re building together.",
            confirmLabel: "Commit",
            variant: "primary",
            action: async () => {
              try {
                await matchApi.commit(matchId, { decision: "commit" });
                qc.invalidateQueries({ queryKey: ["match"] });
                qc.invalidateQueries({ queryKey: ["profile"] });
                toast("You’re committed. It now shows on your profile.", "ok");
              } catch (e) {
                toast(e instanceof ApiError ? e.message : "Could not commit", "err");
                throw e;
              }
            },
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
            action: async () => {
              await matchApi.commit(matchId, { decision: "decline" });
              qc.invalidateQueries({ queryKey: ["match"] });
            },
          })
        }
      >
        Decline
      </Button>
      {dialog}
    </div>
  );
}

function CreateGroup({ open, onClose }: { open: boolean; onClose: () => void }) {
  const qc = useQueryClient();
  const nav = useNavigate();
  const toast = useToast();
  const [title, setTitle] = useState("");
  const [ids, setIds] = useState("");
  const matches = useQuery({ queryKey: ["matches"], queryFn: async () => (await matchApi.list()).data, enabled: open });
  const people = useMemo(() => matches.data?.map((m) => m.other) ?? [], [matches.data]);

  return (
    <Modal open={open} onClose={onClose} title="New group chat">
      <div className="flex flex-col gap-3">
        <Field label="Group name">
          <Input value={title} onChange={(e) => setTitle(e.target.value)} />
        </Field>
        <p className="text-[13px] text-muted">Invite people you’ve already matched with. They’ll need to accept.</p>
        <div className="flex max-h-40 flex-col gap-1 overflow-y-auto">
          {people.map((p) => {
            const on = ids.split(",").map(Number).includes(p.user_id);
            return (
              <button
                key={p.user_id}
                type="button"
                className={cn("flex items-center gap-2 rounded-lg px-2 py-1.5 text-left text-[13px]", on && "bg-primary-soft")}
                onClick={() => {
                  const set = new Set(ids.split(",").filter(Boolean).map(Number));
                  if (set.has(p.user_id)) set.delete(p.user_id);
                  else set.add(p.user_id);
                  setIds([...set].join(","));
                }}
              >
                <Avatar src={p.avatar_url} name={p.full_name} size="sm" />
                {p.full_name}
              </button>
            );
          })}
        </div>
        <Button
          disabled={!title || !ids}
          onClick={async () => {
            try {
              const { data } = await chatApi.createGroup(
                title,
                ids.split(",").map(Number).filter(Boolean),
              );
              qc.invalidateQueries({ queryKey: ["chat"] });
              onClose();
              nav(`/chat/${data.id}`);
            } catch (e) {
              toast(e instanceof ApiError ? e.message : "Could not create group", "err");
            }
          }}
        >
          Create group
        </Button>
      </div>
    </Modal>
  );
}
