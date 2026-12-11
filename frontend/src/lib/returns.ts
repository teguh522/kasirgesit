/** Tipe dan fungsi murni retur penjualan (tahap 11). Kontrak: backend/doc/api.md (bagian Retur penjualan). */

export type PayMethod = "cash" | "qris" | "transfer"

export interface ReturnSummary {
  id: string
  number: string
  sale_id: string
  receipt_no: string
  method: PayMethod
  total: number
  item_count: number
  qty: number
  reason: string
  created_by: string
  created_at: string
}

export interface ReturnItem {
  sale_item_id: string
  product_id: string
  barcode: string
  name: string
  qty: number
  unit_price: number
  amount: number
  cost_price: number
  restock: boolean
}

export interface ReturnDetail extends ReturnSummary {
  shift_id: string | null
  items: ReturnItem[]
}

export interface SaleRow {
  id: string
  receipt_no: string
  sold_at: string
  total: number
  cashier_name: string
  method: PayMethod
  returned_total: number
  fully_returned: boolean
}

export interface SaleItemDetail {
  id: string
  product_id: string
  barcode: string
  name: string
  qty: number
  unit_price: number
  line_total: number
  net_amount: number
  returned_qty: number
  remaining_qty: number
}

export interface SaleDetail {
  id: string
  receipt_no: string
  sold_at: string
  subtotal: number
  discount: number
  total: number
  cashier_name: string
  method: PayMethod
  items: SaleItemDetail[]
  returns: ReturnSummary[]
}

export interface OpenShift {
  id: string
  cashier_name: string
  device_id: string
  opened_at: string
}

/** Isian per barang: jumlah yang diretur dan apakah masuk stok (false = rusak). */
export type Draft = Record<string, { qty: number; restock: boolean }>

export const MAX_RETURN_QTY = 9999

const METHOD_WORDS: Record<PayMethod, string> = { cash: "secara tunai", qris: "lewat QRIS", transfer: "lewat transfer" }
export const methodWords = (m: string) => METHOD_WORDS[m as PayMethod] ?? `lewat ${m}`

/**
 * Nilai retur `qty` unit setelah `returned` unit diretur sebelumnya dari baris berjumlah `total` dengan nilai bersih `net`.
 * Sama dengan server (floor(net*(p+q)/Q) - floor(net*p/Q)); BigInt agar aman dari pembulatan desimal.
 */
export function refundPreview(net: number, total: number, returned: number, qty: number): number {
  if (total <= 0 || qty <= 0) return 0
  const c = (r: number) => (BigInt(Math.round(net)) * BigInt(r)) / BigInt(total)
  return Number(c(returned + qty) - c(returned))
}

export function lineRefund(it: SaleItemDetail, qty: number): number {
  return refundPreview(it.net_amount, it.qty, it.returned_qty, qty)
}

export function draftTotal(items: SaleItemDetail[], draft: Draft): number {
  return items.reduce((s, it) => s + lineRefund(it, draft[it.id]?.qty ?? 0), 0)
}

export function draftQty(draft: Draft): number {
  return Object.values(draft).reduce((s, d) => s + d.qty, 0)
}

/** Pesan galat bila isian belum boleh dikirim, atau null. */
export function validateDraft(items: SaleItemDetail[], draft: Draft): string | null {
  let any = false
  for (const it of items) {
    const q = draft[it.id]?.qty ?? 0
    if (!Number.isInteger(q) || q < 0) return `Jumlah retur ${it.name} tidak valid.`
    if (q > it.remaining_qty) return `Jumlah retur ${it.name} melebihi sisa (${it.remaining_qty}).`
    if (q > 0) any = true
  }
  return any ? null : "Isi jumlah barang yang dikembalikan minimal satu."
}

export function draftPayload(items: SaleItemDetail[], draft: Draft): { sale_item_id: string; qty: number; restock: boolean }[] {
  return items.flatMap((it) => {
    const d = draft[it.id]
    return d && d.qty > 0 ? [{ sale_item_id: it.id, qty: d.qty, restock: d.restock }] : []
  })
}

/** Rincian untuk dialog konfirmasi: jumlah barang dan berapa yang rusak. */
export function draftSummary(items: SaleItemDetail[], draft: Draft): { qty: number; damaged: number; lines: number } {
  let qty = 0
  let damaged = 0
  let lines = 0
  for (const it of items) {
    const d = draft[it.id]
    if (!d || d.qty <= 0) continue
    lines++
    qty += d.qty
    if (!d.restock) damaged += d.qty
  }
  return { qty, damaged, lines }
}

/** Nilai retur yang tercetak/tampil di daftar: kalimat pengembalian uang. */
export function refundSentence(total: number, method: string, format: (n: number) => string): string {
  return `Kembalikan ${format(total)} ${methodWords(method)}`
}
