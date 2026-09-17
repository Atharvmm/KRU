import { useEffect, useId, useRef, useState, type KeyboardEvent } from "react";
import { ChevronDown } from "lucide-react";
import { cn } from "@/lib/cn";

export type MenuSelectOption = {
  value: string;
  label: string;
};

export function MenuSelect({
  value,
  onChange,
  options,
  "aria-label": ariaLabel,
  className,
}: {
  value: string;
  onChange: (value: string) => void;
  options: MenuSelectOption[];
  "aria-label": string;
  className?: string;
}) {
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const root = useRef<HTMLDivElement>(null);
  const listId = useId();
  const selected = options.find((o) => o.value === value) ?? options[0];

  useEffect(() => {
    if (!open) return;
    const selectedIndex = Math.max(0, options.findIndex((o) => o.value === value));
    setActive(selectedIndex);

    function onDoc(e: MouseEvent) {
      if (!root.current?.contains(e.target as Node)) setOpen(false);
    }
    document.addEventListener("mousedown", onDoc);
    return () => document.removeEventListener("mousedown", onDoc);
  }, [open, options, value]);

  function pick(next: string) {
    onChange(next);
    setOpen(false);
  }

  function move(delta: number) {
    setActive((i) => {
      const next = Math.min(options.length - 1, Math.max(0, i + delta));
      return next;
    });
  }

  function onTriggerKey(e: KeyboardEvent<HTMLButtonElement>) {
    if (e.key === "Escape") {
      if (!open) return;
      e.preventDefault();
      setOpen(false);
      return;
    }
    if (e.key === "ArrowDown") {
      e.preventDefault();
      if (!open) setOpen(true);
      else move(1);
      return;
    }
    if (e.key === "ArrowUp") {
      e.preventDefault();
      if (!open) setOpen(true);
      else move(-1);
      return;
    }
    if ((e.key === "Enter" || e.key === " ") && open) {
      e.preventDefault();
      const opt = options[active];
      if (opt) pick(opt.value);
    }
  }

  return (
    <div ref={root} className={cn("relative", className)} data-menu-select>
      <button
        type="button"
        aria-label={ariaLabel}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={listId}
        onClick={() => setOpen((v) => !v)}
        onKeyDown={onTriggerKey}
        className={cn(
          "inline-flex h-9 max-w-[min(100vw-2rem,22rem)] items-center gap-1.5 rounded-full border bg-surface/90 px-3 text-[13px] font-semibold shadow-[var(--shadow-card)] duration-200 ease-out",
          open
            ? "border-line-strong ring-[4px] ring-ring/15"
            : "border-line/80 hover:border-line-strong hover:bg-inset/70",
        )}
      >
        <span className="truncate">{selected?.label ?? "Select"}</span>
        <ChevronDown size={14} className={cn("shrink-0 text-muted duration-200", open && "rotate-180")} />
      </button>
      {open ? (
        <ul
          id={listId}
          role="listbox"
          aria-label={ariaLabel}
          className="absolute left-0 z-50 mt-2 min-w-[13.5rem] max-w-[min(100vw-2rem,22rem)] max-h-64 overflow-y-auto rounded-[1.15rem] border border-line/80 bg-surface p-1.5 shadow-[var(--shadow-float)]"
        >
          {options.map((opt, i) => {
            const isSelected = opt.value === value;
            const isActive = i === active;
            return (
              <li key={opt.value || "empty"} role="option" aria-selected={isSelected}>
                <button
                  type="button"
                  onMouseEnter={() => setActive(i)}
                  onClick={() => pick(opt.value)}
                  className={cn(
                    "flex w-full items-center rounded-xl px-3 py-2 text-left text-[13px] duration-150",
                    isSelected
                      ? "bg-primary-soft font-semibold text-primary-deep"
                      : isActive
                        ? "bg-inset font-medium text-ink"
                        : "font-medium text-ink hover:bg-inset/70",
                  )}
                >
                  {opt.label}
                </button>
              </li>
            );
          })}
        </ul>
      ) : null}
    </div>
  );
}
