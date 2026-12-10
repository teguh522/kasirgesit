import { Play, Trash2 } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import type { HeldOrder } from "@/db/db"
import { calcTotals, itemCount } from "@/lib/cart"
import { formatDateTime, formatRupiah } from "@/lib/format"

interface Props {
  open: boolean
  orders: HeldOrder[]
  /** Pesanan hanya bisa dilanjutkan bila keranjang kosong. */
  canResume: boolean
  onClose: () => void
  onResume: (o: HeldOrder) => void
  onDelete: (o: HeldOrder) => void
}

export function HeldOrdersSheet({ open, orders, canResume, onClose, onResume, onDelete }: Props) {
  return (
    <Sheet open={open} onOpenChange={(o) => !o && onClose()}>
      <SheetContent side="right" className="w-full gap-0 p-4 sm:max-w-md">
        <SheetHeader className="p-0 pb-3">
          <SheetTitle className="text-lg font-bold">Pesanan tertahan</SheetTitle>
          <SheetDescription>
            {canResume ? "Pilih pesanan yang ingin dilanjutkan." : "Tahan atau kosongkan pesanan saat ini dulu sebelum melanjutkan pesanan lain."}
          </SheetDescription>
        </SheetHeader>
        {orders.length === 0 ? (
          <p className="py-10 text-center text-muted-foreground">Tidak ada pesanan tertahan.</p>
        ) : (
          <ul className="grid gap-2 overflow-y-auto">
            {orders.map((o) => (
              <li key={o.id} className="grid gap-2 rounded-lg border bg-card p-3 shadow-card">
                <div className="flex items-baseline justify-between gap-2">
                  <span className="text-xs font-medium text-muted-foreground">{formatDateTime(o.held_at)}</span>
                  <span className="font-bold num">{formatRupiah(calcTotals(o.items, o.discount).total)}</span>
                </div>
                <div className="line-clamp-2 text-sm">{o.items.map((i) => `${i.qty}× ${i.name}`).join(", ")}</div>
                <div className="flex items-center justify-between gap-2">
                  <span className="text-xs font-medium text-muted-foreground">{itemCount(o.items)} item</span>
                  <div className="flex gap-2">
                    <Button variant="destructive" size="sm" onClick={() => onDelete(o)} aria-label="Hapus pesanan tertahan">
                      <Trash2 className="size-4" strokeWidth={1.75} /> Hapus
                    </Button>
                    <Button size="sm" disabled={!canResume} onClick={() => onResume(o)}>
                      <Play className="size-4" strokeWidth={1.75} /> Lanjutkan
                    </Button>
                  </div>
                </div>
              </li>
            ))}
          </ul>
        )}
      </SheetContent>
    </Sheet>
  )
}
