import type { Product } from "@/db/db"

export type SupplierReturnResolution = "refund" | "credit" | "replacement"
export type SupplierReturnReason = "damaged" | "expired" | "wrong_item" | "other"

export interface SupplierReturnItem {
  id: string
  product_id: string
  barcode: string
  name: string
  unit: string
  qty: number
  unit_cost: number
  line_total: number
  reason: SupplierReturnReason
}

export interface SupplierReturnSummary {
  id: string
  number: string
  supplier_id: string
  supplier_name: string
  resolution: SupplierReturnResolution
  reference: string
  note: string
  total: number
  item_count: number
  qty: number
  created_by: string
  created_at: string
}

export interface SupplierReturnDetail extends SupplierReturnSummary {
  items: SupplierReturnItem[]
}

/** Baris pada form retur (belum disimpan). `stock` = stok lokal saat dipilih, hanya untuk batas awal. */
export interface ReturnLine {
  product_id: string
  barcode: string
  name: string
  unit: string
  stock: number
  cost_price: number
  qty: number
  reason: SupplierReturnReason
}

export const MAX_SR_ITEMS = 200
export const MAX_SR_QTY = 1_000_000
export const MAX_SR_REFERENCE = 60

export const RESOLUTION_LABEL: Record<SupplierReturnResolution, string> = {
  refund: "Uang kembali",
  credit: "Potong tagihan",
  replacement: "Tukar barang",
}

export const REASON_LABEL: Record<SupplierReturnReason, string> = {
  damaged: "Rusak",
  expired: "Kedaluwarsa",
  wrong_item: "Salah kirim",
  other: "Lainnya",
}

export const lineValue = (l: Pick<ReturnLine, "qty" | "cost_price">) => l.qty * l.cost_price
export const returnTotal = (lines: Pick<ReturnLine, "qty" | "cost_price">[]) => lines.reduce((s, l) => s + lineValue(l), 0)

export function lineFromProduct(p: Product): ReturnLine {
  return { product_id: p.id, barcode: p.barcode, name: p.name, unit: p.unit, stock: p.stock, cost_price: p.cost_price, qty: 1, reason: "damaged" }
}

/** Pesan galat untuk form retur, atau null bila siap dikirim. Server tetap memeriksa stok sebenarnya. */
export function validateReturn(supplierId: string, resolution: SupplierReturnResolution | "", reference: string, lines: ReturnLine[]): string | null {
  if (!supplierId) return "Pilih supplier terlebih dahulu."
  if (!resolution) return "Pilih penyelesaian retur."
  if (reference.trim().length > MAX_SR_REFERENCE) return `Nomor referensi maksimal ${MAX_SR_REFERENCE} karakter.`
  if (lines.length === 0) return "Tambahkan minimal satu barang yang akan diretur."
  if (lines.length > MAX_SR_ITEMS) return `Satu retur maksimal ${MAX_SR_ITEMS} barang.`
  for (const [i, l] of lines.entries()) {
    if (!Number.isInteger(l.qty) || l.qty < 1 || l.qty > MAX_SR_QTY) return `Jumlah pada baris ${i + 1} (${l.name}) harus bilangan bulat 1 sampai ${MAX_SR_QTY}.`
    if (l.qty > l.stock) return `Jumlah ${l.name} melebihi stok (${l.stock} ${l.unit}). Kurangi jumlahnya.`
  }
  return null
}

/** Badan permintaan. Harga tidak dikirim: server memakai harga modal produk. */
export function toPayload(id: string, supplierId: string, resolution: SupplierReturnResolution, reference: string, note: string, lines: ReturnLine[]) {
  return {
    id,
    supplier_id: supplierId,
    resolution,
    reference: reference.trim(),
    note: note.trim(),
    items: lines.map((l) => ({ product_id: l.product_id, qty: l.qty, reason: l.reason })),
  }
}

/** Kalimat penyelesaian untuk detail dan cetak. */
export function resolutionSentence(r: SupplierReturnResolution, total: number, fmt: (n: number) => string): string {
  switch (r) {
    case "refund": return `Supplier mengembalikan uang sebesar ${fmt(total)}`
    case "credit": return `Nilai ${fmt(total)} memotong tagihan ke supplier`
    case "replacement": return `Supplier menukar dengan barang senilai ${fmt(total)}`
  }
}
