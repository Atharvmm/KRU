import { Flag, Github, Globe, Linkedin, MapPin } from "lucide-react";
import { useState } from "react";
import { Link } from "react-router-dom";
import { ResumeLink } from "@/components/ResumeLink";
import { Avatar } from "@/components/ui/Avatar";
import { Chip } from "@/components/ui/Card";
import { ReportDialog } from "@/components/ReportDialog";
import { useAuth } from "@/hooks/useAuth";
import { PROFILE_MEDIA_ENABLED } from "@/lib/config";
import { cardHasResume } from "@/lib/media";
import { cn } from "@/lib/cn";
import { availabilityLabel, experienceLabel, intentLabel, summarizeCommitments } from "@/lib/format";
import type { ProfileCard, ScoreBreakdown } from "@/types/api";

export function ScoreBar({ breakdown, score, compact }: { breakdown?: ScoreBreakdown; score?: number; compact?: boolean }) {
  if (score === undefined) return null;
  const skills = (breakdown?.skill_fit ?? 0) + (breakdown?.role_fit ?? 0);
  const goals = (breakdown?.interest_overlap ?? 0) + (breakdown?.shared_context ?? 0);
  const time = (breakdown?.availability ?? 0) + (breakdown?.experience ?? 0) + (breakdown?.location ?? 0);
  const total = skills + goals + time;
  const showSplit = Boolean(breakdown) && total > 0;
  if (compact) {
    return (
      <div className="flex items-center gap-3 rounded-2xl border border-line/80 bg-inset/50 px-3.5 py-2.5">
        <div className="flex shrink-0 items-baseline gap-1">
          <span className="text-[22px] font-extrabold tracking-tight text-primary-deep">{Math.round(score)}%</span>
          <span className="text-[10px] font-semibold uppercase tracking-[0.08em] text-faint">Affinity</span>
        </div>
        {showSplit ? (
          <div className="min-w-0 flex-1">
            <div className="flex h-1.5 w-full overflow-hidden rounded-full bg-line">
              <div className="h-full bg-primary-deep" style={{ width: `${(skills / total) * 100}%` }} />
              <div className="h-full bg-primary" style={{ width: `${(goals / total) * 100}%` }} />
              <div className="h-full bg-amber" style={{ width: `${(time / total) * 100}%` }} />
            </div>
            <div className="mt-1 flex justify-between text-[10px] font-medium text-faint">
              <span className="text-primary-deep">Skills</span>
              <span className="text-primary-deep">Goals</span>
              <span className="text-amber-deep">Fit</span>
            </div>
          </div>
        ) : null}
      </div>
    );
  }
  return (
    <div className="min-w-[170px] rounded-2xl border border-line/80 bg-inset/50 p-4">
      <div className="flex items-baseline gap-1.5">
        <span className="text-3xl font-extrabold tracking-tight text-primary-deep">{Math.round(score)}%</span>
        <span className="text-[10px] font-semibold uppercase tracking-[0.08em] text-faint">Affinity</span>
      </div>
      {showSplit ? (
        <>
          <div className="mt-2 flex h-2 w-full overflow-hidden rounded-full bg-line">
            <div className="h-full bg-primary-deep" style={{ width: `${(skills / total) * 100}%` }} />
            <div className="h-full bg-primary" style={{ width: `${(goals / total) * 100}%` }} />
            <div className="h-full bg-amber" style={{ width: `${(time / total) * 100}%` }} />
          </div>
          <div className="mt-1.5 flex justify-between text-[10px] font-medium text-faint">
            <span className="text-primary-deep">Skills</span>
            <span className="text-primary-deep">Goals</span>
            <span className="text-amber-deep">Fit</span>
          </div>
        </>
      ) : null}
    </div>
  );
}

