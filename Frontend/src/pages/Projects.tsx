import { useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/Button";
import { Card, Chip, Empty, Spinner } from "@/components/ui/Card";
import { Field, Input, Textarea } from "@/components/ui/Field";
import { OptionSelect } from "@/components/ui/OptionSelect";
import { Modal } from "@/components/ui/Modal";
import { useConfirm } from "@/components/ui/ConfirmDialog";
import { catalogApi, projectApi } from "@/lib/endpoints";
import { useAuth } from "@/hooks/useAuth";
import { useMode } from "@/hooks/useMode";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";

export function ProjectsPage() {
  const [open, setOpen] = useState(false);
  const list = useQuery({ queryKey: ["projects"], queryFn: async () => (await projectApi.browse()).data });
  const mine = useQuery({ queryKey: ["projects", "mine"], queryFn: async () => (await projectApi.mine()).data });

  return (
    <div className="px-4 py-8 sm:px-6">
      <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-[22px] font-semibold tracking-tight">Projects</h1>
          <p className="text-[14px] text-muted">Browse open ideas, or publish one if you’re recruiting.</p>
        </div>
        <Button onClick={() => setOpen(true)}>Share a project</Button>
      </div>
      {mine.data?.length ? (
        <div className="mb-8">
          <h2 className="mb-3 text-[13px] font-semibold uppercase tracking-wide text-muted">Yours</h2>
          <div className="grid gap-3 md:grid-cols-2">
            {mine.data.map((p) => (
              <ProjectCard key={p.id} id={p.id} title={p.title} description={p.description} stage={p.stage} roles={p.roles_needed} />
            ))}
          </div>
        </div>
      ) : null}
      {list.isLoading ? <Spinner /> : null}
      {!list.data?.length && !list.isLoading ? <Empty title="No open projects" body="Be the first to publish one." /> : null}
      <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
        {list.data?.map((p) => (
          <ProjectCard key={p.id} id={p.id} title={p.title} description={p.description} stage={p.stage} roles={p.roles_needed} owner={p.owner_name} />
        ))}
      </div>
      <CreateProject open={open} onClose={() => setOpen(false)} />
    </div>
  );
}

function ProjectCard({
  id,
  title,
  description,
  stage,
  roles,
  owner,
}: {
  id: number;
  title: string;
  description?: string;
  stage: string;
  roles: { name: string }[];
  owner?: string;
}) {
  return (
    <Link to={`/projects/${id}`} className="block">
            <Card className="h-full transition hover:border-line-strong">
        <div className="flex items-start justify-between gap-2">
          <h2 className="text-[16px] font-semibold">{title}</h2>
          <Chip>{stage}</Chip>
        </div>
        {owner ? <p className="mt-1 text-[12px] text-muted">by {owner}</p> : null}
        <p className="mt-2 line-clamp-3 text-[13px] leading-5 text-muted">{description}</p>
        <div className="mt-3 flex flex-wrap gap-1">
          {roles.map((r) => (
            <Chip key={r.name} tone="primary">
              {r.name}
            </Chip>
          ))}
        </div>
      </Card>
    </Link>
  );
}

function CreateProject({ open, onClose }: { open: boolean; onClose: () => void }) {
  const qc = useQueryClient();
  const toast = useToast();
  const roles = useQuery({ queryKey: ["catalog", "roles"], queryFn: async () => (await catalogApi.roles()).data, enabled: open });
  const interests = useQuery({
    queryKey: ["catalog", "interests"],
    queryFn: async () => (await catalogApi.interests()).data,
    enabled: open,
  });
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [stage, setStage] = useState("idea");
  const [commitment, setCommitment] = useState("part_time");
  const [roleIds, setRoleIds] = useState<number[]>([]);
  const [interestIds, setInterestIds] = useState<number[]>([]);
  const mut = useMutation({
    mutationFn: () =>
      projectApi.create({
        title,
        description,
        stage,
        commitment,
        team_size_target: 4,
        interest_ids: interestIds,
        roles_needed: roleIds.map((role_id) => ({ role_id, headcount: 1 })),
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["projects"] });
      toast("Project published", "ok");
      onClose();
    },
    onError: (e) => toast(e instanceof ApiError ? e.message : "Could not create", "err"),
  });
  return (
    <Modal open={open} onClose={onClose} title="Share a project" wide>
      <div className="flex flex-col gap-3">
        <Field label="Title">
          <Input value={title} onChange={(e) => setTitle(e.target.value)} />
        </Field>
        <Field label="What you’re building">
          <Textarea value={description} onChange={(e) => setDescription(e.target.value)} />
        </Field>
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label="Stage">
            <OptionSelect
              aria-label="Stage"
              value={stage}
              onChange={setStage}
              options={[
                { value: "idea", label: "Idea" },
                { value: "prototype", label: "Prototype" },
                { value: "mvp", label: "MVP" },
                { value: "launched", label: "Launched" },
              ]}
            />
          </Field>
          <Field label="Commitment">
            <OptionSelect
              aria-label="Commitment"
              value={commitment}
              onChange={setCommitment}
              options={[
                { value: "casual", label: "Casual" },
                { value: "part_time", label: "Part-time" },
                { value: "full_time", label: "Full-time" },
              ]}
            />
          </Field>
        </div>
        <div className="text-[12px] font-semibold">Roles needed</div>
        <div className="flex flex-wrap gap-2">
          {(roles.data ?? []).map((r) => (
            <button
              key={r.id}
              type="button"
              onClick={() => setRoleIds((s) => (s.includes(r.id) ? s.filter((x) => x !== r.id) : [...s, r.id]))}
              className={`rounded-full border px-3 py-1 text-[12px] font-medium ${roleIds.includes(r.id) ? "border-transparent bg-primary-soft text-primary-deep" : "border-line/80"}`}
            >
              {r.name}
            </button>
          ))}
        </div>
        <div className="text-[12px] font-semibold">Interests</div>
        <div className="flex flex-wrap gap-2">
          {(interests.data ?? []).map((r) => (
            <button
              key={r.id}
              type="button"
              onClick={() => setInterestIds((s) => (s.includes(r.id) ? s.filter((x) => x !== r.id) : [...s, r.id]))}
              className={`rounded-full border px-3 py-1 text-[12px] font-medium ${interestIds.includes(r.id) ? "border-amber/35 bg-amber-soft text-amber-deep" : "border-line/80"}`}
            >
              {r.name}
            </button>
          ))}
        </div>
        <Button disabled={!title || mut.isPending} onClick={() => mut.mutate()}>
          Publish
        </Button>
      </div>
    </Modal>
  );
}

