import { api } from "@/lib/api"
import { db, type Product } from "@/db/db"
import { UNSYNCED } from "@/db/sales"
import { applyPendingStock, pendingMap } from "@/db/stock"

const LAST_SYNC = "products.lastSync"
type ServerProduct = Product & { deleted_at?: string }

/**
 * Tarik perubahan produk dari server ke IndexedDB.
 * Penanda waktu diambil dari updated_at data server (bukan jam perangkat) agar aman dari jam yang salah.
 */
export async function pullProducts(): Promise<number> {
  let since = (await db.meta.get(LAST_SYNC))?.value
  let total = 0

  for (;;) {
    const rows = await api<ServerProduct[]>(`/products${since ? `?since=${encodeURIComponent(since)}` : ""}`)
    if (rows.length === 0) break

    const removed = rows.filter((r) => r.deleted_at).map((r) => r.id)
    const kept = rows.filter((r) => !r.deleted_at).map(({ deleted_at: _d, ...p }) => p as Product)
    await db.transaction("rw", db.products, db.meta, db.sales, async () => {
      // Stok tampil = stok server - transaksi yang belum terkirim (lihat offline-sync.md).
      const pending = pendingMap(await db.sales.where("sync_status").anyOf(UNSYNCED).toArray())
      if (removed.length) await db.products.bulkDelete(removed)
      if (kept.length) await db.products.bulkPut(applyPendingStock(kept, pending))
      since = rows[rows.length - 1].updated_at
      await db.meta.put({ key: LAST_SYNC, value: since })
    })
    total += rows.length
    if (rows.length < 5000) break // server membatasi 5000 baris per permintaan
  }
  return total
}

/** Hapus cache produk (dipakai saat ganti akun/keluar bila perlu). */
export async function resetProductCache() {
  await db.transaction("rw", db.products, db.meta, async () => {
    await db.products.clear()
    await db.meta.delete(LAST_SYNC)
  })
}
