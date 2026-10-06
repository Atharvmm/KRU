import { useState, type DragEvent, type ReactNode } from "react";
import { Link, useParams } from "react-router-dom";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { FileText, ImagePlus, Upload } from "lucide-react";
import { BuilderCard } from "@/components/BuilderCard";
import { Avatar } from "@/components/ui/Avatar";
import { Button } from "@/components/ui/Button";
import { Card, Empty, Spinner } from "@/components/ui/Card";
import { Field, Input, Textarea } from "@/components/ui/Field";
import { LocationFields } from "@/components/ui/LocationFields";
import { OptionSelect } from "@/components/ui/OptionSelect";
import { useConfirm } from "@/components/ui/ConfirmDialog";
import { ResumeLink } from "@/components/ResumeLink";
import { catalogApi, profileApi, safetyApi } from "@/lib/endpoints";
import { PROFILE_MEDIA_ENABLED } from "@/lib/config";
import { cardHasResume } from "@/lib/media";
import { useAuth } from "@/hooks/useAuth";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";
import { cn } from "@/lib/cn";
import { BIO_MAX } from "@/lib/format";
import type { ProfileUpdate } from "@/types/api";

export function ProfilePage() {
  const { profile, refreshProfile, logout } = useAuth();
  const toast = useToast();
  const qc = useQueryClient();
  const { confirm, dialog } = useConfirm();
  const skills = useQuery({ queryKey: ["catalog", "skills"], queryFn: async () => (await catalogApi.skills()).data });
  const roles = useQuery({ queryKey: ["catalog", "roles"], queryFn: async () => (await catalogApi.roles()).data });
  const interests = useQuery({
    queryKey: ["catalog", "interests"],
    queryFn: async () => (await catalogApi.interests()).data,
  });
  const blocks = useQuery({ queryKey: ["blocks"], queryFn: async () => (await safetyApi.blocks()).data });

  const [headline, setHeadline] = useState(profile?.headline ?? "");
  const [bio, setBio] = useState(profile?.bio ?? "");
  const [city, setCity] = useState(profile?.location_city ?? "");
  const [country, setCountry] = useState(profile?.location_country ?? "");
  const [github, setGithub] = useState(profile?.github_url ?? "");
  const [linkedin, setLinkedin] = useState(profile?.linkedin_url ?? "");
  const [portfolio, setPortfolio] = useState(profile?.portfolio_url ?? "");
  const [experience, setExperience] = useState(profile?.experience_level ?? "intermediate");
  const [looking, setLooking] = useState(profile?.looking_for ?? "both");
  const [intent, setIntent] = useState(profile?.project_intent ?? "want_project");
  const [availability, setAvailability] = useState(profile?.availability ?? "available");
  const [skillIds, setSkillIds] = useState<number[]>(profile?.skills?.map((s) => s.id) ?? []);
  const [roleIds, setRoleIds] = useState<number[]>(profile?.roles?.map((r) => r.id) ?? []);
  const [interestIds, setInterestIds] = useState<number[]>(profile?.interests?.map((i) => i.id) ?? []);
  const [busy, setBusy] = useState(false);
  const [uploading, setUploading] = useState<"photo" | "resume" | null>(null);
  const [editing, setEditing] = useState(false);

  if (!profile) return <Spinner />;

  function loadFromProfile() {
    if (!profile) return;
    setHeadline(profile.headline ?? "");
    setBio(profile.bio ?? "");
    setCity(profile.location_city ?? "");
    setCountry(profile.location_country ?? "");
    setGithub(profile.github_url ?? "");
    setLinkedin(profile.linkedin_url ?? "");
    setPortfolio(profile.portfolio_url ?? "");
    setExperience(profile.experience_level ?? "intermediate");
    setLooking(profile.looking_for ?? "both");
    setIntent(profile.project_intent ?? "want_project");
    setAvailability(profile.availability ?? "available");
    setSkillIds(profile.skills?.map((s) => s.id) ?? []);
    setRoleIds(profile.roles?.map((r) => r.id) ?? []);
    setInterestIds(profile.interests?.map((i) => i.id) ?? []);
  }

  function startEdit() {
    loadFromProfile();
    setEditing(true);
  }

  function cancelEdit() {
    loadFromProfile();
    setEditing(false);
  }

  const dirty =
    headline !== (profile.headline ?? "") ||
    bio !== (profile.bio ?? "") ||
    city !== (profile.location_city ?? "") ||
    country !== (profile.location_country ?? "") ||
    github !== (profile.github_url ?? "") ||
    linkedin !== (profile.linkedin_url ?? "") ||
    portfolio !== (profile.portfolio_url ?? "") ||
    experience !== (profile.experience_level ?? "intermediate") ||
    looking !== (profile.looking_for ?? "both") ||
    intent !== (profile.project_intent ?? "want_project") ||
    availability !== (profile.availability ?? "available") ||
    !sameIds(skillIds, profile.skills?.map((s) => s.id) ?? []) ||
    !sameIds(roleIds, profile.roles?.map((r) => r.id) ?? []) ||
    !sameIds(interestIds, profile.interests?.map((i) => i.id) ?? []);

  async function save() {
    if (!dirty) return;
    setBusy(true);
    try {
      const body: ProfileUpdate = {
        headline,
        bio,
        location_city: city,
        location_country: country,
        github_url: github,
        linkedin_url: linkedin,
        portfolio_url: portfolio,
        experience_level: experience as ProfileUpdate["experience_level"],
        looking_for: looking as ProfileUpdate["looking_for"],
        project_intent: intent as ProfileUpdate["project_intent"],
        availability: availability as ProfileUpdate["availability"],
        skills: skillIds.map((skill_id) => ({ skill_id })),
        role_ids: roleIds,
        interest_ids: interestIds,
      };
      await profileApi.update(body);
      await refreshProfile();
      setEditing(false);
      toast("Profile saved", "ok");
    } catch (e) {
      toast(e instanceof ApiError ? e.message : "Could not save", "err");
    } finally {
      setBusy(false);
    }
  }

  async function onUpload(kind: "photo" | "resume", file?: File) {
    if (!file || uploading) return;
    setUploading(kind);
    try {
      if (kind === "photo") await profileApi.uploadPhoto(file);
      else await profileApi.uploadResume(file);
      await refreshProfile();
      toast(kind === "photo" ? "Photo updated" : "Resume uploaded", "ok");
    } catch (e) {
      toast(e instanceof ApiError ? e.message : kind === "photo" ? "Could not upload photo" : "Could not upload resume", "err");
    } finally {
      setUploading(null);
    }
  }

  return (
    <>
    <div className="mx-auto grid max-w-5xl gap-6 px-4 py-8 sm:px-6 lg:grid-cols-[1fr_280px]">
      <div className="space-y-6">
        <div className="flex flex-wrap items-end justify-between gap-3">
          <div>
            <h1 className="text-[22px] font-semibold">Your profile</h1>
            <p className="text-[14px] text-muted">
              {editing ? "Update how you show up to other builders." : "This is what other builders see when they swipe."}
            </p>
          </div>
          {!editing ? <Button onClick={startEdit}>Edit profile</Button> : null}
        </div>
        {!editing ? (
        <Card>
          <BuilderCard card={profile} linkedName={false} />
        </Card>
        ) : (
        <Card className="space-y-4">
          <h2 className="text-[16px] font-semibold">Edit profile</h2>
          <Field label="Headline">
            <Input value={headline} onChange={(e) => setHeadline(e.target.value)} />
          </Field>
          <Field label="Bio" hint={`${bio.length}/${BIO_MAX}`}>
            <Textarea value={bio} maxLength={BIO_MAX} onChange={(e) => setBio(e.target.value.slice(0, BIO_MAX))} />
          </Field>
          <LocationFields className="gap-3" country={country} city={city} onCountry={setCountry} onCity={setCity} />
          <div className="grid gap-3 sm:grid-cols-3">
            <Field label="Experience">
              <OptionSelect
                aria-label="Experience"
                value={experience}
                onChange={setExperience}
                options={[
                  { value: "beginner", label: "Beginner" },
                  { value: "intermediate", label: "Intermediate" },
                  { value: "advanced", label: "Advanced" },
                  { value: "expert", label: "Expert" },
                ]}
              />
            </Field>
            <Field label="Looking for">
              <OptionSelect
                aria-label="Looking for"
                value={looking}
                onChange={setLooking}
                options={[
                  { value: "project", label: "Projects" },
                  { value: "hackathon", label: "Hackathons" },
                  { value: "both", label: "Both" },
                ]}
              />
            </Field>
            <Field label="Intent">
              <OptionSelect
                aria-label="Intent"
                value={intent}
                onChange={setIntent}
                options={[
                  { value: "want_project", label: "Want a project" },
                  { value: "have_project", label: "Have a project" },
                  { value: "both", label: "Both" },
                ]}
              />
            </Field>
          </div>
          <Field
            label="Availability"
            hint="Busy stays in discovery and ranks a little lower. Unavailable is left out of the deck."
          >
            <OptionSelect
              aria-label="Availability"
              value={availability}
              onChange={setAvailability}
              options={[
                { value: "available", label: "Open to teaming up" },
                { value: "busy", label: "Busy — still shown, ranked lower" },
                { value: "unavailable", label: "Unavailable — hidden from discovery" },
              ]}
            />
          </Field>
          <Field label="GitHub">
            <Input value={github} onChange={(e) => setGithub(e.target.value)} />
          </Field>
          <Field label="LinkedIn">
            <Input value={linkedin} onChange={(e) => setLinkedin(e.target.value)} />
          </Field>
          <Field label="Portfolio">
            <Input value={portfolio} onChange={(e) => setPortfolio(e.target.value)} />
          </Field>
          <Pills label="Roles" items={roles.data ?? []} selected={roleIds} onChange={setRoleIds} />
          <Pills label="Skills" items={skills.data ?? []} selected={skillIds} onChange={setSkillIds} />
          <Pills label="Interests" items={interests.data ?? []} selected={interestIds} onChange={setInterestIds} />
          <div className="grid gap-4 sm:grid-cols-2">
            <MediaDrop
              label="Photo"
              hint={
                PROFILE_MEDIA_ENABLED
                  ? "JPG, PNG, or WebP. This is the picture on your card."
                  : "Photo upload is paused until storage is ready. Your initials show for now."
              }
              accept="image/jpeg,image/png,image/webp"
              cta={profile.avatar_url ? "Replace photo" : "Upload photo"}
              title={uploading === "photo" ? "Uploading photo…" : profile.avatar_url ? "Photo added" : "Add a profile photo"}
              body={profile.avatar_url ? "Click or drop a new image to replace it" : "Click or drop an image here"}
              icon={<ImagePlus size={18} />}
              preview={<Avatar src={profile.avatar_url} name={profile.full_name} size="lg" />}
              uploading={uploading === "photo"}
              disabled={!PROFILE_MEDIA_ENABLED || uploading !== null}
              onFile={(file) => void onUpload("photo", file)}
            />
            <MediaDrop
              label="Resume"
              hint={PROFILE_MEDIA_ENABLED ? "PDF only. People can open it from your card." : "Resume upload is paused until storage is ready."}
              accept="application/pdf"
              cta={cardHasResume(profile) ? "Replace PDF" : "Upload PDF"}
              title={uploading === "resume" ? "Uploading resume…" : cardHasResume(profile) ? "Resume added" : "Add your resume"}
              body={cardHasResume(profile) ? "Click or drop a new PDF to replace it" : "Click or drop a PDF here"}
              icon={<FileText size={18} />}
              preview={
                cardHasResume(profile) ? (
                  <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-primary-soft text-primary-deep">
                    <FileText size={22} />
                  </div>
                ) : null
              }
              extra={
                cardHasResume(profile) ? (
                  <ResumeLink
                    userId={profile.user_id}
                    legacyUrl={profile.resume_url}
                    className="text-[12px] font-semibold text-primary-deep hover:underline disabled:opacity-60"
                  >
                    View current resume
                  </ResumeLink>
                ) : null
              }
              uploading={uploading === "resume"}
              disabled={!PROFILE_MEDIA_ENABLED || uploading !== null}
              onFile={(file) => void onUpload("resume", file)}
            />
          </div>
          <div className="flex flex-wrap gap-2">
            <Button onClick={save} disabled={busy || !dirty}>
              {busy ? "Saving…" : "Save changes"}
            </Button>
            <Button variant="secondary" onClick={cancelEdit} disabled={busy}>
              Cancel
            </Button>
          </div>
        </Card>
        )}
      </div>
      <aside className="space-y-4">
        <Card>
          <h3 className="text-[13px] font-semibold">On KRU</h3>
          <dl className="mt-3 space-y-2 text-[13px]">
            <div className="flex justify-between">
              <dt className="text-muted">Hackathons joined</dt>
              <dd className="font-semibold">{profile.stats.hackathons_joined}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-muted">Projects committed</dt>
              <dd className="font-semibold">{profile.stats.projects_committed}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-muted">Matches</dt>
              <dd className="font-semibold">{profile.stats.matches_total}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-muted">Teams</dt>
              <dd className="font-semibold">{profile.stats.teams_formed}</dd>
            </div>
          </dl>
        </Card>
        <Card>
          <Link to="/settings" className="text-[13px] font-semibold text-primary-deep">
            Account settings →
          </Link>
          {blocks.data?.length ? (
            <div className="mt-3">
              <div className="text-[12px] font-semibold">Blocked</div>
              {blocks.data.map((b) => (
                <div key={b.user_id} className="mt-1 flex items-center justify-between text-[12px]">
                  <span>{b.full_name}</span>
                  <button
                    className="text-primary-deep"
                    onClick={() =>
                      confirm({
                        title: `Unblock ${b.full_name}?`,
                        body: "They can appear in your Discover deck and contact you again.",
                        confirmLabel: "Unblock",
                        variant: "primary",
                        action: async () => {
                          await safetyApi.unblock(b.user_id);
                          await refreshProfile();
                          await qc.invalidateQueries({ queryKey: ["blocks"] });
                        },
                      })
                    }
                  >
                    Unblock
                  </button>
                </div>
              ))}
            </div>
          ) : null}
          <Button
            className="mt-4 w-full"
            variant="secondary"
            onClick={() =>
              confirm({
                title: "Log out?",
                body: "You’ll need to sign in again to keep matching and chatting.",
                confirmLabel: "Log out",
                variant: "primary",
                action: () => logout(),
              })
            }
          >
            Log out
          </Button>
        </Card>
      </aside>
    </div>
    {dialog}
    </>
  );
}

