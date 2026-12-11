import { db, type HeldOrder, type PaymentMethod, type Sale } from "@/db/db"
import { ACTIVE_CART_KEY, buildSale, dateKey, parseSavedCart, receiptNo, serializeCart, type CartLine } from "@/lib/cart"
import { pendingMap, type PendingMap } from "@/db/stock"
import { ensureDeviceCode } from "@/db/device"
import { getOpenShift } from "@/db/shifts"

/** Status yang stoknya masih harus dikurangkan secara lokal. */
export const UNSYNCED = ["pending", "failed"]

export async function loadPendingMap(): Promise<PendingMap> {
  return pendingMap(await db.sales.where("sync_status").anyOf(UNSYNCED).toArray())
}

interface SaveSaleInput {
  lines: CartLine[]
  discount: number
  method: PaymentMethod
  paid: number
  cashier: { id: string; name: string }
}

/**
 * Simpan transaksi: nomor struk + transaksi + pengurangan stok lokal dalam SATU transaksi Dexie.
 * Gagal di tengah = tidak ada yang tersimpan.
 */
export function saveSale(input: SaveSaleInput): Promise<Sale> {
  return db.transaction("rw", db.sales, db.products, db.meta, db.shifts, async () => {
    const now = new Date()
    const shift = await getOpenShift()
    if (!shift) throw new Error("Buka shift dulu sebelum berjualan.")

    const code = await ensureDeviceCode()
    await db.meta.delete(ACTIVE_CART_KEY) // keranjang tersimpan ikut lenyap atomik dengan penjualan

    const counterKey = `receipt.counter.${dateKey(now)}`
    const seq = Number((await db.meta.get(counterKey))?.value ?? 0) + 1
    await db.meta.put({ key: counterKey, value: String(seq) })

    const sale = buildSale({
      ...input,
      id: crypto.randomUUID(),
      receiptNo: receiptNo(code, now, seq),
      deviceCode: code,
      shiftId: shift.id,
      now,
    })
    await db.sales.add(sale)
    for (const it of sale.items) {
      await db.products.where("id").equals(it.product_id).modify((p) => {
        p.stock -= it.qty
      })
    }
    return sale
  })
}

export async function holdOrder(lines: CartLine[], discount: number): Promise<HeldOrder> {
  const order: HeldOrder = { id: crypto.randomUUID(), held_at: new Date().toISOString(), items: lines, discount }
  await db.heldOrders.add(order)
  return order
}

/** Simpan keranjang berjalan agar tahan mati lampu (offline-sync.md, tahap 13). Kosong = hapus. */
export async function saveActiveCart(lines: CartLine[], discount: number): Promise<void> {
  if (lines.length === 0) await db.meta.delete(ACTIVE_CART_KEY)
  else await db.meta.put({ key: ACTIVE_CART_KEY, value: serializeCart(lines, discount, new Date()) })
}

export async function loadActiveCart(): Promise<{ lines: CartLine[]; discount: number } | null> {
  const row = await db.meta.get(ACTIVE_CART_KEY)
  const cart = parseSavedCart(row?.value, new Date())
  if (row && !cart) await db.meta.delete(ACTIVE_CART_KEY)
  return cart
}
