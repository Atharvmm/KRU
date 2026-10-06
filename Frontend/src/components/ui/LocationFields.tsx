import { useCallback, useEffect, useId, useMemo, useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { ChevronDown } from "lucide-react";
import { cn } from "@/lib/cn";
import { RequiredMark } from "@/components/ui/Field";
import { DropdownPanel, fieldInputClass, optionRowClass } from "@/components/ui/OptionSelect";
import type { ICity, ICountry, IState } from "country-state-city";

type Places = {
  countries: ICountry[];
  citiesOf: (iso: string) => ICity[];
  statesOf: (iso: string) => IState[];
};

let placesPromise: Promise<Places> | null = null;

function loadPlaces() {
  if (!placesPromise) {
    placesPromise = import("country-state-city").then(({ Country, City, State }) => ({
      countries: Country.getAllCountries().sort((a, b) => a.name.localeCompare(b.name)),
      citiesOf: (iso: string) => City.getCitiesOfCountry(iso) ?? [],
      statesOf: (iso: string) => State.getStatesOfCountry(iso) ?? [],
    }));
  }
  return placesPromise;
}

export function LocationFields({
  country,
  city,
  onCountry,
  onCity,
  className,
  required,
}: {
  country: string;
  city: string;
  onCountry: (country: string) => void;
  onCity: (city: string) => void;
  className?: string;
  required?: boolean;
}) {
  const [places, setPlaces] = useState<Places | null>(null);

  useEffect(() => {
    let cancelled = false;
    void loadPlaces().then((loaded) => {
      if (!cancelled) setPlaces(loaded);
    });
    return () => {
      cancelled = true;
    };
  }, []);

  const matched = places?.countries.find((c) => {
    const raw = country.trim().toLowerCase();
    return c.name.toLowerCase() === raw || c.isoCode.toLowerCase() === raw;
  });
  const iso = matched?.isoCode ?? "";
  const cityList = useMemo(() => (places && iso ? places.citiesOf(iso) : []), [places, iso]);
  const stateNames = useMemo(() => {
    if (!places || !iso) return new Map<string, string>();
    return new Map(places.statesOf(iso).map((s) => [s.isoCode, s.name]));
  }, [places, iso]);
  const resolveCities = useCallback(
    (query: string) => {
      if (query.trim().length < 2) return [];
      const q = query.trim().toLowerCase();
      const out: PlaceOption[] = [];
      for (const item of cityList) {
        if (!item.name.toLowerCase().includes(q)) continue;
        const region = stateNames.get(item.stateCode);
        out.push({
          id: `${item.stateCode}-${item.name}-${out.length}`,
          label: region ? `${item.name}, ${region}` : item.name,
          value: item.name,
        });
        if (out.length >= 40) break;
      }
      return out;
    },
    [cityList, stateNames],
  );

  return (
    <div className={cn("grid gap-4 sm:grid-cols-2", className)}>
      <PlaceField label="Country" hint="Pick a country from the list." required={required}>
        <PlaceSelect
          ariaLabel="Country"
          value={country}
          placeholder={places ? "Search countries" : "Loading countries…"}
          disabled={!places}
          options={places?.countries.map((c) => ({ id: c.isoCode, label: c.name, value: c.name })) ?? []}
          onChange={(name) => {
            if (name !== country) onCity("");
            onCountry(name);
          }}
          emptyText="No matching countries"
        />
      </PlaceField>
      <PlaceField label="City" hint={iso ? "Type at least 2 letters, then pick a city." : "Choose a country first."} required={required}>
        <PlaceSelect
          ariaLabel="City"
          value={city}
          placeholder={iso ? "Search cities" : "Choose a country first"}
          disabled={!places || !iso}
          options={[]}
          resolveOptions={resolveCities}
          minQuery={2}
          onChange={onCity}
          emptyText="No matching cities"
          shortQueryText="Type at least 2 letters"
        />
      </PlaceField>
    </div>
  );
}

type PlaceOption = { id: string; label: string; value: string };

function PlaceField({
  label,
  hint,
  required,
  children,
}: {
  label: string;
  hint?: string;
  required?: boolean;
  children: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <span className="text-[12px] font-semibold tracking-[0.02em] text-ink">
        {label}
        {required ? <RequiredMark /> : null}
      </span>
      {children}
      {hint ? <span className="text-[12px] text-muted">{hint}</span> : null}
    </div>
  );
}

function PlaceSelect({
  ariaLabel,
  value,
  placeholder,
  disabled,
  options,
  resolveOptions,
  minQuery = 0,
  onChange,
  emptyText,
  shortQueryText,
}: {
  ariaLabel: string;
  value: string;
  placeholder: string;
  disabled?: boolean;
  options: PlaceOption[];
  resolveOptions?: (query: string) => PlaceOption[];
  minQuery?: number;
  onChange: (value: string) => void;
  emptyText: string;
  shortQueryText?: string;
}) {
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  const root = useRef<HTMLDivElement>(null);
  const panel = useRef<HTMLUListElement>(null);
  const listId = useId();

  const shown = useMemo(() => {
    const source = resolveOptions ? resolveOptions(query) : options;
    if (resolveOptions) return source;
    const q = query.trim().toLowerCase();
    if (!q) return source;
    return source.filter((opt) => opt.label.toLowerCase().includes(q));
  }, [options, query, resolveOptions]);

  useEffect(() => {
    setActive(0);
  }, [query, open]);

  useEffect(() => {
    if (!open) return;
    function onDoc(e: MouseEvent) {
      const t = e.target as Node;
      if (root.current?.contains(t) || panel.current?.contains(t)) return;
      setOpen(false);
    }
    // Defer so the click that opened the menu is not treated as an outside click.
    const id = window.setTimeout(() => document.addEventListener("mousedown", onDoc), 0);
    return () => {
      window.clearTimeout(id);
      document.removeEventListener("mousedown", onDoc);
    };
  }, [open]);

  function pick(next: string) {
    onChange(next);
    setQuery("");
    setOpen(false);
  }

  function onKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === "Escape") {
      setOpen(false);
      setQuery("");
      return;
    }
    if (e.key === "ArrowDown") {
      e.preventDefault();
      if (!open) {
        setOpen(true);
        setActive(0);
        return;
      }
      setActive((i) => Math.min(Math.max(shown.length - 1, 0), i + 1));
      return;
    }
    if (e.key === "ArrowUp") {
      e.preventDefault();
      setActive((i) => Math.max(0, i - 1));
      return;
    }
    if (e.key === "Enter" && open) {
      e.preventDefault();
      const opt = shown[active];
      if (opt) pick(opt.value);
    }
  }

  const waiting = minQuery > 0 && query.trim().length < minQuery;
  const message = waiting ? shortQueryText : shown.length === 0 ? emptyText : "";

  return (
    <div ref={root} className="relative">
      <input
        role="combobox"
        aria-label={ariaLabel}
        aria-expanded={open}
        aria-controls={listId}
        aria-autocomplete="list"
        disabled={disabled}
        placeholder={placeholder}
        value={open ? query : value}
        onChange={(e) => {
          setQuery(e.target.value);
          setOpen(true);
        }}
        onClick={() => setOpen(true)}
        onFocus={() => {
          setQuery("");
          setOpen(true);
        }}
        onKeyDown={onKeyDown}
        className={cn(fieldInputClass, open && "border-ring ring-[4px] ring-ring/15")}
      />
      <ChevronDown
        size={16}
        className={cn("pointer-events-none absolute right-3.5 top-1/2 -translate-y-1/2 text-muted duration-200", open && "rotate-180")}
      />
      {open && !disabled ? (
        <DropdownPanel id={listId} label={ariaLabel} anchorRef={root} panelRef={panel}>
          {message ? (
            <li className="px-3 py-2 text-[13px] text-muted">{message}</li>
          ) : (
            shown.map((opt, i) => {
              const isSelected = opt.value === value && (opt.label === value || opt.label.startsWith(`${value}, `));
              const isActive = i === active;
              return (
                <li key={opt.id} role="option" aria-selected={isSelected}>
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
            })
          )}
        </DropdownPanel>
      ) : null}
    </div>
  );
}
