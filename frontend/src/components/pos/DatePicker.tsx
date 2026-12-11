import { useState } from "react"
import { CalendarIcon } from "lucide-react"
import { id } from "date-fns/locale"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"

// Nilai berupa "YYYY-MM-DD" (tanggal lokal perangkat), tanpa pergeseran UTC.
function parse(value: string): Date {
  const [y, m, d] = value.split("-").map(Number)
  return new Date(y, m - 1, d)
}

function format(date: Date): string {
  const p = (n: number) => String(n).padStart(2, "0")
  return `${date.getFullYear()}-${p(date.getMonth() + 1)}-${p(date.getDate())}`
}

interface DatePickerProps {
  id?: string
  value: string
  onChange: (value: string) => void
  /** Tanggal terakhir yang boleh dipilih (YYYY-MM-DD). */
  max?: string
  /** Tanggal paling awal yang boleh dipilih (YYYY-MM-DD). */
  min?: string
  /** Kelas tambahan untuk tombol (mis. lebar). Bawaan lebar tetap 13rem. */
  className?: string
}

export function DatePicker({ id: htmlId, value, onChange, max, min, className }: DatePickerProps) {
  const [open, setOpen] = useState(false)
  // value kosong = belum ada tanggal (untuk isian opsional).
  const selected = value ? parse(value) : undefined
  const label = selected ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric" }).format(selected) : "Pilih tanggal"
  // Di layar sempit dipendekkan agar dua pemilih muat berdampingan.
  const short = selected ? new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", year: "numeric" }).format(selected) : "Pilih tanggal"

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger render={<Button id={htmlId} variant="secondary" className={cn("h-control justify-start", className ?? "w-52")} />}>
        <CalendarIcon /> <span className="truncate sm:hidden">{short}</span>
        <span className="hidden sm:inline">{label}</span>
      </PopoverTrigger>
      <PopoverContent align="start" className="w-auto p-0">
        <Calendar
          mode="single"
          locale={id}
          weekStartsOn={1}
          selected={selected}
          defaultMonth={selected ?? new Date()}
          disabled={[...(max ? [{ after: parse(max) }] : []), ...(min ? [{ before: parse(min) }] : [])]}
          onSelect={(d) => {
            if (!d) return
            onChange(format(d))
            setOpen(false)
          }}
        />
      </PopoverContent>
    </Popover>
  )
}
