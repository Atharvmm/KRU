/** Card bio length. Long enough for a short paragraph, short enough to stay on the card. */
export const BIO_MAX = 400;

export function relativeTime(iso?: string | null) {
  if (!iso) return "";
  const then = new Date(iso).getTime();
  if (Number.isNaN(then)) return "";
  const diff = Date.now() - then;
  const sec = Math.round(diff / 1000);
  if (sec < 45) return "just now";
  const min = Math.round(sec / 60);
  if (min < 60) return `${min}m ago`;
  const hr = Math.round(min / 60);
  if (hr < 24) return `${hr}h ago`;
  const day = Math.round(hr / 24);
  if (day < 14) return `${day}d ago`;
  return new Date(iso).toLocaleDateString(undefined, { month: "short", day: "numeric" });
}

export function formatDate(iso?: string | null) {
  if (!iso) return "";
  return new Date(iso).toLocaleDateString(undefined, {
    month: "short",
    day: "numeric",
    year: "numeric",
  });
}

export function formatRange(start?: string | null, end?: string | null) {
  if (!start) return "";
  const a = formatDate(start);
  const b = end ? formatDate(end) : "";
  return b ? `${a} – ${b}` : a;
}

/** Registration is open until the deadline, or until starts_at when no deadline is set. */
export function isRegistrationOpen(h: {
  status?: string;
  registration_deadline?: string | null;
  starts_at?: string | null;
}) {
  if (h.status === "completed" || h.status === "cancelled") return false;
  const cutoff = h.registration_deadline || h.starts_at;
  if (!cutoff) return false;
  const at = new Date(cutoff).getTime();
  if (Number.isNaN(at)) return false;
  return at > Date.now();
}

export function countdown(iso?: string | null) {
  if (!iso) return "";
  const ms = new Date(iso).getTime() - Date.now();
  if (ms <= 0) return "Started";
  const hours = Math.floor(ms / 3_600_000);
  const days = Math.floor(hours / 24);
  if (days > 0) return `Starts in ${days}d ${hours % 24}h`;
  const mins = Math.floor((ms % 3_600_000) / 60_000);
  return `Starts in ${hours}h ${mins}m`;
}

export function initials(name?: string) {
  if (!name) return "?";
  const parts = name.trim().split(/\s+/).slice(0, 2);
  return parts.map((p) => p[0]?.toUpperCase() ?? "").join("") || "?";
}

export function experienceLabel(level?: string) {
  switch (level) {
    case "beginner":
      return "Beginner";
    case "intermediate":
      return "Intermediate";
    case "advanced":
      return "Advanced";
    case "expert":
      return "Expert";
    default:
      return level || "—";
  }
}

export function intentLabel(intent?: string) {
  switch (intent) {
    case "want_project":
      return "Wants a project";
    case "have_project":
      return "Has a project";
    case "both":
      return "Has & wants projects";
    default:
      return intent || "";
  }
}

export function lookingLabel(v?: string) {
  switch (v) {
    case "project":
      return "Projects";
    case "hackathon":
      return "Hackathons";
    case "both":
      return "Projects & hackathons";
    default:
      return v || "";
  }
}

export function availabilityLabel(v?: string) {
  switch (v) {
    case "available":
      return "Open to teaming up";
    case "busy":
      return "Busy";
    case "unavailable":
      return "Unavailable";
    default:
      return v || "";
  }
}

/** Public, privacy-safe lines for the profile commitment block. */
export function summarizeCommitments(items?: { type: string; title: string; starts_at?: string; ends_at?: string }[]) {
  if (!items?.length) return [];
  const lines: { key: string; text: string; when?: string }[] = [];
  let untitledProjects = 0;
  let untitledHackathons = 0;

  items.forEach((c, i) => {
    const isHackathon = c.type === "hackathon";
    const title = c.title?.trim();
    const unnamed = !title || title.toLowerCase() === "collaboration";
    if (unnamed) {
      if (isHackathon) untitledHackathons += 1;
      else untitledProjects += 1;
      return;
    }
    lines.push({
      key: `${c.type}-${title}-${i}`,
      text: isHackathon ? `Hackathon · ${title}` : `Project · ${title}`,
      when: isHackathon ? formatRange(c.starts_at, c.ends_at) || undefined : undefined,
    });
  });

  if (untitledProjects) {
    lines.push({
      key: "untitled-projects",
      text: untitledProjects === 1 ? "A project" : `${untitledProjects} projects`,
    });
  }
  if (untitledHackathons) {
    lines.push({
      key: "untitled-hackathons",
      text: untitledHackathons === 1 ? "A hackathon" : `${untitledHackathons} hackathons`,
    });
  }
  return lines;
}

export function idsParam(ids?: number[]) {
  return ids && ids.length ? ids.join(",") : undefined;
}

export function qs(params: Record<string, string | number | boolean | undefined>) {
  const sp = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === "" || v === false) continue;
    sp.set(k, String(v));
  }
  const s = sp.toString();
  return s ? `?${s}` : "";
}
