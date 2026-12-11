import type { Product } from "@/db/db"

export type POStatus = "draft" | "ordered" | "partial" | "received" | "cancelled"

export interface Supplier {
  id: string
  name: string
  phone: string
  address: string
  note: string
  active: boolean
}

export interface POItem {
  id: string
  product_id: string
  barcode: string
  name: string
  unit: string
  qty_ordered: number
  qty_received: number
  unit_cost: number
  line_total: number
}

export interface POSummary {
  id: string
  number: string
  supplier_id: string
  supplier_name: string
  status: POStatus
  expected_date: string | null
  note: string
  total: number
  item_count: number
  qty_ordered: number
  qty_received: number
  created_at: string
  ordered_at: string | null
  completed_at: string | null
}

export interface PODetail extends POSummary {
  created_by: string
  items: POItem[]
}

/** Baris pada form PO (belum disimpan). */
export interface DraftLine {
  product_id: string
  barcode: string
  name: string
  unit: string
  qty: number
  unit_cost: number
}

export const MAX_PO_ITEMS = 200
export const MAX_PO_QTY = 1_000_000
export const MAX_PO_UNIT_COST = 1_000_000_000

export const PO_STATUS_LABEL: Record<POStatus, string> = {
  draft: "Draf",
  ordered: "Dipesan",
  partial: "Sebagian",
  received: "Diterima",
  cancelled: "Dibatalkan",
}

export const lineTotal = (l: Pick<DraftLine, "qty" | "unit_cost">) => l.qty * l.unit_cost
export const poTotal = (lines: Pick<DraftLine, "qty" | "unit_cost">[]) => lines.reduce((s, l) => s + lineTotal(l), 0)

/** Pesan galat untuk form PO, atau null bila siap dikirim. */
export function validateDraft(supplierId: string, lines: DraftLine[]): string | null {
  if (!supplierId) return "Pilih supplier terlebih dahulu."
  if (lines.length === 0) return "Tambahkan minimal satu barang ke PO."
  if (lines.length > MAX_PO_ITEMS) return `Satu PO maksimal ${MAX_PO_ITEMS} barang.`
  for (const [i, l] of lines.entries()) {
    if (!Number.isInteger(l.qty) || l.qty < 1 || l.qty > MAX_PO_QTY) return `Jumlah pada baris ${i + 1} (${l.name}) harus bilangan bulat 1 sampai ${MAX_PO_QTY}.`
    if (l.unit_cost < 0 || l.unit_cost > MAX_PO_UNIT_COST) return `Harga beli pada baris ${i + 1} (${l.name}) tidak valid.`
  }
  return null
}

export function toPayload(supplierId: string, expectedDate: string, note: string, lines: DraftLine[]) {
  return {
    supplier_id: supplierId,
    expected_date: expectedDate || null,
    note: note.trim(),
    items: lines.map((l) => ({ product_id: l.product_id, qty: l.qty, unit_cost: l.unit_cost })),
  }
}

export function lineFromProduct(p: Product): DraftLine {
  return { product_id: p.id, barcode: p.barcode, name: p.name, unit: p.unit, qty: 1, unit_cost: p.cost_price }
}

export function lineFromItem(i: POItem): DraftLine {
  return { product_id: i.product_id, barcode: i.barcode, name: i.name, unit: i.unit, qty: i.qty_ordered, unit_cost: i.unit_cost }
}

/** Hasil pencarian produk untuk menambah baris: produk aktif, belum ada di PO, maksimal `limit`. */
export function searchProducts(products: Product[], query: string, usedIds: ReadonlySet<string>, limit = 8): Product[] {
  const q = query.trim().toLowerCase()
  if (!q) return []
  const out: Product[] = []
  for (const p of products) {
    if (!p.active || usedIds.has(p.id)) continue
    if (p.name.toLowerCase().includes(q) || p.barcode.toLowerCase().includes(q)) {
      out.push(p)
      if (out.length >= limit) break
    }
  }
  return out
}

export const outstanding = (i: Pick<POItem, "qty_ordered" | "qty_received">) => Math.max(0, i.qty_ordered - i.qty_received)

/** Jumlah awal di dialog Terima barang: seluruh sisa tiap baris (kunci = id baris). */
export function receiveDefaults(items: POItem[]): Record<string, number> {
  return Object.fromEntries(items.map((i) => [i.id, outstanding(i)]))
}

/** Baris yang dikirim ke server (hanya qty > 0). Galat bila ada yang melebihi sisa atau tidak ada yang diisi. */
export function receivePayload(items: POItem[], qtys: Record<string, number>): { lines: { item_id: string; qty: number }[]; error: string | null } {
  const lines: { item_id: string; qty: number }[] = []
  for (const i of items) {
    const q = qtys[i.id] ?? 0
    if (!Number.isInteger(q) || q < 0) return { lines: [], error: `Jumlah ${i.name} harus bilangan bulat, minimal 0.` }
    if (q > outstanding(i)) return { lines: [], error: `Jumlah ${i.name} melebihi sisa pesanan (sisa ${outstanding(i)}).` }
    if (q > 0) lines.push({ item_id: i.id, qty: q })
  }
  if (lines.length === 0) return { lines, error: "Isi jumlah barang yang diterima minimal pada satu baris." }
  return { lines, error: null }
}

/** Aksi yang tersedia menurut status (cermin aturan server). */
export function actionsFor(status: POStatus) {
  return {
    edit: status === "draft",
    order: status === "draft",
    receive: status === "ordered" || status === "partial",
    close: status === "partial",
    cancel: status === "draft" || status === "ordered",
    print: status !== "draft",
  }
}
