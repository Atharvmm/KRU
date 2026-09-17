import { Bell, Compass, FolderKanban, MessageCircle, Search, Sparkles, Trophy, UserRound } from "lucide-react";
import { NavLink, Outlet, useLocation, useNavigate } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Logo } from "@/components/Logo";
import { Avatar } from "@/components/ui/Avatar";
import { CommandPalette } from "@/components/CommandPalette";
import { useAuth } from "@/hooks/useAuth";
import { ChatSocketProvider } from "@/hooks/useChatSocket";
import { matchApi, notifyApi } from "@/lib/endpoints";
import { cn } from "@/lib/cn";
import { useState } from "react";

const links = [
  { to: "/discover", label: "Discover", icon: Compass },
  { to: "/hackathons", label: "Hackathons", icon: Trophy },
  { to: "/projects", label: "Projects", icon: Sparkles },
  { to: "/matches", label: "Matches", icon: UserRound, badgeKey: "matches" as const },
  { to: "/chat", label: "Chat", icon: MessageCircle },
  { to: "/workspace", label: "Workspace", icon: FolderKanban },
];

export function AppShell() {
  const { profile, isAuthed } = useAuth();
  const loc = useLocation();
  const navigate = useNavigate();
  const [cmd, setCmd] = useState(false);

  const incomingQ = useQuery({
    queryKey: ["requests", "incoming"],
    queryFn: async () => (await matchApi.incoming()).data,
    refetchInterval: 30000,
  });
  const notifyQ = useQuery({
    queryKey: ["notifications"],
    queryFn: async () => notifyApi.list(),
    refetchInterval: 30000,
  });

  const incoming = incomingQ.data?.length ?? 0;
  const unread = notifyQ.data?.meta?.unread_count ?? 0;

  return (
    <ChatSocketProvider enabled={isAuthed}>
    <div className="grain min-h-screen bg-canvas text-ink">
      <header className="sticky top-0 z-50 border-b border-line/40 bg-canvas/70 backdrop-blur-xl">
        <div className="mx-auto flex h-16 max-w-[1560px] items-center justify-between gap-4 px-4 sm:px-6">
          <div className="flex min-w-0 items-center gap-6">
            <Logo />
            <nav className="hidden items-center gap-0.5 rounded-full border border-line/60 bg-surface/80 p-1 shadow-[var(--shadow-card)] xl:flex">
              {links.map((l) => {
                const active = loc.pathname === l.to || loc.pathname.startsWith(l.to + "/");
                return (
                  <NavLink
                    key={l.to}
                    to={l.to}
                    className={cn(
                      "flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-[13px] font-medium",
                      active
                        ? "bg-primary-soft text-primary-deep shadow-sm"
                        : "text-muted hover:bg-inset hover:text-ink",
                    )}
                  >
                    {l.label}
                    {l.to === "/matches" && incoming > 0 ? (
                      <span className="rounded-full bg-primary/15 px-1.5 text-[11px] font-semibold text-primary-deep">
                        {incoming}
                      </span>
                    ) : null}
                  </NavLink>
                );
              })}
            </nav>
          </div>

          <div className="flex items-center gap-2 sm:gap-3">
            <button
              onClick={() => setCmd(true)}
              className="hidden h-9 w-56 items-center gap-2 rounded-full border border-line/80 bg-surface/90 px-3 text-[13px] text-faint shadow-[var(--shadow-card)] lg:flex"
            >
              <Search size={16} />
              <span className="flex-1 text-left">Search…</span>
              <kbd className="rounded-md border border-line/80 bg-inset px-1.5 font-mono text-[11px]">⌘K</kbd>
            </button>
            <button
              onClick={() => navigate("/notifications")}
              className="relative rounded-full p-2 text-muted hover:bg-inset hover:text-ink"
              aria-label="Notifications"
            >
              <Bell size={20} />
              {unread > 0 ? <span className="absolute top-2 right-2 h-2 w-2 rounded-full bg-primary ring-2 ring-canvas" /> : null}
            </button>
            <button
              onClick={() => navigate("/profile")}
              className="flex items-center gap-2 rounded-full p-1 hover:bg-inset"
            >
              <Avatar src={profile?.avatar_url} name={profile?.full_name} size="sm" className="rounded-full" />
              {profile?.is_pro ? (
                <span className="hidden rounded-full bg-primary-soft px-2 py-0.5 text-[11px] font-semibold tracking-wide text-primary-deep sm:inline">
                  PRO
                </span>
              ) : null}
            </button>
          </div>
        </div>
      </header>

      <main className="mx-auto w-full max-w-[1560px] pb-24 xl:pb-8">
        <Outlet />
      </main>

      <nav className="fixed bottom-0 left-0 right-0 z-50 border-t border-line/60 bg-canvas/80 shadow-[0_-12px_40px_-20px_rgba(44,41,38,0.18)] backdrop-blur-xl xl:hidden">
        <div className="mx-auto grid max-w-xl grid-cols-5 px-2 py-1.5">
          {links.slice(0, 5).map((l) => {
            const Icon = l.icon;
            const active = loc.pathname === l.to || loc.pathname.startsWith(l.to + "/");
            return (
              <NavLink
                key={l.to}
                to={l.to}
                className={cn(
                  "flex min-h-11 flex-col items-center justify-center gap-0.5 rounded-2xl text-[10px] font-medium",
                  active ? "text-primary-deep" : "text-muted",
                )}
              >
                <Icon size={20} />
                {l.label}
              </NavLink>
            );
          })}
        </div>
      </nav>
      <CommandPalette open={cmd} onClose={() => setCmd(false)} onOpen={() => setCmd(true)} />
    </div>
    </ChatSocketProvider>
  );
}
