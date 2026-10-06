import type { InputHTMLAttributes, TextareaHTMLAttributes, ReactNode } from "react";
import { cn } from "@/lib/cn";

export function RequiredMark() {
  return (
    <span className="text-primary">
      <span aria-hidden="true"> *</span>
      <span className="sr-only"> required</span>
    </span>
  );
}

export function Field({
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
    <label className="flex flex-col gap-1.5">
      <span className="text-[12px] font-semibold tracking-[0.02em] text-ink">
        {label}
        {required ? <RequiredMark /> : null}
      </span>
      {children}
      {hint ? <span className="text-[12px] text-muted">{hint}</span> : null}
    </label>
  );
}

const box =
  "w-full rounded-2xl border border-input bg-surface px-3.5 text-[14px] text-ink placeholder:text-faint outline-none duration-200 ease-out focus:border-ring focus:ring-[4px] focus:ring-ring/15 disabled:opacity-60";

export function Input({ className, ...rest }: InputHTMLAttributes<HTMLInputElement>) {
  return <input className={cn(box, "h-11", className)} {...rest} />;
}

export function Textarea({ className, ...rest }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return <textarea className={cn(box, "min-h-[120px] py-2.5", className)} {...rest} />;
}
