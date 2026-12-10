import { CircleAlert, CircleCheck, Clock, WifiOff } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import type { Product } from "@/db/db"

/** Status stok selalu berupa kata + ikon, tidak hanya warna. */
export function StockBadge({ product }: { product: Pick<Product, "stock" | "min_stock"> }) {
  if (product.stock <= 0) {
    return (
      <Badge variant="danger">
        <CircleAlert /> Habis
      </Badge>
    )
  }
  if (product.stock <= product.min_stock) {
    return (
      <Badge variant="warning">
        <Clock /> Sisa {product.stock}
      </Badge>
    )
  }
  return <span className="text-xs font-medium text-muted-foreground num">Stok {product.stock}</span>
}

export function ConnectionBadge({ online }: { online: boolean }) {
  return online ? (
    <Badge variant="success">
      <CircleCheck /> Online
    </Badge>
  ) : (
    <Badge variant="warning">
      <WifiOff /> Offline
    </Badge>
  )
}
