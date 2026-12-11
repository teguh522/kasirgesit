import type { Product } from "@/db/db"

/** Tipe dan fungsi murni stok opname (tahap 10). Kontrak: backend/doc/api.md (bagian Stok opname). */

export type OpnameStatus = "draft" | "completed" | "cancelled"

export interface OpnameItem {
  product_id: string
  barcode: string
  name: string
  unit: string
  cost_price: number
  system_qty: number
  counted_qty: number
  diff_qty: number
  diff_value: number
  counted_at: string
}

export interface OpnameSummary {
  id: string
  number: string
  status: OpnameStatus
  note: string
  item_count: number
  diff_qty: number
  diff_value: number
  short_count: number
  over_count: number
  created_at: string
  completed_at: string | null
}

export interface OpnameDetail extends OpnameSummary {
  created_by: string
  completed_by: string
  items: OpnameItem[]
}

export const OPNAME_STATUS_LABEL: Record<OpnameStatus, string> = { draft: "Draf", completed: "Selesai", cancelled: "Dibatalkan" }
export const MAX_OPNAME_QTY = 1_000_000

/** 3 -> "+3", -2 -> "−2", 0 -> "0". Tanda selalu tampil agar status tidak hanya bergantung warna. */
export function signed(n: number): string {
  if (n > 0) return `+${n}`
  if (n < 0) return `−${Math.abs(n)}`
  return "0"
}

/** Selisih berkata: "+3 lebih", "−2 kurang", "Sesuai". */
export function diffLabel(diff: number): string {
  if (diff > 0) return `${signed(diff)} lebih`
  if (diff < 0) return `${signed(diff)} kurang`
  return "Sesuai"
}

/** Teks isian jumlah fisik -> bilangan bulat 0..MAX, atau null bila kosong/tidak valid. */
export function parseCount(raw: string): number | null {
  const t = raw.trim()
  if (!/^\d+$/.test(t)) return null
  const n = Number(t)
  return n <= MAX_OPNAME_QTY ? n : null
}

export function summarize(items: Pick<OpnameItem, "diff_qty" | "diff_value">[]) {
  let short = 0
  let over = 0
  let same = 0
  let diffQty = 0
  let diffValue = 0
  for (const i of items) {
    diffQty += i.diff_qty
    diffValue += i.diff_value
    if (i.diff_qty < 0) short++
    else if (i.diff_qty > 0) over++
    else same++
  }
  return { count: items.length, short, over, same, diffQty, diffValue }
}

/** Produk yang cocok persis dengan barcode (hasil scan), hanya yang aktif. */
export function findByBarcode(products: Product[], code: string): Product | undefined {
  const c = code.trim()
  return c ? products.find((p) => p.active && p.barcode === c) : undefined
}

export function categoriesOf(products: Product[]): string[] {
  return [...new Set(products.filter((p) => p.active && p.category).map((p) => p.category))].sort((a, b) => a.localeCompare(b, "id"))
}

/** Daftar untuk lembar hitung: produk aktif (opsional satu kategori), urut nama. */
export function countSheetProducts(products: Product[], category: string | null): Product[] {
  return products
    .filter((p) => p.active && (category === null || p.category === category))
    .sort((a, b) => a.name.localeCompare(b.name, "id"))
}

/** Baris yang ditampilkan: hitungan terbaru di atas (memudahkan memeriksa hasil scan terakhir). */
export function sortLatestFirst<T extends { counted_at: string }>(items: T[]): T[] {
  return [...items].sort((a, b) => (a.counted_at < b.counted_at ? 1 : a.counted_at > b.counted_at ? -1 : 0))
}
