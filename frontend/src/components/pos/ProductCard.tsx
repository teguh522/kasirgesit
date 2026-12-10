import { StockBadge } from "@/components/pos/StatusBadge"
import type { Product } from "@/db/db"
import { formatRupiah, initials } from "@/lib/format"
import { cn } from "@/lib/utils"

interface Props {
  product: Product
  inCart: number
  onAdd: (p: Product) => void
}

export function ProductCard({ product: p, inCart, onAdd }: Props) {
  return (
    <button
      type="button"
      aria-pressed={inCart > 0}
      onClick={() => onAdd(p)}
      className={cn(
        "flex min-h-touch flex-col gap-2 rounded-lg border p-3 text-left shadow-card transition-colors duration-150",
        inCart > 0 ? "border-primary-text bg-accent" : "border-border bg-card hover:bg-muted",
      )}
    >
      <div className="flex items-start justify-between gap-2">
        <div className="grid size-11 shrink-0 place-items-center rounded-sm bg-muted text-sm font-bold text-muted-foreground" aria-hidden>
          {initials(p.name)}
        </div>
        {inCart > 0 && (
          <span className="rounded-sm bg-primary px-2 text-xs font-bold leading-6 text-primary-foreground num">×{inCart}</span>
        )}
      </div>
      <span className="line-clamp-2 min-h-11 font-semibold leading-[22px]">{p.name}</span>
      <span className="font-bold num">{formatRupiah(p.sell_price)}</span>
      <span>
        <StockBadge product={p} />
      </span>
    </button>
  )
}
