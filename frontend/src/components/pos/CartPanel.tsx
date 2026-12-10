import { Clock, Pause, Trash2 } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Label } from "@/components/ui/label"
import { QtyStepper } from "@/components/pos/QtyStepper"
import { RupiahInput } from "@/components/pos/RupiahInput"
import { calcTotals, lineTotal, type CartLine } from "@/lib/cart"
import { formatRupiah } from "@/lib/format"

interface Props {
  lines: CartLine[]
  discount: number
  heldCount: number
  onQty: (productId: string, qty: number) => void
  onDiscount: (n: number) => void
  onClear: () => void
  onPay: () => void
  onHold: () => void
  onOpenHeld: () => void
}

export function CartPanel({ lines, discount, heldCount, onQty, onDiscount, onClear, onPay, onHold, onOpenHeld }: Props) {
  const totals = calcTotals(lines, discount)
  const empty = lines.length === 0

  return (
    <div className="flex h-full min-h-0 flex-col gap-3">
      <div className="flex items-center justify-between gap-2">
        <h2 className="text-lg font-bold">Pesanan</h2>
        <Button variant="ghost" onClick={onClear} disabled={empty}>
          <Trash2 className="size-4" strokeWidth={1.75} /> Kosongkan
        </Button>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto">
        {empty ? (
          <p className="py-10 text-center text-muted-foreground">Keranjang masih kosong. Pindai atau pilih produk.</p>
        ) : (
          <ul className="divide-y">
            {lines.map((l) => (
              <li key={l.product_id} className="grid grid-cols-[1fr_auto] items-center gap-x-3 gap-y-1 py-3">
                <div className="min-w-0">
                  <div className="truncate font-semibold">{l.name}</div>
                  <div className="text-xs font-medium text-muted-foreground num">{formatRupiah(l.unit_price)}</div>
                </div>
                <div className="text-right font-bold num">{formatRupiah(lineTotal(l))}</div>
                <div className="col-span-2">
                  <QtyStepper name={l.name} qty={l.qty} onChange={(q) => onQty(l.product_id, q)} />
                </div>
              </li>
            ))}
          </ul>
        )}
      </div>

      <div className="grid gap-2 border-t pt-3">
        <div className="flex items-center justify-between text-muted-foreground">
          <span>Subtotal</span>
          <span className="num">{formatRupiah(totals.subtotal)}</span>
        </div>
        <div className="flex items-center justify-between gap-3">
          <Label htmlFor="cart-discount" className="text-muted-foreground">
            Diskon
          </Label>
          <RupiahInput
            id="cart-discount"
            value={totals.discount}
            onChange={onDiscount}
            disabled={empty}
            className="max-w-40 text-right"
            aria-label="Diskon transaksi dalam rupiah"
          />
        </div>
        <div className="flex items-baseline justify-between">
          <span className="font-bold">Total</span>
          <span className="text-[32px] font-extrabold leading-10 num" data-testid="cart-total">
            {formatRupiah(totals.total)}
          </span>
        </div>
        <Button size="lg" className="w-full" onClick={onPay} disabled={empty}>
          Bayar (F9)
        </Button>
        <Button variant="secondary" size="lg" className="w-full" onClick={onHold} disabled={empty}>
          <Pause strokeWidth={1.75} /> Tahan pesanan (F4)
        </Button>
        <Button variant="ghost" size="lg" className="w-full" onClick={onOpenHeld} disabled={heldCount === 0}>
          <Clock strokeWidth={1.75} /> Pesanan tertahan ({heldCount})
        </Button>
      </div>
    </div>
  )
}