export function BuilderCard({
  card,
  score,
  breakdown,
  compact,
  linkedName = true,
  onNameClick,
}: {
  card: ProfileCard;
  score?: number;
  breakdown?: ScoreBreakdown;
  compact?: boolean;
  linkedName?: boolean;
  onNameClick?: () => void;
}) {
  const [report, setReport] = useState(false);
  const { user } = useAuth();
  const loc = [card.location_city, card.location_country].filter(Boolean).join(", ");
  const availabilityText = availabilityLabel(card.availability);
  const intentText = intentLabel(card.project_intent);
  const isOwn = user?.id === card.user_id;
  const hasLinks = Boolean(
    (PROFILE_MEDIA_ENABLED && cardHasResume(card)) || card.github_url || card.linkedin_url || card.portfolio_url,
  );
  const commitments = summarizeCommitments(card.commitments);
  const nameClass = cn(
    "font-bold tracking-tight text-ink hover:text-primary-deep",
    compact ? "text-[18px] leading-snug" : "text-2xl",
  );

  return (
    <div className={cn("min-w-0", compact ? "space-y-4" : "space-y-6")}>
      <div
        className={cn(
          "flex flex-col gap-4",
          !compact && "md:flex-row md:items-start md:justify-between md:gap-5",
        )}
      >
        <div className="flex min-w-0 items-start gap-4">
          <Avatar src={card.avatar_url} name={card.full_name} size={compact ? "lg" : "xl"} />
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              {onNameClick ? (
                <button type="button" onClick={onNameClick} className={nameClass}>
                  {card.full_name}
                </button>
              ) : linkedName ? (
                <Link to={`/people/${card.user_id}`} className={nameClass}>
                  {card.full_name}
                </Link>
              ) : (
                <span className={cn(nameClass, "hover:text-ink")}>{card.full_name}</span>
              )}
              {card.is_pro ? (
                <span className="rounded-full bg-primary-soft px-2 py-0.5 text-[11px] font-semibold text-primary-deep">
                  PRO
                </span>
              ) : null}
              {!compact && card.experience_level ? <Chip>{experienceLabel(card.experience_level)}</Chip> : null}
            </div>
            {card.headline ? <p className="mt-1 text-[14px] leading-snug text-muted">{card.headline}</p> : null}
            {compact ? (
              <div className="mt-2.5 flex flex-wrap gap-1.5">
                {card.experience_level ? <Chip>{experienceLabel(card.experience_level)}</Chip> : null}
                {loc ? (
                  <Chip>
                    <MapPin size={12} /> {loc}
                    {card.is_remote_ok ? " · remote ok" : ""}
                  </Chip>
                ) : null}
                {availabilityText ? <Chip tone="sage">{availabilityText}</Chip> : null}
                {intentText ? <Chip>{intentText}</Chip> : null}
              </div>
            ) : loc || availabilityText || intentText ? (
              <div className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-[13px] text-muted">
                {loc ? (
                  <span className="inline-flex items-center gap-1">
                    <MapPin size={14} /> {loc}
                    {card.is_remote_ok ? " · remote ok" : ""}
                  </span>
                ) : null}
                {availabilityText ? <span className="text-sage-deep">{availabilityText}</span> : null}
                {intentText ? <span>{intentText}</span> : null}
              </div>
            ) : null}
          </div>
        </div>
        <ScoreBar score={score} breakdown={breakdown} compact={compact} />
      </div>

      {card.bio ? (
        <blockquote className="hand-note min-w-0 max-w-full overflow-hidden rounded-r-xl border-l-2 border-primary-deep bg-amber-soft/60 py-2 pl-4 pr-3 text-[15px] leading-relaxed break-words text-ink [overflow-wrap:anywhere]">
          {card.bio}
        </blockquote>
      ) : null}

      {card.roles?.length ? (
        <div>
          <div className="mb-2 text-[11px] font-semibold uppercase tracking-[0.08em] text-faint">Roles</div>
          <div className="flex flex-wrap gap-2">
            {card.roles.map((r) => (
              <Chip key={r.id} tone="primary">
                {r.name}
              </Chip>
            ))}
          </div>
        </div>
      ) : null}

      {card.skills?.length ? (
        <div>
          <div className="mb-2 text-[11px] font-semibold uppercase tracking-[0.08em] text-faint">Skills</div>
          <div className="flex flex-wrap gap-2">
            {card.skills.map((s) => (
              <Chip key={s.id}>#{s.name}</Chip>
            ))}
          </div>
        </div>
      ) : null}

      {card.interests?.length ? (
        <div>
          <div className="mb-2 text-[11px] font-semibold uppercase tracking-[0.08em] text-faint">Interests</div>
          <div className="flex flex-wrap gap-2">
            {card.interests.map((s) => (
              <Chip key={s.id} tone="amber">
                {s.name}
              </Chip>
            ))}
          </div>
        </div>
      ) : null}

      {commitments.length ? (
        <div className="rounded-2xl border border-amber/30 bg-amber-soft/50 p-3 text-[13px]">
          <div className="font-semibold text-amber-deep">Currently committed</div>
          {commitments.map((c) => (
            <div key={c.key} className="mt-1 text-muted">
              {c.text}
              {c.when ? <span className="text-faint"> · {c.when}</span> : null}
            </div>
          ))}
        </div>
      ) : null}

      {hasLinks || !isOwn ? (
        <div className="flex flex-wrap items-center gap-2">
          {PROFILE_MEDIA_ENABLED && cardHasResume(card) ? (
            <ResumeLink
              userId={card.user_id}
              legacyUrl={card.resume_url}
              className="inline-flex h-9 items-center rounded-full border border-line/80 bg-surface px-3 text-[12px] font-medium hover:bg-inset disabled:opacity-60"
            >
              View resume
            </ResumeLink>
          ) : null}
          {card.github_url ? (
            <a href={card.github_url} target="_blank" rel="noreferrer" className="rounded-full border border-line/80 p-2 text-muted hover:bg-inset hover:text-ink">
              <Github size={16} />
            </a>
          ) : null}
          {card.linkedin_url ? (
            <a href={card.linkedin_url} target="_blank" rel="noreferrer" className="rounded-full border border-line/80 p-2 text-muted hover:bg-inset hover:text-ink">
              <Linkedin size={16} />
            </a>
          ) : null}
          {card.portfolio_url ? (
            <a href={card.portfolio_url} target="_blank" rel="noreferrer" className="rounded-full border border-line/80 p-2 text-muted hover:bg-inset hover:text-ink">
              <Globe size={16} />
            </a>
          ) : null}
          {!isOwn ? (
            <button
              type="button"
              onClick={() => setReport(true)}
              className="ml-auto inline-flex items-center gap-1 text-[12px] text-muted hover:text-danger"
            >
              <Flag size={14} /> Report
            </button>
          ) : null}
        </div>
      ) : null}
      {!isOwn ? <ReportDialog userId={card.user_id} open={report} onClose={() => setReport(false)} /> : null}
    </div>
  );
}
