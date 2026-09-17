import { useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/Button";
import { Card, Chip, Empty, Spinner } from "@/components/ui/Card";
import { Avatar } from "@/components/ui/Avatar";
import { Field, Input, Textarea } from "@/components/ui/Field";
import { Modal } from "@/components/ui/Modal";
import { useConfirm } from "@/components/ui/ConfirmDialog";
import { hackathonApi, matchApi, projectApi, teamApi, workspaceApi } from "@/lib/endpoints";
import { useAuth } from "@/hooks/useAuth";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";
import type { KanbanCard, WorkspaceView } from "@/types/api";

export function WorkspacePage() {
  const [open, setOpen] = useState(false);
  const { confirm, dialog } = useConfirm();
  const teams = useQuery({ queryKey: ["teams"], queryFn: async () => (await teamApi.list()).data });
  const pending = (teams.data ?? []).filter((t) => t.my_status === "pending");
  const active = (teams.data ?? []).filter((t) => t.my_status !== "pending");

  return (
    <div className="px-4 py-8 sm:px-6">
      <div className="mb-6 flex items-end justify-between gap-3">
        <div>
          <h1 className="text-[22px] font-semibold tracking-tight">Workspace</h1>
          <p className="text-[14px] text-muted">Form a team, then plan work on a shared board.</p>
        </div>
        <Button onClick={() => setOpen(true)}>New team</Button>
      </div>
      {pending.length ? (
        <div className="mb-8">
          <h2 className="mb-2 text-[13px] font-semibold text-muted">Invites</h2>
          {pending.map((t) => (
            <Card key={t.id} className="mb-2 flex items-center justify-between p-4">
              <div>
                <div className="font-semibold">{t.name}</div>
                <div className="text-[12px] text-muted">{t.description}</div>
              </div>
              <div className="flex gap-2">
                <Button size="sm" onClick={() => teamApi.respond(t.id, true).then(() => location.reload())}>
                  Accept
                </Button>
                <Button
                  size="sm"
                  variant="secondary"
                  onClick={() =>
                    confirm({
                      title: `Decline invite to ${t.name}?`,
                      body: "You won’t join this team.",
                      confirmLabel: "Decline",
                      action: async () => {
                        await teamApi.respond(t.id, false);
                        location.reload();
                      },
                    })
                  }
                >
                  Decline
                </Button>
              </div>
            </Card>
          ))}
        </div>
      ) : null}
      {teams.isLoading ? <Spinner /> : null}
      {!active.length && !teams.isLoading ? <Empty title="No teams yet" body="Create one with people you’ve matched." /> : null}
      <div className="grid gap-4 md:grid-cols-2">
        {active.map((t) => (
          <Card key={t.id}>
            <div className="flex items-start justify-between">
              <div>
                <h2 className="text-[16px] font-semibold">{t.name}</h2>
                <p className="mt-1 text-[13px] text-muted">{t.description}</p>
              </div>
              <Chip>{t.status}</Chip>
            </div>
            <div className="mt-3 flex -space-x-2">
              {t.members.filter((m) => m.status === "active").map((m) => (
                <Avatar key={m.user_id} src={m.avatar_url} name={m.full_name} size="sm" className="rounded-full ring-2 ring-surface" />
              ))}
            </div>
            <div className="mt-4 flex gap-2">
              {t.workspace_id ? (
                <Link to={`/workspace/${t.id}`}>
                  <Button size="sm">Open board</Button>
                </Link>
              ) : null}
              {t.conversation_id ? (
                <Link to={`/chat/${t.conversation_id}`}>
                  <Button size="sm" variant="secondary">
                    Team chat
                  </Button>
                </Link>
              ) : null}
            </div>
          </Card>
        ))}
      </div>
      <CreateTeam open={open} onClose={() => setOpen(false)} />
      {dialog}
    </div>
  );
}

function CreateTeam({ open, onClose }: { open: boolean; onClose: () => void }) {
  const qc = useQueryClient();
  const nav = useNavigate();
  const toast = useToast();
  const matches = useQuery({ queryKey: ["matches"], queryFn: async () => (await matchApi.list()).data, enabled: open });
  const projects = useQuery({ queryKey: ["projects", "mine"], queryFn: async () => (await projectApi.mine()).data, enabled: open });
  const hacks = useQuery({ queryKey: ["hackathons", "mine"], queryFn: async () => (await hackathonApi.mine()).data, enabled: open });
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [memberIds, setMemberIds] = useState<number[]>([]);
  const [projectId, setProjectId] = useState<number | "">("");
  const [hackathonId, setHackathonId] = useState<number | "">("");

  return (
    <Modal open={open} onClose={onClose} title="Create a team">
      <div className="flex flex-col gap-3">
        <Field label="Team name">
          <Input value={name} onChange={(e) => setName(e.target.value)} />
        </Field>
        <Field label="What you’re building together">
          <Textarea value={description} onChange={(e) => setDescription(e.target.value)} />
        </Field>
        <Field label="Link a project (optional)">
          <select
            className="h-11 w-full rounded-2xl border border-input bg-surface px-3.5"
            value={projectId}
            onChange={(e) => setProjectId(e.target.value ? Number(e.target.value) : "")}
          >
            <option value="">None</option>
            {(projects.data ?? []).map((p) => (
              <option key={p.id} value={p.id}>
                {p.title}
              </option>
            ))}
          </select>
        </Field>
        <Field label="Link a hackathon (optional)">
          <select
            className="h-11 w-full rounded-2xl border border-input bg-surface px-3.5"
            value={hackathonId}
            onChange={(e) => setHackathonId(e.target.value ? Number(e.target.value) : "")}
          >
            <option value="">None</option>
            {(hacks.data ?? []).map((p) => (
              <option key={p.id} value={p.id}>
                {p.name}
              </option>
            ))}
          </select>
        </Field>
        <div className="text-[12px] font-semibold">Invite matches</div>
        <div className="max-h-36 overflow-y-auto">
          {(matches.data ?? []).map((m) => (
            <label key={m.id} className="flex items-center gap-2 py-1 text-[13px]">
              <input
                type="checkbox"
                checked={memberIds.includes(m.other.user_id)}
                onChange={(e) =>
                  setMemberIds((s) =>
                    e.target.checked ? [...s, m.other.user_id] : s.filter((x) => x !== m.other.user_id),
                  )
                }
              />
              {m.other.full_name}
            </label>
          ))}
        </div>
        <Button
          disabled={!name}
          onClick={async () => {
            try {
              const { data } = await teamApi.create({
                name,
                description,
                member_ids: memberIds,
                project_id: projectId || undefined,
                hackathon_id: hackathonId || undefined,
              });
              qc.invalidateQueries({ queryKey: ["teams"] });
              onClose();
              nav(`/workspace/${data.id}`);
            } catch (e) {
              toast(e instanceof ApiError ? e.message : "Could not create team", "err");
            }
          }}
        >
          Create
        </Button>
      </div>
    </Modal>
  );
}

export function WorkspaceBoardPage() {
  const { teamId } = useParams();
  const tid = Number(teamId);
  const { user } = useAuth();
  const toast = useToast();
  const qc = useQueryClient();
  const nav = useNavigate();
  const { confirm, dialog } = useConfirm();
  const team = useQuery({ queryKey: ["team", tid], queryFn: async () => (await teamApi.get(tid)).data, enabled: !!tid });
  const wsId = team.data?.workspace_id;
  const board = useQuery({
    queryKey: ["workspace", wsId],
    queryFn: async () => (await workspaceApi.get(wsId!)).data,
    enabled: !!wsId,
  });

  const [colName, setColName] = useState("");
  const [cardTitle, setCardTitle] = useState("");
  const [activeCol, setActiveCol] = useState<number | null>(null);
  const [inviteOpen, setInviteOpen] = useState(false);

  if (team.isLoading) return <Spinner />;
  if (!team.data) return <Empty title="Team not found" />;
  const t = team.data;
  const view = board.data;

  return (
    <div className="px-4 py-6 sm:px-6">
      <div className="mb-6 flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-[22px] font-semibold">{t.name}</h1>
          <p className="text-[14px] text-muted">{t.description}</p>
        </div>
        <div className="flex gap-2">
          {t.conversation_id ? (
            <Link to={`/chat/${t.conversation_id}`}>
              <Button variant="secondary" size="sm">
                Team chat
              </Button>
            </Link>
          ) : null}
          <Button size="sm" variant="ghost" onClick={() => setInviteOpen(true)}>
            Invite
          </Button>
          <Button
            size="sm"
            variant="danger"
            onClick={() =>
              confirm({
                title: `Leave ${t.name}?`,
                body: "You’ll lose access to this team’s board and chat.",
                confirmLabel: "Leave team",
                action: async () => {
                  try {
                    await teamApi.leave(t.id);
                    qc.invalidateQueries({ queryKey: ["teams"] });
                    toast("Left the team", "ok");
                    nav("/workspace");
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
        </div>
      </div>
      <div className="mb-4 flex flex-wrap gap-2">
        {t.members.map((m) => (
          <span key={m.user_id} className="inline-flex items-center gap-2 rounded-full border border-line bg-surface px-2 py-1 text-[12px]">
            <Avatar src={m.avatar_url} name={m.full_name} size="sm" className="h-6 w-6 rounded-full" />
            {m.full_name}
            <span className="text-faint">{m.status}</span>
          </span>
        ))}
      </div>

      {!wsId ? (
        <Empty title="No workspace yet" />
      ) : board.isLoading ? (
        <Spinner />
      ) : (
        (view?.boards ?? []).map((b) => (
          <div key={b.id} className="mb-8">
            <div className="mb-3 flex items-center justify-between">
              <h2 className="font-semibold">{b.name}</h2>
              <form
                className="flex gap-2"
                onSubmit={async (e) => {
                  e.preventDefault();
                  if (!colName.trim()) return;
                  try {
                    await workspaceApi.createColumn(b.id, colName);
                    setColName("");
                    qc.invalidateQueries({ queryKey: ["workspace", wsId] });
                  } catch (err) {
                    toast(err instanceof ApiError ? err.message : "Could not add column", "err");
                  }
                }}
              >
                <Input className="h-9 w-40" placeholder="New column" value={colName} onChange={(e) => setColName(e.target.value)} />
                <Button size="sm" type="submit">
                  Add
                </Button>
              </form>
            </div>
            <div className="flex gap-4 overflow-x-auto pb-4">
              {b.columns.map((col) => (
                <div key={col.id} className="w-72 shrink-0 rounded-[1.35rem] border border-line/80 bg-inset/70 p-3">
                  <div className="mb-2 flex items-center justify-between">
                    <h3 className="text-[13px] font-semibold">{col.name}</h3>
                    <button
                      className="text-[11px] text-faint hover:text-danger"
                      onClick={() =>
                        confirm({
                          title: `Remove “${col.name}”?`,
                          body: "This column and its cards will be removed from the board.",
                          confirmLabel: "Remove column",
                          action: async () => {
                            await workspaceApi.deleteColumn(col.id);
                            qc.invalidateQueries({ queryKey: ["workspace", wsId] });
                          },
                        })
                      }
                    >
                      Remove
                    </button>
                  </div>
                  <div className="flex flex-col gap-2">
                    {col.cards.map((card) => (
                      <KanbanItem key={card.id} card={card} columns={b.columns} wsId={wsId!} members={t.members} />
                    ))}
                  </div>
                  <button className="mt-3 w-full text-left text-[12px] text-muted hover:text-ink" onClick={() => setActiveCol(col.id)}>
                    + Add card
                  </button>
                  {activeCol === col.id ? (
                    <form
                      className="mt-2"
                      onSubmit={async (e) => {
                        e.preventDefault();
                        if (!cardTitle.trim()) return;
                        await workspaceApi.createCard(col.id, { title: cardTitle, assignee_id: user?.id });
                        setCardTitle("");
                        setActiveCol(null);
                        qc.invalidateQueries({ queryKey: ["workspace", wsId] });
                      }}
                    >
                      <Input className="h-9" value={cardTitle} onChange={(e) => setCardTitle(e.target.value)} placeholder="Task title" />
                    </form>
                  ) : null}
                </div>
              ))}
            </div>
          </div>
        ))
      )}
      <InviteModal open={inviteOpen} onClose={() => setInviteOpen(false)} teamId={t.id} />
      {dialog}
    </div>
  );
}

function KanbanItem({
  card,
  columns,
  wsId,
  members,
}: {
  card: KanbanCard;
  columns: WorkspaceView["boards"][0]["columns"];
  wsId: number;
  members: { user_id: number; full_name: string }[];
}) {
  const qc = useQueryClient();
  return (
    <div className="rounded-2xl border border-line/80 bg-surface p-3 shadow-[var(--shadow-card)]">
      <div className="text-[13px] font-medium">{card.title}</div>
      {card.description ? <p className="mt-1 text-[12px] text-muted">{card.description}</p> : null}
      <div className="mt-2 flex items-center justify-between gap-2">
        <Chip>{card.priority}</Chip>
        <select
          className="max-w-[120px] rounded-full border border-line/80 bg-inset px-2 text-[11px]"
          value={card.column_id}
          onChange={async (e) => {
            await workspaceApi.updateCard(card.id, { column_id: Number(e.target.value) });
            qc.invalidateQueries({ queryKey: ["workspace", wsId] });
          }}
        >
          {columns.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </select>
      </div>
      <select
        className="mt-2 w-full rounded-full border border-line/80 bg-inset px-2 text-[11px]"
        value={card.assignee_id ?? ""}
        onChange={async (e) => {
          await workspaceApi.updateCard(card.id, { assignee_id: e.target.value ? Number(e.target.value) : 0 });
          qc.invalidateQueries({ queryKey: ["workspace", wsId] });
        }}
      >
        <option value="">Unassigned</option>
        {members.map((m) => (
          <option key={m.user_id} value={m.user_id}>
            {m.full_name}
          </option>
        ))}
      </select>
    </div>
  );
}

function InviteModal({ open, onClose, teamId }: { open: boolean; onClose: () => void; teamId: number }) {
  const matches = useQuery({ queryKey: ["matches"], queryFn: async () => (await matchApi.list()).data, enabled: open });
  const [ids, setIds] = useState<number[]>([]);
  const mut = useMutation({
    mutationFn: () => teamApi.invite(teamId, ids),
    onSuccess: onClose,
  });
  return (
    <Modal open={open} onClose={onClose} title="Invite to team">
      {(matches.data ?? []).map((m) => (
        <label key={m.id} className="flex items-center gap-2 py-1 text-[13px]">
          <input
            type="checkbox"
            checked={ids.includes(m.other.user_id)}
            onChange={(e) => setIds((s) => (e.target.checked ? [...s, m.other.user_id] : s.filter((x) => x !== m.other.user_id)))}
          />
          {m.other.full_name}
        </label>
      ))}
      <Button className="mt-3" disabled={!ids.length} onClick={() => mut.mutate()}>
        Send invites
      </Button>
    </Modal>
  );
}
