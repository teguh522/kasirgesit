import { Input } from "@/components/ui/input"
import { formatRupiah, parseRupiah } from "@/lib/format"
import { cn } from "@/lib/utils"

interface Props extends Omit<React.ComponentProps<typeof Input>, "value" | "onChange"> {
  value: number
  onChange: (n: number) => void
}

/** Kolom uang: tampil "Rp 18.000", nilai tersimpan bilangan bulat. */
export function RupiahInput({ value, onChange, className, ...props }: Props) {
  return (
    <Input
      inputMode="numeric"
      value={value ? formatRupiah(value) : ""}
      placeholder="Rp 0"
      onChange={(e) => onChange(parseRupiah(e.target.value))}
      className={cn("num", className)}
      {...props}
    />
  )
}
