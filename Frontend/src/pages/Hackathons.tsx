import { useMemo, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Button } from "@/components/ui/Button";
import { Card, Chip, Empty, Spinner } from "@/components/ui/Card";
import { Avatar } from "@/components/ui/Avatar";
import { Field, Input, Textarea } from "@/components/ui/Field";
import { Modal } from "@/components/ui/Modal";
import { useConfirm } from "@/components/ui/ConfirmDialog";
import { hackathonApi } from "@/lib/endpoints";
import { formatRange, isRegistrationOpen } from "@/lib/format";
import { useMode } from "@/hooks/useMode";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";
import type { Hackathon } from "@/types/api";

export function HackathonsPage() {
  const [open, setOpen] = useState(false);
  const list = useQuery({ queryKey: ["hackathons"], queryFn: async () => (await hackathonApi.list()).data });
  const { openHacks, pastHacks } = useMemo(() => {
    const rows = list.data ?? [];
    return {
      openHacks: rows.filter((h) => isRegistrationOpen(h)),
      pastHacks: rows.filter((h) => !isRegistrationOpen(h)).sort((a, b) => +new Date(b.starts_at) - +new Date(a.starts_at)),
    };
  }, [list.data]);

  return (
    <div className="px-4 py-8 sm:px-6">
      <div className="mb-6 flex flex-wrap items-end justify-between gap-3">
        <div>
          <h1 className="text-[22px] font-semibold tracking-tight">Hackathons</h1>
          <p className="text-[14px] text-muted">Join an event before browsing teammates in Hackathon mode.</p>
        </div>
        <Button onClick={() => setOpen(true)}>List a hackathon</Button>
      </div>
      {list.isLoading ? <Spinner /> : null}
      {!list.data?.length && !list.isLoading ? <Empty title="No hackathons yet" body="Create one for your campus or community." /> : null}
      {openHacks.length ? (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {openHacks.map((h) => (
            <HackathonCard key={h.id} h={h} />
          ))}
        </div>
      ) : null}
      {!list.isLoading && !openHacks.length && pastHacks.length ? (
        <p className="mb-8 text-[14px] text-muted">No open hackathons right now. Past events are listed below.</p>
      ) : null}
      {pastHacks.length ? (
        <section className={openHacks.length ? "mt-10" : undefined}>
          <h2 className="mb-4 text-[16px] font-semibold tracking-tight">Past hackathons</h2>
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {pastHacks.map((h) => (
              <HackathonCard key={h.id} h={h} past />
            ))}
          </div>
        </section>
      ) : null}
      <CreateHackathon open={open} onClose={() => setOpen(false)} />
    </div>
  );
}

function HackathonCard({ h, past = false }: { h: Hackathon; past?: boolean }) {
  return (
    <Link to={`/hackathons/${h.id}`} className="block">
      <Card className={`h-full transition hover:border-line-strong ${past ? "opacity-90" : ""}`}>
        <div className="flex items-start justify-between gap-2">
          <h2 className="text-[16px] font-semibold">{h.name}</h2>
          {h.joined ? <Chip tone="sage">Joined</Chip> : past ? <Chip>Closed</Chip> : <Chip>{h.status}</Chip>}
        </div>
        <p className="mt-2 line-clamp-3 text-[13px] leading-5 text-muted">{h.description}</p>
        <p className="mt-3 text-[11px] font-medium text-faint">
          {formatRange(h.starts_at, h.ends_at)} · {h.participant_count} builders
        </p>
      </Card>
    </Link>
  );
}

function CreateHackathon({ open, onClose }: { open: boolean; onClose: () => void }) {
  const qc = useQueryClient();
  const toast = useToast();
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [starts, setStarts] = useState("");
  const [ends, setEnds] = useState("");
  const mut = useMutation({
    mutationFn: () =>
      hackathonApi.create({
        name,
        description,
        starts_at: new Date(starts).toISOString(),
        ends_at: new Date(ends).toISOString(),
        is_online: true,
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["hackathons"] });
      toast("Hackathon listed", "ok");
      onClose();
    },
    onError: (e) => toast(e instanceof ApiError ? e.message : "Could not create", "err"),
  });
  return (
    <Modal open={open} onClose={onClose} title="List a hackathon">
      <div className="flex flex-col gap-3">
        <Field label="Name">
          <Input value={name} onChange={(e) => setName(e.target.value)} required />
        </Field>
        <Field label="Description">
          <Textarea value={description} onChange={(e) => setDescription(e.target.value)} />
        </Field>
        <Field label="Starts">
          <Input type="datetime-local" value={starts} onChange={(e) => setStarts(e.target.value)} />
        </Field>
        <Field label="Ends">
          <Input type="datetime-local" value={ends} onChange={(e) => setEnds(e.target.value)} />
        </Field>
        <Button disabled={mut.isPending || !name || !starts || !ends} onClick={() => mut.mutate()}>
          Create
        </Button>
      </div>
    </Modal>
  );
}