function sameIds(a: number[], b: number[]) {
  if (a.length !== b.length) return false;
  const left = [...a].sort((x, y) => x - y);
  const right = [...b].sort((x, y) => x - y);
  return left.every((id, i) => id === right[i]);
}

function Pills({
  label,
  items,
  selected,
  onChange,
}: {
  label: string;
  items: { id: number; name: string }[];
  selected: number[];
  onChange: (ids: number[]) => void;
}) {
  return (
    <div>
      <div className="mb-2 text-[12px] font-semibold">{label}</div>
      <div className="flex flex-wrap gap-1.5">
        {items.map((i) => {
          const on = selected.includes(i.id);
          return (
            <button
              key={i.id}
              type="button"
              onClick={() => onChange(on ? selected.filter((x) => x !== i.id) : [...selected, i.id])}
              className={`rounded-full border px-2.5 py-0.5 text-[11px] font-medium ${on ? "border-transparent bg-primary-soft text-primary-deep" : "border-line/80 text-muted"}`}
            >
              {i.name}
            </button>
          );
        })}
      </div>
    </div>
  );
}

export function PublicProfilePage() {
  const { userId } = useParams();
  const id = Number(userId);
  const { profile } = useAuth();
  const q = useQuery({ queryKey: ["card", id], queryFn: async () => (await profileApi.card(id)).data, enabled: !!id });
  const toast = useToast();
  const { confirm, dialog } = useConfirm();
  if (q.isLoading) return <Spinner />;
  if (!q.data) return <Empty title="Profile not found" />;
  return (
    <div className="mx-auto max-w-3xl px-4 py-8">
      <Card className="p-6 sm:p-10">
        <BuilderCard card={q.data} linkedName={false} />
        {profile?.user_id !== id ? (
          <Button
            className="mt-6"
            variant="danger"
            onClick={() =>
              confirm({
                title: `Block ${q.data.full_name}?`,
                body: "They won’t appear in your deck, and existing matches with them will be closed.",
                confirmLabel: "Block",
                action: async () => {
                  try {
                    await safetyApi.block(id);
                    toast("User blocked. They won’t appear in your deck.", "ok");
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
      </Card>
      {dialog}
    </div>
  );
}

function MediaDrop({
  label,
  hint,
  accept,
  cta,
  title,
  body,
  icon,
  preview,
  extra,
  uploading,
  disabled,
  onFile,
}: {
  label: string;
  hint: string;
  accept: string;
  cta: string;
  title: string;
  body: string;
  icon: ReactNode;
  preview?: ReactNode;
  extra?: ReactNode;
  uploading: boolean;
  disabled: boolean;
  onFile: (file: File) => void;
}) {
  const [over, setOver] = useState(false);

  function isFileDrag(e: DragEvent) {
    return Array.from(e.dataTransfer.types).includes("Files");
  }

  return (
    <div>
      <div className="mb-1.5 text-[12px] font-semibold tracking-[0.02em] text-ink">{label}</div>
      <label
        onDragEnter={(e) => {
          if (disabled || !isFileDrag(e)) return;
          e.preventDefault();
          setOver(true);
        }}
        onDragOver={(e) => {
          if (disabled || !isFileDrag(e)) return;
          e.preventDefault();
          e.dataTransfer.dropEffect = "copy";
          setOver(true);
        }}
        onDragLeave={(e) => {
          if (!e.currentTarget.contains(e.relatedTarget as Node)) setOver(false);
        }}
        onDrop={(e) => {
          e.preventDefault();
          setOver(false);
          if (disabled) return;
          const file = e.dataTransfer.files?.[0];
          if (file) onFile(file);
        }}
        className={cn(
          "flex cursor-pointer flex-col gap-3 rounded-[1.25rem] border-2 border-dashed px-4 py-4",
          disabled && "cursor-not-allowed opacity-60",
          over
            ? "border-primary bg-primary-soft/70 ring-[4px] ring-ring/15"
            : "border-line-strong bg-inset/40 hover:border-primary hover:bg-primary-soft/40",
        )}
      >
        <input
          type="file"
          accept={accept}
          disabled={disabled}
          className="sr-only"
          onChange={(e) => {
            const file = e.target.files?.[0];
            e.target.value = "";
            if (file) onFile(file);
          }}
        />
        <div className="flex items-center gap-3">
          {preview ?? (
            <div className="flex h-14 w-14 shrink-0 items-center justify-center rounded-2xl bg-surface text-primary-deep shadow-[var(--shadow-card)]">
              {icon}
            </div>
          )}
          <div className="min-w-0 text-left">
            <p className="text-[14px] font-semibold">{title}</p>
            <p className="mt-0.5 text-[12px] text-muted">{body}</p>
          </div>
        </div>
        <span className="inline-flex h-9 w-fit items-center gap-1.5 rounded-full border border-line/90 bg-surface px-3.5 text-[13px] font-semibold text-ink shadow-[var(--shadow-card)]">
          <Upload size={14} />
          {uploading ? "Uploading…" : cta}
        </span>
      </label>
      {extra ? <div className="mt-2">{extra}</div> : null}
      <p className="mt-1.5 text-[12px] text-muted">{hint}</p>
    </div>
  );
}
