import { useState } from "react";
import { Link, useParams } from "react-router-dom";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { FileText } from "lucide-react";
import { BuilderCard } from "@/components/BuilderCard";
import { Avatar } from "@/components/ui/Avatar";
import { Button } from "@/components/ui/Button";
import { Card, Empty, Spinner } from "@/components/ui/Card";
import { Field, Input, Select, Textarea } from "@/components/ui/Field";
import { useConfirm } from "@/components/ui/ConfirmDialog";
import { catalogApi, profileApi, safetyApi } from "@/lib/endpoints";
import { mediaUrl, PROFILE_MEDIA_ENABLED } from "@/lib/config";
import { useAuth } from "@/hooks/useAuth";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";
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
    if (!file) return;
    try {
      if (kind === "photo") await profileApi.uploadPhoto(file);
      else await profileApi.uploadResume(file);
      await refreshProfile();
      toast(kind === "photo" ? "Photo updated" : "Resume uploaded", "ok");
    } catch (e) {
      toast(e instanceof ApiError ? e.message : kind === "photo" ? "Could not upload photo" : "Could not upload resume", "err");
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
          <Field label="Bio">
            <Textarea value={bio} onChange={(e) => setBio(e.target.value)} />
          </Field>
          <div className="grid gap-3 sm:grid-cols-2">
            <Field label="City">
              <Input value={city} onChange={(e) => setCity(e.target.value)} />
            </Field>
            <Field label="Country">
              <Input value={country} onChange={(e) => setCountry(e.target.value)} />
            </Field>
          </div>
          <div className="grid gap-3 sm:grid-cols-3">
            <Field label="Experience">
              <Select value={experience} onChange={(e) => setExperience(e.target.value)}>
                <option value="beginner">Beginner</option>
                <option value="intermediate">Intermediate</option>
                <option value="advanced">Advanced</option>
                <option value="expert">Expert</option>
              </Select>
            </Field>
            <Field label="Looking for">
              <Select value={looking} onChange={(e) => setLooking(e.target.value)}>
                <option value="project">Projects</option>
                <option value="hackathon">Hackathons</option>
                <option value="both">Both</option>
              </Select>
            </Field>
            <Field label="Intent">
              <Select value={intent} onChange={(e) => setIntent(e.target.value)}>
                <option value="want_project">Want a project</option>
                <option value="have_project">Have a project</option>
                <option value="both">Both</option>
              </Select>
            </Field>
          </div>
          <Field label="Availability">
            <Select value={availability} onChange={(e) => setAvailability(e.target.value)}>
              <option value="available">Open to teaming up</option>
              <option value="busy">Busy</option>
              <option value="unavailable">Unavailable</option>
            </Select>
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
            <Field
              label="Photo"
              hint={
                PROFILE_MEDIA_ENABLED
                  ? profile.avatar_url
                    ? "Current photo below — choose a file to replace it."
                    : "JPG, PNG, or WebP."
                  : "Photo upload is paused until storage is ready. Your initials show for now."
              }
            >
              <div className="flex items-center gap-3">
                <Avatar src={profile.avatar_url} name={profile.full_name} size="lg" />
                {PROFILE_MEDIA_ENABLED ? (
                  <div className="min-w-0 flex-1 space-y-1.5">
                    <input
                      type="file"
                      accept="image/jpeg,image/png,image/webp"
                      onChange={(e) => {
                        void onUpload("photo", e.target.files?.[0]);
                        e.target.value = "";
                      }}
                    />
                    {profile.avatar_url ? (
                      <p className="truncate text-[12px] text-muted">Uploaded</p>
                    ) : (
                      <p className="text-[12px] text-muted">No photo yet</p>
                    )}
                  </div>
                ) : (
                  <p className="text-[12px] text-muted">Initials from {profile.full_name}</p>
                )}
              </div>
            </Field>
            <Field
              label="Resume PDF"
              hint={
                PROFILE_MEDIA_ENABLED
                  ? profile.resume_url
                    ? "Current resume linked below — choose a file to replace it."
                    : "PDF only."
                  : "Resume upload is paused until storage is ready."
              }
            >
              {PROFILE_MEDIA_ENABLED ? (
                <div className="space-y-2">
                  {profile.resume_url ? (
                    <a
                      href={mediaUrl(profile.resume_url)}
                      target="_blank"
                      rel="noreferrer"
                      className="inline-flex items-center gap-1.5 rounded-full border border-line/80 bg-surface px-3 py-2 text-[12px] font-medium hover:bg-inset"
                    >
                      <FileText size={14} />
                      View current resume
                    </a>
                  ) : (
                    <p className="text-[12px] text-muted">No resume yet</p>
                  )}
                  <input
                    type="file"
                    accept="application/pdf"
                    onChange={(e) => {
                      void onUpload("resume", e.target.files?.[0]);
                      e.target.value = "";
                    }}
                  />
                </div>
              ) : (
                <p className="text-[12px] text-muted">You can add a resume later.</p>
              )}
            </Field>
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