export function HackathonDetailPage() {
  const { id } = useParams();
  const hid = Number(id);
  const qc = useQueryClient();
  const toast = useToast();
  const nav = useNavigate();
  const { setMode, setHackathonId } = useMode();
  const { confirm, dialog } = useConfirm();
  const hack = useQuery({ queryKey: ["hackathon", hid], queryFn: async () => (await hackathonApi.get(hid)).data, enabled: !!hid });
  const people = useQuery({
    queryKey: ["hackathon", hid, "people"],
    queryFn: async () => (await hackathonApi.participants(hid)).data,
    enabled: !!hid,
  });

  const join = useMutation({
    mutationFn: () => hackathonApi.join(hid, { looking_for_team: true }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["hackathon"] });
      qc.invalidateQueries({ queryKey: ["hackathons"] });
      toast("You’re in. Discover teammates for this event.", "ok");
    },
    onError: (e) => toast(e instanceof ApiError ? e.message : "Could not join", "err"),
  });
  const leave = useMutation({
    mutationFn: () => hackathonApi.leave(hid),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["hackathon"] });
      qc.invalidateQueries({ queryKey: ["hackathons"] });
    },
    onError: (e) => toast(e instanceof ApiError ? e.message : "Could not leave", "err"),
  });

  if (hack.isLoading) return <Spinner />;
  if (!hack.data) return <Empty title="Hackathon not found" />;
  const h = hack.data;
  const open = isRegistrationOpen(h);
  const canJoin = open && !h.joined;

  return (
    <div className="px-4 py-8 sm:px-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-[26px] font-semibold tracking-tight">{h.name}</h1>
          <p className="mt-1 text-[14px] text-muted">
            {formatRange(h.starts_at, h.ends_at)} · {h.is_online ? "Online" : h.location} · max team {h.max_team_size}
          </p>
          {!open ? (
            <p className="mt-2 text-[13px] font-medium text-faint">Registration has closed for this hackathon.</p>
          ) : null}
        </div>
        <div className="flex gap-2">
          {h.joined ? (
            <>
              {open ? (
                <Button
                  onClick={() => {
                    setMode("hackathon");
                    setHackathonId(h.id);
                    nav("/discover");
                  }}
                >
                  Find teammates
                </Button>
              ) : null}
              <Button
                variant="secondary"
                onClick={() =>
                  confirm({
                    title: `Leave ${h.name}?`,
                    body: "You’ll drop out of this event and stop seeing people who are only matching here.",
                    confirmLabel: "Leave event",
                    action: () => leave.mutateAsync(),
                  })
                }
              >
                Leave
              </Button>
            </>
          ) : canJoin ? (
            <Button onClick={() => join.mutate()} disabled={join.isPending}>
              Join event
            </Button>
          ) : (
            <Button disabled>Registration closed</Button>
          )}
        </div>
      </div>
      {h.description ? <p className="mt-4 max-w-3xl text-[15px] leading-7 text-ink">{h.description}</p> : null}
      <h2 className="mt-10 text-[16px] font-semibold">Participants</h2>
      <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {people.data?.map((p) => (
          <Link key={p.user_id} to={`/people/${p.user_id}`} className="flex items-center gap-3 rounded-2xl border border-line/80 bg-surface p-3 hover:border-line-strong">
            <Avatar src={p.avatar_url} name={p.full_name} size="sm" />
            <div>
              <div className="text-[14px] font-semibold">{p.full_name}</div>
              <div className="text-[12px] text-muted">{p.looking_for_team ? "Looking for a team" : "Joined"}</div>
            </div>
          </Link>
        ))}
      </div>
      {dialog}
    </div>
  );
}
