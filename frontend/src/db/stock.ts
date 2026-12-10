import type { Sale } from "@/db/db"

/** product_id -> jumlah yang sudah terjual tetapi belum diterima server (pending dan failed). */
export type PendingMap = Map<string, number>

export function pendingMap(sales: Pick<Sale, "items">[]): PendingMap {
  const m: PendingMap = new Map()
  for (const s of sales) for (const it of s.items) m.set(it.product_id, (m.get(it.product_id) ?? 0) + it.qty)
  return m
}

/**
 * Stok tampil = stok server - jumlah pada transaksi yang belum diterima server.
 * Wajib dipakai setiap kali menulis produk dari server ke IndexedDB.
 */
export function applyPendingStock<T extends { id: string; stock: number }>(products: T[], pending: PendingMap): T[] {
  if (pending.size === 0) return products
  return products.map((p) => {
    const q = pending.get(p.id)
    return q ? { ...p, stock: p.stock - q } : p
  })
}
