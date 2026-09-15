import { Link } from "react-router-dom";
import { Logo } from "@/components/Logo";
import { Button } from "@/components/ui/Button";

export function LandingPage() {
  return (
    <div className="grain min-h-screen bg-canvas">
      <header className="mx-auto flex max-w-6xl items-center justify-between px-5 py-5">
        <Logo />
        <div className="flex items-center gap-2">
          <Link to="/login">
            <Button variant="ghost">Log in</Button>
          </Link>
          <Link to="/register">
            <Button>Join KRU</Button>
          </Link>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-5 pb-20 pt-10 sm:pt-16">
        <p className="font-mono text-[11px] font-semibold uppercase tracking-[0.06em] text-sage-deep">
          Collaboration matching
        </p>
        <h1 className="mt-3 max-w-3xl text-[32px] font-bold leading-[38px] tracking-[-0.02em] text-ink sm:text-[44px] sm:leading-[52px] sm:tracking-[-0.03em]">
          Find the teammates you’d actually ship with.
        </h1>
        <p className="mt-4 max-w-xl text-[16px] leading-[26px] text-muted">
          KRU helps ambitious builders discover collaborators for hackathons, startups, and side
          projects — then talk, commit, and work in one place.
        </p>
        <div className="mt-8 flex flex-wrap gap-3">
          <Link to="/register">
            <Button size="lg">Create your profile</Button>
          </Link>
          <Link to="/login">
            <Button size="lg" variant="secondary">
              I already have an account
            </Button>
          </Link>
        </div>
        <div className="mt-16 grid gap-4 sm:grid-cols-3">
          {[
            { t: "Discover", d: "Swipe through builders ranked by skills, roles, and intent. Skip is unlimited; builds are paced so matches stay meaningful." },
            { t: "Match", d: "A like only becomes a conversation when both people opt in. Incoming requests live in one inbox." },
            { t: "Build", d: "Chat, group rooms, and a team kanban — so the work doesn’t scatter across five tools." },
          ].map((x) => (
            <div key={x.t} className="rounded-2xl border border-line bg-surface p-6 shadow-[var(--shadow-card)]">
              <h2 className="text-[18px] font-semibold">{x.t}</h2>
              <p className="mt-2 text-[14px] leading-6 text-muted">{x.d}</p>
            </div>
          ))}
        </div>
      </main>
    </div>
  );
}
