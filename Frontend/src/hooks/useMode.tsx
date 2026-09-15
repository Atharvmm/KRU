import { createContext, useContext, useMemo, useState, type ReactNode } from "react";
import { HACKATHON_KEY, MODE_KEY, PROJECT_KEY } from "@/lib/config";
import type { DeckFilters, Mode } from "@/types/api";

type ModeCtx = {
  mode: Mode;
  setMode: (m: Mode) => void;
  hackathonId: number | null;
  setHackathonId: (id: number | null) => void;
  projectId: number | null;
  setProjectId: (id: number | null) => void;
  filters: DeckFilters;
  setFilters: (f: DeckFilters) => void;
};

const Ctx = createContext<ModeCtx | null>(null);

function readNum(key: string) {
  const v = localStorage.getItem(key);
  const n = v ? Number(v) : 0;
  return n > 0 ? n : null;
}

export function ModeProvider({ children }: { children: ReactNode }) {
  const [mode, setModeState] = useState<Mode>(() =>
    localStorage.getItem(MODE_KEY) === "hackathon" ? "hackathon" : "project",
  );
  const [hackathonId, setHackathonState] = useState<number | null>(() => readNum(HACKATHON_KEY));
  const [projectId, setProjectState] = useState<number | null>(() => readNum(PROJECT_KEY));
  const [filters, setFilters] = useState<DeckFilters>({});

  const value = useMemo<ModeCtx>(
    () => ({
      mode,
      setMode: (m) => {
        setModeState(m);
        localStorage.setItem(MODE_KEY, m);
      },
      hackathonId,
      setHackathonId: (id) => {
        setHackathonState(id);
        if (id) localStorage.setItem(HACKATHON_KEY, String(id));
        else localStorage.removeItem(HACKATHON_KEY);
      },
      projectId,
      setProjectId: (id) => {
        setProjectState(id);
        if (id) localStorage.setItem(PROJECT_KEY, String(id));
        else localStorage.removeItem(PROJECT_KEY);
      },
      filters,
      setFilters,
    }),
    [mode, hackathonId, projectId, filters],
  );

  return <Ctx.Provider value={value}>{children}</Ctx.Provider>;
}

export function useMode() {
  const ctx = useContext(Ctx);
  if (!ctx) throw new Error("useMode must be used within ModeProvider");
  return ctx;
}
