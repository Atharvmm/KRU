import { useMemo, useRef, useState, type DragEvent, type ReactNode } from "react";
import { useNavigate } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Check, FileText, ImagePlus, Search, Upload, X } from "lucide-react";
import { BuilderCard } from "@/components/BuilderCard";
import { Avatar } from "@/components/ui/Avatar";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Field, Input, RequiredMark, Textarea } from "@/components/ui/Field";
import { LocationFields } from "@/components/ui/LocationFields";
import { OptionSelect } from "@/components/ui/OptionSelect";
import { catalogApi, profileApi } from "@/lib/endpoints";
import { PROFILE_MEDIA_ENABLED } from "@/lib/config";
import { useAuth } from "@/hooks/useAuth";
import { useToast } from "@/hooks/useToast";
import { ApiError } from "@/lib/api";
import { cn } from "@/lib/cn";
import { BIO_MAX } from "@/lib/format";
import type { CatalogItem, ProfileCard, ProfileUpdate } from "@/types/api";

const CATEGORY_LABELS: Record<string, string> = {
  frontend: "Frontend",
  backend: "Backend",
  mobile: "Mobile",
  data: "Data",
  ai: "AI",
  cloud: "Cloud",
  devops: "DevOps",
  web3: "Web3",
  design: "Design",
  product: "Product",
  business: "Business",
  hardware: "Hardware",
  other: "Other",
};

