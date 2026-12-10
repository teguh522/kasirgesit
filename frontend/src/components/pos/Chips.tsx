import { cn } from "@/lib/utils"

/** Pilihan tunggal berbentuk chip (tinggi 40px), dipakai untuk tab dan filter. */
export function Chips<T extends string>({ label, value, options, onChange }: { label: string; value: T; options: { id: T; label: string }[]; onChange: (v: T) => void }) {
  return (
    <div className="grid grid-flow-col auto-cols-fr gap-2 sm:flex sm:flex-wrap" role="group" aria-label={label}>
      {options.map((o) => (
        <button
          key={o.id}
          type="button"
          aria-pressed={value === o.id}
          onClick={() => onChange(o.id)}
          className={cn(
            "h-10 rounded-full border px-4 text-sm font-semibold transition-colors duration-150",
            value === o.id ? "border-primary-text bg-accent text-accent-foreground" : "border-input bg-card hover:bg-muted",
          )}
        >
          {o.label}
        </button>
      ))}
    </div>
  )
}
