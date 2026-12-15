import { cn } from "@/lib/utils"

/** Pilihan tunggal berbentuk chip (tinggi 40px), dipakai untuk tab dan filter. Di HP: 1 sampai 3 pilihan membagi lebar sama rata dalam satu baris; 4 pilihan dalam 2 kolom dan 5 atau lebih dalam 3 kolom, semua berukuran sama dengan jarak sama (rata kiri-kanan). Di layar lebar membungkus biasa. */
export function Chips<T extends string>({ label, value, options, onChange }: { label: string; value: T; options: { id: T; label: string }[]; onChange: (v: T) => void }) {
  return (
    <div className={cn(
        "grid gap-2 max-sm:w-full sm:flex sm:flex-wrap",
        options.length <= 3 ? "grid-flow-col auto-cols-fr" : options.length === 4 ? "grid-cols-2" : "grid-cols-3",
      )} role="group" aria-label={label}>
      {options.map((o) => (
        <button
          key={o.id}
          type="button"
          aria-pressed={value === o.id}
          onClick={() => onChange(o.id)}
          className={cn(
            "h-10 rounded-full border px-2 text-sm font-semibold sm:px-4 transition-colors duration-150",
            value === o.id ? "border-primary-text bg-accent text-accent-foreground" : "border-input bg-card hover:bg-muted",
          )}
        >
          {o.label}
        </button>
      ))}
    </div>
  )
}
