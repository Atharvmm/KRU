import { useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Button } from "@/components/ui/Button";
import { Field, Input, Select, Textarea } from "@/components/ui/Field";
import { catalogApi, profileApi } from "@/lib/endpoints";
import { useAuth } from "@/hooks/useAuth";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";
import { cn } from "@/lib/cn";
import type { CatalogItem, ProfileUpdate } from "@/types/api";

export function OnboardingPage() {
  const { profile, refreshProfile } = useAuth();
  const nav = useNavigate();
  const toast = useToast();
  const [step, setStep] = useState(0);
  const [headline, setHeadline] = useState(profile?.headline ?? "");
  const [bio, setBio] = useState(profile?.bio ?? "");
  const [city, setCity] = useState(profile?.location_city ?? "");
  const [country, setCountry] = useState(profile?.location_country ?? "");
  const [experience, setExperience] = useState(profile?.experience_level || "intermediate");
  const [looking, setLooking] = useState(profile?.looking_for || "both");
  const [intent, setIntent] = useState(profile?.project_intent || "want_project");
  const [availability, setAvailability] = useState(profile?.availability || "available");
  const [remote, setRemote] = useState(profile?.is_remote_ok ?? true);
  const [skillIds, setSkillIds] = useState<number[]>(profile?.skills?.map((s) => s.id) ?? []);
  const [roleIds, setRoleIds] = useState<number[]>(profile?.roles?.map((r) => r.id) ?? []);
  const [interestIds, setInterestIds] = useState<number[]>(profile?.interests?.map((i) => i.id) ?? []);
  const [busy, setBusy] = useState(false);

  const skills = useQuery({ queryKey: ["catalog", "skills"], queryFn: async () => (await catalogApi.skills()).data });
  const roles = useQuery({ queryKey: ["catalog", "roles"], queryFn: async () => (await catalogApi.roles()).data });
  const interests = useQuery({
    queryKey: ["catalog", "interests"],
    queryFn: async () => (await catalogApi.interests()).data,
  });

  const body: ProfileUpdate = useMemo(
    () => ({
      headline,
      bio,
      location_city: city,
      location_country: country,
      experience_level: experience as ProfileUpdate["experience_level"],
      looking_for: looking as ProfileUpdate["looking_for"],
      project_intent: intent as ProfileUpdate["project_intent"],
      availability: availability as ProfileUpdate["availability"],
      is_remote_ok: remote,
      skills: skillIds.map((skill_id) => ({ skill_id, proficiency: "comfortable" })),
      role_ids: roleIds,
      interest_ids: interestIds,
    }),
    [headline, bio, city, country, experience, looking, intent, availability, remote, skillIds, roleIds, interestIds],
  );

  async function save(next?: number) {
    setBusy(true);
    try {
      await profileApi.update(body);
      await refreshProfile();
      if (typeof next === "number") setStep(next);
    } catch (e) {
      toast(e instanceof ApiError ? e.message : "Could not save", "err");
    } finally {
      setBusy(false);
    }
  }

  async function finish() {
    if (bio.trim().length < 20) {
      toast("Write a short bio (at least 20 characters) so people know how you work.", "err");
      setStep(0);
      return;
    }
    if (!skillIds.length || !roleIds.length) {
      toast("Pick at least one skill and one role so we can match you.", "err");
      setStep(1);
      return;
    }
    setBusy(true);
    try {
      const { data } = await profileApi.update(body);
      await refreshProfile();
      if (!data.is_complete) {
        toast("Add a bio, a skill, and a role to appear in discovery.", "err");
        return;
      }
      nav("/discover", { replace: true });
    } catch (e) {
      toast(e instanceof ApiError ? e.message : "Could not finish setup", "err");
    } finally {
      setBusy(false);
    }
  }

  async function onFile(kind: "photo" | "resume", file?: File) {
    if (!file) return;
    try {
      if (kind === "photo") await profileApi.uploadPhoto(file);
      else await profileApi.uploadResume(file);
      await refreshProfile();
      toast(kind === "photo" ? "Photo updated" : "Resume uploaded", "ok");
    } catch (e) {
      toast(e instanceof ApiError ? e.message : "Upload failed", "err");
    }
  }

  const steps = ["About you", "Skills & roles", "How you want to build", "Photo & resume"];

  return (
    <div className="grain min-h-screen bg-canvas px-4 py-10">
      <div className="mx-auto max-w-2xl">
        <p className="text-[11px] font-semibold uppercase tracking-[0.12em] text-faint">Set up your builder card</p>
        <h1 className="mt-1 text-[28px] font-semibold tracking-tight">Tell KRU who you are</h1>
        <p className="mt-2 text-[14px] text-muted">
          Discovery only shows complete profiles. You need a bio, at least one skill, and one role.
        </p>
        <ol className="mt-6 flex gap-2">
          {steps.map((s, i) => (
            <li key={s} className={cn("h-1.5 flex-1 rounded-full", i <= step ? "bg-primary" : "bg-line")} />
          ))}
        </ol>
        <p className="mt-2 text-[12px] font-medium text-muted">
          Step {step + 1} of {steps.length} · {steps[step]}
        </p>

        <div className="mt-6 rounded-[1.5rem] border border-line/80 bg-surface p-6 shadow-[var(--shadow-card)]">
          {step === 0 ? (
            <div className="flex flex-col gap-4">
              <Field label="Headline">
                <Input value={headline} onChange={(e) => setHeadline(e.target.value)} placeholder="Full-stack builder · agents & product" />
              </Field>
              <Field label="Bio" hint="At least 20 characters. What do you want to build, and how do you like to work?">
                <Textarea value={bio} onChange={(e) => setBio(e.target.value)} maxLength={4000} />
              </Field>
              <div className="grid gap-4 sm:grid-cols-2">
                <Field label="City">
                  <Input value={city} onChange={(e) => setCity(e.target.value)} />
                </Field>
                <Field label="Country">
                  <Input value={country} onChange={(e) => setCountry(e.target.value)} />
                </Field>
              </div>
              <Field label="Experience">
                <Select value={experience} onChange={(e) => setExperience(e.target.value)}>
                  <option value="beginner">Beginner</option>
                  <option value="intermediate">Intermediate</option>
                  <option value="advanced">Advanced</option>
                  <option value="expert">Expert</option>
                </Select>
              </Field>
            </div>
          ) : null}

          {step === 1 ? (
            <div className="flex flex-col gap-6">
              <TagPicker label="Roles (pick the ones you play)" items={roles.data ?? []} selected={roleIds} onChange={setRoleIds} />
              <TagPicker label="Skills" items={skills.data ?? []} selected={skillIds} onChange={setSkillIds} />
              <TagPicker label="Project interests" items={interests.data ?? []} selected={interestIds} onChange={setInterestIds} />
            </div>
          ) : null}

          {step === 2 ? (
            <div className="flex flex-col gap-4">
              <Field label="Looking for">
                <Select value={looking} onChange={(e) => setLooking(e.target.value)}>
                  <option value="project">Projects</option>
                  <option value="hackathon">Hackathons</option>
                  <option value="both">Both</option>
                </Select>
              </Field>
              <Field label="Project intent" hint="Have a project? You’ll see people who want one. Want a project? You’ll see owners recruiting.">
                <Select value={intent} onChange={(e) => setIntent(e.target.value)}>
                  <option value="want_project">I want a project</option>
                  <option value="have_project">I have a project</option>
                  <option value="both">Both</option>
                </Select>
              </Field>
              <Field label="Availability">
                <Select value={availability} onChange={(e) => setAvailability(e.target.value)}>
                  <option value="available">Open to teaming up</option>
                  <option value="busy">Busy</option>
                  <option value="unavailable">Unavailable</option>
                </Select>
              </Field>
              <label className="flex items-center gap-2 text-[14px]">
                <input type="checkbox" checked={remote} onChange={(e) => setRemote(e.target.checked)} className="h-4 w-4 rounded accent-primary" />
                Remote is OK
              </label>
            </div>
          ) : null}

          {step === 3 ? (
            <div className="flex flex-col gap-4">
              <Field label="Profile photo" hint="JPG, PNG, or WebP.">
                <input type="file" accept="image/jpeg,image/png,image/webp" onChange={(e) => onFile("photo", e.target.files?.[0])} />
              </Field>
              <Field label="Resume (PDF)" hint="Optional, but it helps people decide faster.">
                <input type="file" accept="application/pdf" onChange={(e) => onFile("resume", e.target.files?.[0])} />
              </Field>
            </div>
          ) : null}

          <div className="mt-8 flex justify-between gap-3">
            <Button variant="ghost" disabled={step === 0 || busy} onClick={() => setStep((s) => s - 1)}>
              Back
            </Button>
            {step < 3 ? (
              <Button disabled={busy} onClick={() => save(step + 1)}>
                {busy ? "Saving…" : "Continue"}
              </Button>
            ) : (
              <Button disabled={busy} onClick={finish}>
                {busy ? "Saving…" : "Enter KRU"}
              </Button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}

function TagPicker({
  label,
  items,
  selected,
  onChange,
}: {
  label: string;
  items: CatalogItem[];
  selected: number[];
  onChange: (ids: number[]) => void;
}) {
  const [q, setQ] = useState("");
  const filtered = items.filter((i) => i.name.toLowerCase().includes(q.toLowerCase()));
  function toggle(id: number) {
    onChange(selected.includes(id) ? selected.filter((x) => x !== id) : [...selected, id]);
  }
  return (
    <div>
      <div className="mb-2 text-[12px] font-semibold">{label}</div>
      <Input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Filter…" className="mb-2 h-9" />
      <div className="flex max-h-48 flex-wrap gap-2 overflow-y-auto">
        {filtered.map((i) => {
          const on = selected.includes(i.id);
          return (
            <button
              key={i.id}
              type="button"
              onClick={() => toggle(i.id)}
              className={cn(
                "rounded-full border px-3 py-1 text-[12px] font-medium",
                on ? "border-transparent bg-primary-soft text-primary-deep" : "border-line/80 bg-inset text-muted",
              )}
            >
              {i.name}
            </button>
          );
        })}
      </div>
    </div>
  );
}
