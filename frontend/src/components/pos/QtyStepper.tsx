import { Minus, Plus, Trash2 } from "lucide-react"

import { Button } from "@/components/ui/button"
import { MAX_QTY } from "@/lib/cart"

interface Props {
  name: string
  qty: number
  onChange: (qty: number) => void
}

/** "−" pada jumlah 1 menghapus baris. */
export function QtyStepper({ name, qty, onChange }: Props) {
  return (
    <div className="flex items-center gap-1">
      <Button
        variant="secondary"
        size="icon"
        aria-label={qty <= 1 ? `Hapus ${name} dari pesanan` : `Kurangi ${name}`}
        onClick={() => onChange(qty - 1)}
      >
        {qty <= 1 ? <Trash2 strokeWidth={1.75} /> : <Minus strokeWidth={1.75} />}
      </Button>
      <span className="w-9 text-center font-semibold num" aria-live="polite" aria-label={`Jumlah ${qty}`}>
        {qty}
      </span>
      <Button variant="secondary" size="icon" aria-label={`Tambah ${name}`} disabled={qty >= MAX_QTY} onClick={() => onChange(qty + 1)}>
        <Plus strokeWidth={1.75} />
      </Button>
    </div>
  )
}