export function ProjectDetailPage() {
  const { id } = useParams();
  const pid = Number(id);
  const { user } = useAuth();
  const { setMode, setProjectId } = useMode();
  const nav = useNavigate();
  const toast = useToast();
  const qc = useQueryClient();
  const { confirm, dialog } = useConfirm();
  const q = useQuery({ queryKey: ["project", pid], queryFn: async () => (await projectApi.get(pid)).data, enabled: !!pid });
  if (q.isLoading) return <Spinner />;
  if (!q.data) return <Empty title="Project not found" />;
  const p = q.data;
  const mine = user?.id === p.owner_id;

  return (
    <div className="mx-auto max-w-3xl px-4 py-8 sm:px-6">
      <Chip>{p.stage}</Chip>
      <h1 className="mt-2 text-[26px] font-semibold tracking-tight">{p.title}</h1>
      <p className="mt-1 text-[14px] text-muted">
        by {p.owner_name} · {p.commitment.replace("_", " ")} · team of {p.team_size_target}
      </p>
      <p className="mt-4 text-[15px] leading-7">{p.description}</p>
      <div className="mt-4 flex flex-wrap gap-2">
        {p.roles_needed.map((r) => (
          <Chip key={r.id} tone="primary">
            {r.name} × {r.headcount}
          </Chip>
        ))}
      </div>
      <div className="mt-6 flex gap-2">
        {mine ? (
          <Button
            onClick={() => {
              setMode("project");
              setProjectId(p.id);
              nav("/discover");
            }}
          >
            Find teammates for this
          </Button>
        ) : (
          <Link to={`/people/${p.owner_id}`}>
            <Button>View owner</Button>
          </Link>
        )}
        {mine ? (
          <Button
            variant="danger"
            onClick={() =>
              confirm({
                title: `Delete “${p.title}”?`,
                body: "This project listing will be removed. This can’t be undone.",
                confirmLabel: "Delete project",
                action: async () => {
                  try {
                    await projectApi.remove(p.id);
                    qc.invalidateQueries({ queryKey: ["projects"] });
                    nav("/projects");
                  } catch (e) {
                    toast(e instanceof ApiError ? e.message : "Could not delete", "err");
                    throw e;
                  }
                },
              })
            }
          >
            Delete
          </Button>
        ) : null}
      </div>
      {dialog}
    </div>
  );
}
