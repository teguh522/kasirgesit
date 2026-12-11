import type { HeldItem, PaymentMethod, Product, Sale } from "@/db/db"
import { formatRupiah } from "@/lib/format"

export const MAX_QTY = 9999

/** Baris keranjang: harga dan nama disalin dari produk saat ditambahkan. */
export type CartLine = HeldItem

export function lineFromProduct(p: Pick<Product, "id" | "barcode" | "name" | "sell_price" | "cost_price">): CartLine {
  return {
    product_id: p.id,
    barcode: p.barcode,
    name: p.name,
    qty: 1,
    unit_price: p.sell_price,
    cost_price: p.cost_price,
  }
}

export function addToCart(lines: CartLine[], p: Parameters<typeof lineFromProduct>[0], qty = 1): CartLine[] {
  const i = lines.findIndex((l) => l.product_id === p.id)
  if (i === -1) return [...lines, { ...lineFromProduct(p), qty: Math.min(qty, MAX_QTY) }]
  return lines.map((l, j) => (j === i ? { ...l, qty: Math.min(l.qty + qty, MAX_QTY) } : l))
}

/** qty <= 0 menghapus baris. */
export function setQty(lines: CartLine[], productId: string, qty: number): CartLine[] {
  if (!(qty > 0)) return lines.filter((l) => l.product_id !== productId)
  const q = Math.min(Math.floor(qty), MAX_QTY)
  return lines.map((l) => (l.product_id === productId ? { ...l, qty: q } : l))
}

export const lineTotal = (l: Pick<CartLine, "unit_price" | "qty">) => l.unit_price * l.qty
export const itemCount = (lines: CartLine[]) => lines.reduce((n, l) => n + l.qty, 0)

export function calcTotals(lines: CartLine[], discount: number) {
  const subtotal = lines.reduce((n, l) => n + lineTotal(l), 0)
  const d = Math.min(Math.max(Math.round(Number(discount)) || 0, 0), subtotal)
  return { subtotal, discount: d, total: subtotal - d }
}

/** Saran uang diterima: uang pas dan pembulatan ke atas ke 10rb/50rb/100rb (maks 4). */
export function cashSuggestions(total: number): number[] {
  if (total <= 0) return []
  const up = (step: number) => Math.ceil(total / step) * step
  return [...new Set([total, up(10_000), up(50_000), up(100_000)])].sort((a, b) => a - b).slice(0, 4)
}

export function dateKey(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, "0")
  const day = String(d.getDate()).padStart(2, "0")
  return `${y}${m}${day}`
}

/** KODEPERANGKAT-YYYYMMDD-0001 */
export function receiptNo(deviceCode: string, d: Date, seq: number): string {
  return `${deviceCode}-${dateKey(d)}-${String(seq).padStart(4, "0")}`
}

interface BuildSaleInput {
  id: string
  receiptNo: string
  deviceCode: string
  cashier: { id: string; name: string }
  lines: CartLine[]
  discount: number
  method: PaymentMethod
  /** Uang diterima. Diabaikan untuk non-tunai (dianggap pas). */
  paid: number
  now: Date
  /** Shift terbuka saat transaksi (wajib sejak tahap 5). */
  shiftId?: string | null
}

/** Membentuk transaksi; melempar Error berpesan Indonesia bila tidak valid. */
export function buildSale(i: BuildSaleInput): Sale {
  if (i.lines.length === 0) throw new Error("Keranjang masih kosong. Pindai atau pilih produk.")
  const { subtotal, discount, total } = calcTotals(i.lines, i.discount)
  if (total < 0) throw new Error("Total tidak valid.")

  let paid = total
  if (i.method === "cash") {
    if (!(i.paid >= total)) throw new Error(`Uang diterima kurang ${formatRupiah(total - Math.max(i.paid || 0, 0))}.`)
    paid = i.paid
  }

  return {
    id: i.id,
    receipt_no: i.receiptNo,
    device_code: i.deviceCode,
    cashier_id: i.cashier.id,
    cashier_name: i.cashier.name,
    shift_id: i.shiftId ?? null,
    sold_at: i.now.toISOString(),
    subtotal,
    discount,
    total,
    paid,
    change: paid - total,
    items: i.lines.map((l) => ({
      product_id: l.product_id,
      barcode: l.barcode,
      name: l.name,
      qty: l.qty,
      unit_price: l.unit_price,
      cost_price: l.cost_price,
      discount: 0,
      line_total: lineTotal(l),
    })),
    payments: [{ method: i.method, amount: total }],
    sync_status: "pending",
  }
}

export const ACTIVE_CART_KEY = "cart.active"
export const ACTIVE_CART_MAX_AGE_MS = 24 * 60 * 60 * 1000

export function serializeCart(lines: CartLine[], discount: number, now: Date): string {
  return JSON.stringify({ lines, discount, saved_at: now.toISOString() })
}

/** Baca keranjang tersimpan. null bila kosong, rusak, tak berbentuk benar, atau lebih tua dari 24 jam. */
export function parseSavedCart(raw: string | undefined, now: Date): { lines: CartLine[]; discount: number } | null {
  if (!raw) return null
  try {
    const d = JSON.parse(raw)
    const savedAt = Date.parse(d?.saved_at)
    if (!Array.isArray(d?.lines) || !Number.isFinite(savedAt)) return null
    if (now.getTime() - savedAt > ACTIVE_CART_MAX_AGE_MS || savedAt - now.getTime() > 60_000) return null
    const lines: CartLine[] = []
    for (const l of d.lines) {
      const ok =
        l && typeof l.product_id === "string" && typeof l.name === "string" && typeof l.barcode === "string" &&
        Number.isInteger(l.qty) && l.qty > 0 && Number.isInteger(l.unit_price) && Number.isInteger(l.cost_price)
      if (!ok) return null
      lines.push({ product_id: l.product_id, barcode: l.barcode, name: l.name, qty: Math.min(l.qty, MAX_QTY), unit_price: l.unit_price, cost_price: l.cost_price })
    }
    if (lines.length === 0) return null
    return { lines, discount: Number.isFinite(d.discount) ? Math.max(0, Math.round(d.discount)) : 0 }
  } catch {
    return null
  }
}
