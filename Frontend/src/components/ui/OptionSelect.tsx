import { useEffect, useId, useLayoutEffect, useRef, useState, type CSSProperties, type KeyboardEvent, type ReactNode, type RefObject } from "react";
import { createPortal } from "react-dom";
import { ChevronDown } from "lucide-react";
import { cn } from "@/lib/cn";

export type SelectOption = { value: string; label: string };

const shell =
  "h-11 w-full rounded-2xl border border-input bg-surface pl-3.5 pr-10 text-[14px] text-ink placeholder:text-faint outline-none duration-200 ease-out focus:border-ring focus:ring-[4px] focus:ring-ring/15 disabled:cursor-not-allowed disabled:opacity-60";

export const fieldInputClass = shell;

export function optionRowClass(selected: boolean, active: boolean) {
  return cn(
    "flex w-full items-center rounded-xl px-3 py-2 text-left text-[13px] duration-150",
    selected
      ? "bg-primary-soft font-semibold text-primary-deep"
      : active
        ? "bg-inset font-medium text-ink"
        : "font-medium text-ink hover:bg-inset/70",
  );
}

export function DropdownPanel({
  id,
  label,
  anchorRef,
  panelRef,
  children,
}: {
  id: string;
  label: string;
  anchorRef: RefObject<HTMLElement | null>;
  panelRef: RefObject<HTMLUListElement | null>;
  children: ReactNode;
}) {
  const [style, setStyle] = useState<CSSProperties>({ position: "fixed", visibility: "hidden" });

  useLayoutEffect(() => {
    function place() {
      const el = anchorRef.current;
      if (!el) return;
      const rect = el.getBoundingClientRect();
      const gap = 6;
      const below = window.innerHeight - rect.bottom - gap - 8;
      const above = rect.top - gap - 8;
      const openUp = below < 112 && above > below;
      setStyle({
        position: "fixed",
        left: rect.left,
        width: rect.width,
        zIndex: 90,
        maxHeight: Math.max(96, Math.min(256, openUp ? above : below)),
        visibility: "visible",
        ...(openUp ? { bottom: window.innerHeight - rect.top + gap, top: "auto" } : { top: rect.bottom + gap }),
      });
    }
    place();
    window.addEventListener("resize", place);
    window.addEventListener("scroll", place, true);
    return () => {
      window.removeEventListener("resize", place);
      window.removeEventListener("scroll", place, true);
    };
  }, [anchorRef]);

  return createPortal(
    <ul
      ref={panelRef}
      id={id}
      role="listbox"
      aria-label={label}
      style={style}
      className="overflow-y-auto rounded-[1.15rem] border border-line/80 bg-surface p-1.5 shadow-[var(--shadow-float)]"
    >
      {children}
    </ul>,
    document.body,
  );
}

export function OptionSelect({
  value,
  onChange,
  options,
  "aria-label": ariaLabel,
  disabled,
  placeholder = "Select",
}: {
  value: string;
  onChange: (value: string) => void;
  options: SelectOption[];
  "aria-label": string;
  disabled?: boolean;
  placeholder?: string;
}) {
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(0);
  const root = useRef<HTMLDivElement>(null);
  const panel = useRef<HTMLUListElement>(null);
  const listId = useId();
  const selected = options.find((o) => o.value === value);

  useEffect(() => {
    if (!open) return;
    setActive(Math.max(0, options.findIndex((o) => o.value === value)));
    function onDoc(e: MouseEvent) {
      const t = e.target as Node;
      if (root.current?.contains(t) || panel.current?.contains(t)) return;
      setOpen(false);
    }
    const id = window.setTimeout(() => document.addEventListener("mousedown", onDoc), 0);
    return () => {
      window.clearTimeout(id);
      document.removeEventListener("mousedown", onDoc);
    };
  }, [open, options, value]);

  function pick(next: string) {
    onChange(next);
    setOpen(false);
  }

  function onKeyDown(e: KeyboardEvent<HTMLButtonElement>) {
    if (e.key === "Escape") {
      if (!open) return;
      e.preventDefault();
      e.stopPropagation();
      setOpen(false);
      return;
    }
    if (e.key === "ArrowDown") {
      e.preventDefault();
      if (!open) {
        setOpen(true);
        return;
      }
      setActive((i) => Math.min(options.length - 1, i + 1));
      return;
    }
    if (e.key === "ArrowUp") {
      e.preventDefault();
      if (!open) {
        setOpen(true);
        return;
      }
      setActive((i) => Math.max(0, i - 1));
      return;
    }
    if ((e.key === "Enter" || e.key === " ") && open) {
      e.preventDefault();
      const opt = options[active];
      if (opt) pick(opt.value);
      return;
    }
    if (e.key === " " && !open) {
      e.preventDefault();
      setOpen(true);
    }
  }

  return (
    <div ref={root} className="relative">
      <button
        type="button"
        aria-label={ariaLabel}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-controls={listId}
        disabled={disabled}
        onClick={() => setOpen((v) => !v)}
        onKeyDown={onKeyDown}
        className={cn(shell, "flex items-center text-left", open && "border-ring ring-[4px] ring-ring/15")}
      >
        <span className={cn("truncate", !selected && "text-faint")}>{selected?.label ?? placeholder}</span>
      </button>
      <ChevronDown
        size={16}
        className={cn("pointer-events-none absolute right-3.5 top-1/2 -translate-y-1/2 text-muted duration-200", open && "rotate-180")}
      />
      {open && !disabled ? (
        <DropdownPanel id={listId} label={ariaLabel} anchorRef={root} panelRef={panel}>
          {options.map((opt, i) => {
            const isSelected = opt.value === value;
            const isActive = i === active;
            return (
              <li key={opt.value || "empty"} role="option" aria-selected={isSelected}>
                <button
                  type="button"
                  onMouseDown={(e) => e.preventDefault()}
                  onMouseEnter={() => setActive(i)}
                  onClick={() => pick(opt.value)}
                  className={optionRowClass(isSelected, isActive)}
                >
                  {opt.label}
                </button>
              </li>
            );
          })}
        </DropdownPanel>
      ) : null}
    </div>
  );
}
