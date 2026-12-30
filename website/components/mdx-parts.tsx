import { Info, TriangleAlert } from "lucide-react";

export function Callout({ type = "info", children }: { type?: "info" | "warn"; children: React.ReactNode }) {
  const warn = type === "warn";
  const Icon = warn ? TriangleAlert : Info;
  return (
    <div
      role="note"
      className={`callout my-6 flex gap-3 rounded-lg border bg-ink-850 px-4 py-3.5 text-[0.9375rem] leading-relaxed ${
        warn ? "border-warning/35" : "border-line-strong"
      }`}
    >
      <Icon className={`mt-1 size-4 shrink-0 ${warn ? "text-warning" : "text-mist-300"}`} aria-hidden />
      <div className="min-w-0">{children}</div>
    </div>
  );
}

export function Kbd({ children }: { children: React.ReactNode }) {
  return (
    <kbd className="rounded border border-line-strong bg-ink-800 px-1.5 py-0.5 font-mono text-[0.8em] whitespace-nowrap text-mist-100">
      {children}
    </kbd>
  );
}