/** Role slug → skill categories, used to surface LinkedIn-style “suggested for you” chips. */
const ROLE_SKILL_CATEGORIES: Record<string, string[]> = {
  "frontend-developer": ["frontend"],
  "backend-developer": ["backend"],
  "full-stack-developer": ["frontend", "backend"],
  "mobile-developer": ["mobile"],
  "ai-ml-engineer": ["ai"],
  "data-scientist": ["data", "ai"],
  "devops-cloud-engineer": ["devops", "cloud"],
  "ui-ux-designer": ["design"],
  "product-manager": ["product", "business"],
  "founder-business": ["business", "product"],
  "presenter-pitch-lead": ["business"],
  "hardware-embedded-engineer": ["hardware"],
  researcher: ["ai", "other"],
};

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
  const [photoPreview, setPhotoPreview] = useState<string | null>(null);
  const [resumeName, setResumeName] = useState<string | null>(null);
  const [uploading, setUploading] = useState<"photo" | "resume" | null>(null);
  const photoObjectUrl = useRef<string | null>(null);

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

  function missingOnStep(current: number) {
    if (current === 0) {
      if (!headline.trim()) return "Add a headline — the line under your name on your card.";
      if (bio.trim().length < 20) return "Write a short bio (at least 20 characters) so people know how you work.";
      if (!country.trim()) return "Choose your country.";
      if (!city.trim()) return "Choose your city.";
    }
    if (current === 1) {
      if (!roleIds.length) return "Pick at least one role.";
      if (!skillIds.length) return "Add at least one skill.";
    }
    return "";
  }

  async function save(next?: number) {
    const problem = missingOnStep(step);
    if (problem) {
      toast(problem, "err");
      return;
    }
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
    for (const i of [0, 1]) {
      const problem = missingOnStep(i);
      if (problem) {
        toast(problem, "err");
        setStep(i);
        return;
      }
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
    if (!file || !PROFILE_MEDIA_ENABLED) return;
    const photoOk = ["image/jpeg", "image/png", "image/webp"].includes(file.type);
    const resumeOk = file.type === "application/pdf";
    if (kind === "photo" && !photoOk) {
      toast("Use a JPG, PNG, or WebP image.", "err");
      return;
    }
    if (kind === "resume" && !resumeOk) {
      toast("Resume must be a PDF.", "err");
      return;
    }
    if (kind === "photo") {
      if (photoObjectUrl.current) URL.revokeObjectURL(photoObjectUrl.current);
      const url = URL.createObjectURL(file);
      photoObjectUrl.current = url;
      setPhotoPreview(url);
    } else {
      setResumeName(file.name);
    }
    setUploading(kind);
    try {
      if (kind === "photo") await profileApi.uploadPhoto(file);
      else await profileApi.uploadResume(file);
      await refreshProfile();
      toast(kind === "photo" ? "Photo updated" : "Resume uploaded", "ok");
    } catch (e) {
      toast(e instanceof ApiError ? e.message : "Upload failed", "err");
    } finally {
      setUploading(null);
    }
  }

  const steps = ["About you", "Skills & roles", "How you want to build", "Photo & resume"];
  const selectedRoles = (roles.data ?? []).filter((r) => roleIds.includes(r.id));
  const preview = useMemo<ProfileCard>(() => {
    const picked = (items: CatalogItem[] | undefined, ids: number[]) =>
      (items ?? []).filter((item) => ids.includes(item.id)).map((item) => ({ id: item.id, name: item.name }));
    return {
      user_id: profile?.user_id ?? 0,
      full_name: profile?.full_name || "You",
      avatar_url: photoPreview || profile?.avatar_url,
      headline: headline.trim(),
      bio: bio.trim(),
      experience_level: experience,
      location_city: city.trim(),
      location_country: country.trim(),
      is_remote_ok: step >= 2 && remote,
      availability: step >= 2 ? availability : "",
      looking_for: looking,
      project_intent: step >= 2 ? intent : "",
      resume_url: profile?.resume_url,
      has_resume: Boolean(profile?.has_resume || profile?.resume_url),
      portfolio_url: profile?.portfolio_url,
      github_url: profile?.github_url,
      linkedin_url: profile?.linkedin_url,
      is_pro: profile?.is_pro ?? false,
      skills: picked(skills.data, skillIds).map((s) => ({ ...s, proficiency: "comfortable" })),
      roles: picked(roles.data, roleIds),
      interests: picked(interests.data, interestIds),
      hackathons: profile?.hackathons ?? [],
      commitments: profile?.commitments ?? [],
    };
  }, [
    profile,
    photoPreview,
    headline,
    bio,
    experience,
    city,
    country,
    step,
    remote,
    availability,
    looking,
    intent,
    skillIds,
    roleIds,
    interestIds,
    skills.data,
    roles.data,
    interests.data,
  ]);

  return (
    <div className="grain min-h-screen bg-canvas px-4 py-10">
      <div className="mx-auto max-w-6xl">
        <p className="text-[11px] font-semibold uppercase tracking-[0.12em] text-faint">Set up your builder card</p>
        <h1 className="mt-1 text-[28px] font-semibold tracking-tight">Tell KRU who you are</h1>
        <p className="mt-2 max-w-2xl text-[14px] text-muted">
          Discovery only shows complete profiles. You need a bio, at least one skill, and one role.
        </p>
        <ol className="mt-6 flex max-w-2xl gap-2">
          {steps.map((s, i) => (
            <li key={s} className={cn("h-1.5 flex-1 rounded-full", i <= step ? "bg-primary" : "bg-line")} />
          ))}
        </ol>
        <p className="mt-2 text-[12px] font-medium text-muted">
          Step {step + 1} of {steps.length} · {steps[step]}
        </p>
        {step < 3 ? (
          <p className="mt-1 text-[12px] text-muted">
            Fields marked <span className="font-semibold text-primary">*</span> are required.
          </p>
        ) : null}

        <div className="mt-6 grid items-start gap-6 lg:grid-cols-[minmax(0,42rem)_minmax(0,22rem)]">
        <div className="min-w-0 rounded-[1.5rem] border border-line/80 bg-surface p-6 shadow-[var(--shadow-card)]">
          {step === 0 ? (
            <div className="flex flex-col gap-4">
              <Field
                label="Headline"
                required
                hint="The line under your name. Your role, stack, or what you’re known for."
              >
                <Input
                  required
                  value={headline}
                  onChange={(e) => setHeadline(e.target.value)}
                  placeholder="Full-stack builder · agents & product"
                />
              </Field>
              <Field
                label="Bio"
                required
                hint={`At least 20 characters, up to ${BIO_MAX}. What do you want to build, and how do you like to work? ${bio.length}/${BIO_MAX}`}
              >
                <Textarea
                  required
                  value={bio}
                  maxLength={BIO_MAX}
                  onChange={(e) => setBio(e.target.value.slice(0, BIO_MAX))}
                />
              </Field>
              <LocationFields required country={country} city={city} onCountry={setCountry} onCity={setCity} />
              <Field label="Experience" required>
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
            </div>
          ) : null}

          {step === 1 ? (
            <div className="flex flex-col gap-7">
              <ChoiceGrid
                label="Roles you play"
                required
                hint="Pick one or more. We’ll suggest skills that fit."
                items={roles.data ?? []}
                selected={roleIds}
                onChange={setRoleIds}
              />
              <SkillPicker
                required
                items={skills.data ?? []}
                selected={skillIds}
                onChange={setSkillIds}
                selectedRoles={selectedRoles}
              />
              <InterestPicker items={interests.data ?? []} selected={interestIds} onChange={setInterestIds} />
            </div>
          ) : null}

          {step === 2 ? (
            <div className="flex flex-col gap-4">
              <Field label="Looking for" required>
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
              <Field
                label="Project intent"
                required
                hint="Have a project? You’ll see people who want one. Want a project? You’ll see owners recruiting."
              >
                <OptionSelect
                  aria-label="Project intent"
                  value={intent}
                  onChange={setIntent}
                  options={[
                    { value: "want_project", label: "I want a project" },
                    { value: "have_project", label: "I have a project" },
                    { value: "both", label: "Both" },
                  ]}
                />
              </Field>
              <Field
                label="Availability"
                required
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
              <label className="flex items-center gap-2 text-[14px]">
                <input
                  type="checkbox"
                  checked={remote}
                  onChange={(e) => setRemote(e.target.checked)}
                  className="h-4 w-4 rounded accent-primary"
                />
                Remote is OK
              </label>
            </div>
          ) : null}

          {step === 3 ? (
            <div className="flex flex-col gap-4">
              {PROFILE_MEDIA_ENABLED ? (
                <DropZone
                  label="Profile photo"
                  hint="Optional. JPG, PNG, or WebP."
                  accept="image/jpeg,image/png,image/webp"
                  cta={photoPreview || profile?.avatar_url ? "Replace photo" : "Choose photo"}
                  emptyTitle="Click to upload a photo"
                  emptyBody="or drag and drop it here"
                  icon={<ImagePlus size={22} strokeWidth={1.75} />}
                  uploading={uploading === "photo"}
                  preview={
                    photoPreview || profile?.avatar_url ? (
                      <Avatar src={photoPreview || profile?.avatar_url} name={profile?.full_name} size="lg" />
                    ) : null
                  }
                  onFile={(file) => void onFile("photo", file)}
                />
              ) : (
                <Field
                  label="Profile photo"
                  hint="Photo upload is paused until storage is ready. Your initials will show on your card."
                >
                  <div className="flex items-center gap-3">
                    <Avatar name={profile?.full_name} size="lg" />
                    <p className="text-[13px] text-muted">You can add a photo later.</p>
                  </div>
                </Field>
              )}
              {PROFILE_MEDIA_ENABLED ? (
                <DropZone
                  label="Resume"
                  hint="Optional PDF — it helps people decide faster."
                  accept="application/pdf"
                  cta={resumeName || profile?.has_resume || profile?.resume_url ? "Replace PDF" : "Choose PDF"}
                  emptyTitle="Click to upload your resume"
                  emptyBody="PDF only — or drop the file here"
                  icon={<FileText size={22} strokeWidth={1.75} />}
                  uploading={uploading === "resume"}
                  preview={
                    resumeName || profile?.has_resume || profile?.resume_url ? (
                      <div className="flex min-w-0 items-center gap-3">
                        <div className="flex h-12 w-12 items-center justify-center rounded-2xl bg-primary-soft text-primary-deep">
                          <FileText size={20} />
                        </div>
                        <div className="min-w-0">
                          <p className="truncate text-[14px] font-semibold">{resumeName || "Resume uploaded"}</p>
                          <p className="text-[12px] text-muted">PDF on your profile</p>
                        </div>
                      </div>
                    ) : null
                  }
                  onFile={(file) => void onFile("resume", file)}
                />
              ) : (
                <Field label="Resume" hint="Resume upload is paused until storage is ready.">
                  <p className="text-[13px] text-muted">You can add a PDF later.</p>
                </Field>
              )}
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
        <aside className="min-w-0 lg:sticky lg:top-6">
          <Card className="overflow-hidden rounded-[1.5rem]">
            <BuilderCard card={preview} linkedName={false} />
          </Card>
          <p className="mt-3 text-[12px] leading-5 text-muted">
            {headline.trim() && bio.trim().length >= 20 && roleIds.length && skillIds.length
              ? "This is what other builders see when they swipe."
              : "Add more details to see how your card looks."}
          </p>
        </aside>
        </div>
      </div>
    </div>
  );
}

function ChoiceGrid({
  label,
  hint,
  required,
  items,
  selected,
  onChange,
}: {
  label: string;
  hint: string;
  required?: boolean;
  items: CatalogItem[];
  selected: number[];
  onChange: (ids: number[]) => void;
}) {
  function toggle(id: number) {
    onChange(selected.includes(id) ? selected.filter((x) => x !== id) : [...selected, id]);
  }
  return (
    <div>
      <SectionLabel label={label} count={selected.length} hint={hint} required={required} />
      <div className="mt-3 grid grid-cols-2 gap-2">
        {items.map((item) => {
          const on = selected.includes(item.id);
          return (
            <button
              key={item.id}
              type="button"
              onClick={() => toggle(item.id)}
              className={cn(
                "flex items-center justify-between gap-3 rounded-2xl border px-3.5 py-3 text-left text-[13px] font-semibold",
                on
                  ? "border-transparent bg-primary-soft text-primary-deep"
                  : "border-line/80 bg-inset/60 text-ink hover:border-line-strong hover:bg-inset",
              )}
            >
              <span>{item.name}</span>
              <span
                className={cn(
                  "flex h-5 w-5 shrink-0 items-center justify-center rounded-full border",
                  on ? "border-transparent bg-primary text-on-primary" : "border-line-strong text-transparent",
                )}
              >
                <Check size={12} strokeWidth={3} />
              </span>
            </button>
          );
        })}
      </div>
    </div>
  );
}

function SkillPicker({
  items,
  selected,
  onChange,
  selectedRoles,
  required,
}: {
  items: CatalogItem[];
  selected: number[];
  onChange: (ids: number[]) => void;
  selectedRoles: CatalogItem[];
  required?: boolean;
}) {
  const [q, setQ] = useState("");
  const [tab, setTab] = useState<string>("suggested");

  const categories = useMemo(() => {
    const seen: string[] = [];
    for (const item of items) {
      const key = item.category || "other";
      if (!seen.includes(key)) seen.push(key);
    }
    return seen;
  }, [items]);

  const selectedSet = useMemo(() => new Set(selected), [selected]);
  const selectedItems = items.filter((i) => selectedSet.has(i.id));

  const suggestedCats = useMemo(() => {
    const cats = new Set<string>();
    for (const role of selectedRoles) {
      for (const cat of ROLE_SKILL_CATEGORIES[role.slug] ?? []) cats.add(cat);
    }
    return cats;
  }, [selectedRoles]);

  const suggested = useMemo(
    () => roundRobinSkills(items, selectedSet, suggestedCats, 10),
    [items, selectedSet, suggestedCats],
  );

  const query = q.trim().toLowerCase();
  const matches = query
    ? items.filter((i) => !selectedSet.has(i.id) && i.name.toLowerCase().includes(query)).slice(0, 8)
    : [];

  const browseItems = items.filter((i) => {
    if (selectedSet.has(i.id)) return false;
    if (tab === "suggested") return false;
    return (i.category || "other") === tab;
  });

  function add(id: number) {
    if (selectedSet.has(id)) return;
    onChange([...selected, id]);
    setQ("");
  }

  function remove(id: number) {
    onChange(selected.filter((x) => x !== id));
  }

  const suggestionHeading =
    selectedRoles.length === 1 ? `Suggested for ${selectedRoles[0].name}` : "Suggested for your roles";

  return (
    <div>
      <SectionLabel
        label="Skills"
        required={required}
        count={selected.length}
        hint="At least one. Type to add — faster than hunting a long list."
      />
      {selectedItems.length ? (
        <div className="mt-3 flex flex-wrap gap-1.5">
          {selectedItems.map((item) => (
            <button
              key={item.id}
              type="button"
              onClick={() => remove(item.id)}
              className="inline-flex items-center gap-1 rounded-full bg-primary-soft py-1 pl-3 pr-2 text-[12px] font-medium text-primary-deep"
            >
              {item.name}
              <X size={12} strokeWidth={2.5} />
            </button>
          ))}
        </div>
      ) : null}
      <div className="relative mt-3">
        <Search size={16} className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-faint" />
        <Input
          value={q}
          onChange={(e) => setQ(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault();
              if (matches[0]) add(matches[0].id);
            }
          }}
          placeholder="Type a skill, then press Enter"
          className="pl-10"
        />
      </div>
      {query ? (
        <ul className="mt-2 overflow-hidden rounded-2xl border border-line/80 bg-surface">
          {matches.length ? (
            matches.map((item) => (
              <li key={item.id} className="border-b border-line/60 last:border-b-0">
                <button
                  type="button"
                  onClick={() => add(item.id)}
                  className="flex w-full items-center justify-between gap-3 px-3.5 py-2.5 text-left hover:bg-inset"
                >
                  <span className="text-[13px] font-medium">{item.name}</span>
                  <span className="text-[11px] text-muted">{categoryLabel(item.category)}</span>
                </button>
              </li>
            ))
          ) : (
            <li className="px-3.5 py-3 text-[13px] text-muted">No matching skills</li>
          )}
        </ul>
      ) : (
        <div className="mt-4 space-y-4">
          {suggested.length ? (
            <div>
              <p className="mb-2 text-[12px] font-semibold text-muted">{suggestionHeading}</p>
              <div className="flex flex-wrap gap-2">
                {suggested.map((item) => (
                  <Chip key={item.id} on={false} onClick={() => add(item.id)}>
                    {item.name}
                  </Chip>
                ))}
              </div>
            </div>
          ) : selectedRoles.length === 0 ? (
            <p className="text-[13px] text-muted">Pick a role above and we’ll suggest matching skills.</p>
          ) : null}
          <div>
            <p className="mb-2 text-[12px] font-semibold text-muted">Or browse by category</p>
            <div className="overflow-hidden rounded-2xl border border-line/80">
              <div className="flex flex-wrap gap-1 bg-inset px-2 py-2" role="tablist" aria-label="Skill categories">
                {categories.map((cat) => {
                  const active = tab === cat;
                  return (
                    <button
                      key={cat}
                      type="button"
                      role="tab"
                      aria-selected={active}
                      onClick={() => setTab(cat)}
                      className={cn(
                        "rounded-lg px-2.5 py-1.5 text-[11px] font-semibold uppercase tracking-[0.06em]",
                        active
                          ? "bg-surface text-ink shadow-[var(--shadow-card)]"
                          : "text-muted hover:bg-surface/70 hover:text-ink",
                      )}
                    >
                      {categoryLabel(cat)}
                    </button>
                  );
                })}
              </div>
              <div className="border-t border-line/80 bg-surface p-3" role="tabpanel">
                {tab === "suggested" ? (
                  <p className="text-[13px] text-muted">Choose a category to list its skills.</p>
                ) : browseItems.length ? (
                  <>
                    <p className="mb-2 text-[11px] font-semibold uppercase tracking-[0.06em] text-faint">
                      {categoryLabel(tab)} skills
                    </p>
                    <div className="flex flex-wrap gap-2">
                      {browseItems.map((item) => (
                        <Chip key={item.id} on={false} onClick={() => add(item.id)}>
                          {item.name}
                        </Chip>
                      ))}
                    </div>
                  </>
                ) : (
                  <p className="text-[13px] text-muted">You’ve added everything in this category.</p>
                )}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

function InterestPicker({
  items,
  selected,
  onChange,
}: {
  items: CatalogItem[];
  selected: number[];
  onChange: (ids: number[]) => void;
}) {
  const [q, setQ] = useState("");
  const query = q.trim().toLowerCase();
  const filtered = query ? items.filter((i) => i.name.toLowerCase().includes(query)) : items;

  function toggle(id: number) {
    onChange(selected.includes(id) ? selected.filter((x) => x !== id) : [...selected, id]);
  }

  return (
    <div>
      <SectionLabel label="Project interests" count={selected.length} hint="Optional. What kinds of projects pull you in?" />
      <div className="relative mt-3">
        <Search size={16} className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-faint" />
        <Input
          value={q}
          onChange={(e) => setQ(e.target.value)}
          placeholder="Filter interests…"
          className="h-9 pl-10"
        />
      </div>
      <div className="mt-3 flex flex-wrap gap-2">
        {filtered.map((item) => (
          <Chip key={item.id} on={selected.includes(item.id)} onClick={() => toggle(item.id)}>
            {item.name}
          </Chip>
        ))}
      </div>
    </div>
  );
}

function DropZone({
  label,
  hint,
  accept,
  cta,
  emptyTitle,
  emptyBody,
  icon,
  preview,
  uploading,
  onFile,
}: {
  label: string;
  hint: string;
  accept: string;
  cta: string;
  emptyTitle: string;
  emptyBody: string;
  icon: ReactNode;
  preview: ReactNode;
  uploading: boolean;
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
          if (!isFileDrag(e)) return;
          e.preventDefault();
          setOver(true);
        }}
        onDragOver={(e) => {
          if (!isFileDrag(e)) return;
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
          const file = e.dataTransfer.files?.[0];
          if (file) onFile(file);
        }}
        className={cn(
          "flex cursor-pointer flex-col items-center gap-3 rounded-[1.25rem] border-2 border-dashed px-5 py-6 text-center",
          over
            ? "border-primary bg-primary-soft/70 ring-[4px] ring-ring/15"
            : "border-line-strong bg-inset/50 hover:border-primary hover:bg-primary-soft/40",
        )}
      >
        <input
          type="file"
          accept={accept}
          className="sr-only"
          onChange={(e) => {
            const file = e.target.files?.[0];
            e.target.value = "";
            if (file) onFile(file);
          }}
        />
        {preview ? (
          <div className="flex w-full flex-col items-center gap-3 sm:flex-row sm:text-left">{preview}</div>
        ) : (
          <div className="flex h-12 w-12 items-center justify-center rounded-2xl bg-surface text-primary-deep shadow-[var(--shadow-card)]">
            {icon}
          </div>
        )}
        <div>
          <p className="text-[14px] font-semibold">{uploading ? "Uploading…" : preview ? "Looking good" : emptyTitle}</p>
          <p className="mt-0.5 text-[12px] text-muted">{preview ? "Click this box to replace it" : emptyBody}</p>
        </div>
        <span className="inline-flex h-9 items-center gap-1.5 rounded-full border border-line/90 bg-surface px-3.5 text-[13px] font-semibold shadow-[var(--shadow-card)]">
          <Upload size={14} />
          {cta}
        </span>
      </label>
      <p className="mt-1.5 text-[12px] text-muted">{hint}</p>
    </div>
  );
}

function SectionLabel({
  label,
  count,
  hint,
  required,
}: {
  label: string;
  count: number;
  hint: string;
  required?: boolean;
}) {
  return (
    <div>
      <div className="flex items-baseline justify-between gap-3">
        <span className="text-[12px] font-semibold tracking-[0.02em] text-ink">
          {label}
          {required ? <RequiredMark /> : null}
        </span>
        <span className="text-[11px] font-medium text-muted">{count ? `${count} selected` : "None yet"}</span>
      </div>
      <p className="mt-1 text-[12px] text-muted">{hint}</p>
    </div>
  );
}

function Chip({ on, onClick, children }: { on: boolean; onClick: () => void; children: ReactNode }) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        "rounded-full border px-3 py-1.5 text-[12px] font-medium",
        on ? "border-transparent bg-primary-soft text-primary-deep" : "border-line/80 bg-inset text-muted hover:border-line-strong hover:text-ink",
      )}
    >
      {children}
    </button>
  );
}

function categoryLabel(category?: string) {
  if (!category) return "Other";
  return CATEGORY_LABELS[category] ?? category;
}

function roundRobinSkills(items: CatalogItem[], selected: Set<number>, cats: Set<string>, limit: number) {
  const buckets = new Map<string, CatalogItem[]>();
  for (const item of items) {
    if (selected.has(item.id) || !item.category || !cats.has(item.category)) continue;
    const list = buckets.get(item.category) ?? [];
    list.push(item);
    buckets.set(item.category, list);
  }
  const order = [...cats];
  const out: CatalogItem[] = [];
  for (let i = 0; out.length < limit; i++) {
    let added = false;
    for (const cat of order) {
      const item = buckets.get(cat)?.[i];
      if (!item) continue;
      out.push(item);
      added = true;
      if (out.length >= limit) break;
    }
    if (!added) break;
  }
  return out;
}
