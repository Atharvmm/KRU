import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { hackathonApi, projectApi } from "@/lib/endpoints";
import { Modal } from "@/components/ui/Modal";

const pages = [
  { label: "Discover", to: "/discover" },
  { label: "Hackathons", to: "/hackathons" },
  { label: "Projects", to: "/projects" },
  { label: "Matches", to: "/matches" },
  { label: "Chat", to: "/chat" },
  { label: "Workspace", to: "/workspace" },
  { label: "Profile", to: "/profile" },
  { label: "Notifications", to: "/notifications" },
  { label: "Settings", to: "/settings" },
];

export function CommandPalette({
  open,
  onClose,
  onOpen,
}: {
  open: boolean;
  onClose: () => void;
  onOpen: () => void;
}) {
  const nav = useNavigate();
  const [q, setQ] = useState("");
  const hacks = useQuery({ queryKey: ["hackathons"], queryFn: async () => (await hackathonApi.list()).data, enabled: open });
  const projects = useQuery({ queryKey: ["projects"], queryFn: async () => (await projectApi.browse()).data, enabled: open });

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        if (open) onClose();
        else onOpen();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose, onOpen]);

  const items = useMemo(() => {
    const needle = q.trim().toLowerCase();
    const pageHits = pages.filter((p) => p.label.toLowerCase().includes(needle));
    const hackHits = (hacks.data ?? [])
      .filter((h) => !needle || h.name.toLowerCase().includes(needle))
      .slice(0, 5)
      .map((h) => ({ label: `Hackathon · ${h.name}`, to: `/hackathons/${h.id}` }));
    const projHits = (projects.data ?? [])
      .filter((p) => !needle || p.title.toLowerCase().includes(needle))
      .slice(0, 5)
      .map((p) => ({ label: `Project · ${p.title}`, to: `/projects/${p.id}` }));
    return [...pageHits, ...hackHits, ...projHits];
  }, [q, hacks.data, projects.data]);

  return (
    <Modal open={open} onClose={onClose} title="Jump to">
      <input
        autoFocus
        value={q}
        onChange={(e) => setQ(e.target.value)}
        placeholder="Pages, hackathons, projects…"
        className="mb-3 h-11 w-full rounded-lg border border-line bg-inset px-3 text-[14px] outline-none focus:border-primary focus:bg-surface focus:ring-[3px] focus:ring-primary/12"
      />
      <ul className="max-h-72 overflow-y-auto">
        {items.length === 0 ? <li className="px-2 py-6 text-center text-[13px] text-muted">Nothing matches.</li> : null}
        {items.map((item) => (
          <li key={item.to}>
            <button
              className="w-full rounded-lg px-3 py-2 text-left text-[14px] hover:bg-recessed"
              onClick={() => {
                nav(item.to);
                onClose();
                setQ("");
              }}
            >
              {item.label}
            </button>
          </li>
        ))}
      </ul>
    </Modal>
  );
}
