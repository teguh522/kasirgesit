import { db, type HeldOrder, type PaymentMethod, type Sale } from "@/db/db"
import { buildSale, dateKey, receiptNo, type CartLine } from "@/lib/cart"
import { pendingMap, type PendingMap } from "@/db/stock"

const DEVICE_KEY = "device.code"
const ALPHABET = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

function randomCode(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(4))
  return Array.from(bytes, (b) => ALPHABET[b % ALPHABET.length]).join("")
}

export async function loadPendingMap(): Promise<PendingMap> {
  return pendingMap(await db.sales.where("sync_status").equals("pending").toArray())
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
  return db.transaction("rw", db.sales, db.products, db.meta, async () => {
    const now = new Date()

    let code = (await db.meta.get(DEVICE_KEY))?.value
    if (!code) {
      code = randomCode()
      await db.meta.put({ key: DEVICE_KEY, value: code })
    }

    const counterKey = `receipt.counter.${dateKey(now)}`
    const seq = Number((await db.meta.get(counterKey))?.value ?? 0) + 1
    await db.meta.put({ key: counterKey, value: String(seq) })

    const sale = buildSale({
      ...input,
      id: crypto.randomUUID(),
      receiptNo: receiptNo(code, now, seq),
      deviceCode: code,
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
