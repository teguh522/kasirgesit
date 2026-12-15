import type { Product, QueuedWriteoff } from "@/db/db"

export type WriteoffReason = "damaged" | "expired" | "other"
export type WriteoffStatus = "pending" | "approved" | "rejected"

export const MAX_WRITEOFF_QTY = 9999
export const MAX_NOTE = 200
export const SYNCED_KEEP_DAYS = 7

export const REASON_LABEL: Record<WriteoffReason, string> = { damaged: "Rusak", expired: "Kedaluwarsa", other: "Lainnya" }
export const STATUS_LABEL: Record<WriteoffStatus, string> = { pending: "Menunggu", approved: "Disetujui", rejected: "Ditolak" }

/** Satu laporan menurut server (GET /writeoffs). */
export interface Writeoff {
  id: string
  number: string
  product_id: string
  barcode: string
  name: string
  unit: string
  qty: number
  approved_qty: number | null
  reason: WriteoffReason
  note: string
  status: WriteoffStatus
  reported_by: string
  reported_at: string
  decided_by: string
  decided_at: string | null
  decision_note: string
  unit_cost: number
  loss: number
  created_at: string
}

export interface WriteoffList {
  pending_count: number
  items: Writeoff[]
}

export interface WriteoffResult {
  id: string
  status: "created" | "duplicate" | "rejected" | "error" | string
  number?: string
  error?: string
}

/** Pesan galat form lapor, atau null bila siap disimpan. Stok lokal hanya petunjuk; admin yang memutuskan. */
export function validateReport(product: Product | null, qty: number, reason: WriteoffReason | "", note: string): string | null {
  if (!product) return "Pilih produk terlebih dahulu."
  if (!Number.isInteger(qty) || qty < 1 || qty > MAX_WRITEOFF_QTY) return `Jumlah harus bilangan bulat 1 sampai ${MAX_WRITEOFF_QTY}.`
  if (!reason) return "Pilih alasan: rusak, kedaluwarsa, atau lainnya."
  if (note.trim().length > MAX_NOTE) return `Catatan maksimal ${MAX_NOTE} karakter.`
  return null
}

export function newReport(id: string, product: Product, qty: number, reason: WriteoffReason, note: string, userId: string, now: Date): QueuedWriteoff {
  const iso = now.toISOString()
  return {
    id, product_id: product.id, barcode: product.barcode, name: product.name, unit: product.unit, qty, reason, note: note.trim(),
    reported_by: userId, reported_at: iso, created_at: iso, sync_status: "pending",
  }
}

/** Badan POST /sync/writeoffs: hanya field yang dikenal server. */
export function toPayload(q: QueuedWriteoff) {
  return { id: q.id, product_id: q.product_id, qty: q.qty, reason: q.reason, note: q.note, reported_by: q.reported_by, reported_at: q.reported_at }
}

/**
 * Perbarui antrean menurut hasil server. created/duplicate -> synced (nomor disimpan);
 * rejected -> failed + pesan (tidak dihapus, agar pelapor melihatnya); status lain dibiarkan pending.
 */
export function applyResults(rows: QueuedWriteoff[], results: WriteoffResult[], now: Date): QueuedWriteoff[] {
  const byId = new Map(results.map((r) => [r.id, r]))
  return rows.map((q) => {
    const r = byId.get(q.id)
    if (!r) return q
    if (r.status === "created" || r.status === "duplicate") return { ...q, sync_status: "synced", number: r.number ?? q.number, sync_error: undefined, synced_at: now.toISOString() }
    if (r.status === "rejected") return { ...q, sync_status: "failed", sync_error: r.error || "Laporan ditolak server." }
    return q
  })
}

/** id laporan terkirim yang sudah lewat masa simpan (dibersihkan dari antrean). */
export function expiredSyncedIds(rows: QueuedWriteoff[], now: Date): string[] {
  const limit = now.getTime() - SYNCED_KEEP_DAYS * 86_400_000
  return rows.filter((q) => q.sync_status === "synced" && q.synced_at && Date.parse(q.synced_at) < limit).map((q) => q.id)
}

export const SYNC_LABEL: Record<QueuedWriteoff["sync_status"], string> = {
  pending: "Menunggu kirim",
  synced: "Terkirim ke admin",
  failed: "Ditolak server",
}

export const effectiveQty = (w: Pick<Writeoff, "qty" | "approved_qty" | "status">) => (w.status === "approved" ? (w.approved_qty ?? w.qty) : w.qty)
