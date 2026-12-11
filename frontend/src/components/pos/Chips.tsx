import { cn } from "@/lib/utils"

/** Pilihan tunggal berbentuk chip (tinggi 40px), dipakai untuk tab dan filter. Sampai 3 pilihan membagi lebar sama rata di HP; lebih dari itu membungkus. */
export function Chips<T extends string>({ label, value, options, onChange }: { label: string; value: T; options: { id: T; label: string }[]; onChange: (v: T) => void }) {
  return (
    <div className={cn("gap-2 sm:flex sm:flex-wrap", options.length <= 3 ? "grid grid-flow-col auto-cols-fr" : "flex flex-wrap")} role="group" aria-label={label}>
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
