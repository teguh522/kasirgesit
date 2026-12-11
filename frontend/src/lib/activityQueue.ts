import type { QueuedActivity } from "@/db/db"

/** Peristiwa cetak ulang struk untuk antrean. Lihat offline-sync.md (tahap 17). */
export function reprintEvent(receiptNo: string, userId: string, now: Date, id: string = crypto.randomUUID()): QueuedActivity {
  const iso = now.toISOString()
  return { id, type: "receipt.reprint", at: iso, user_id: userId, receipt_no: receiptNo, created_at: iso }
}

export interface ActivityResult {
  id: string
  status: "created" | "duplicate" | "rejected" | string
  error?: string
}

/** id yang boleh dihapus dari antrean: diterima, sudah ada, atau ditolak (akan ditolak lagi bila diulang). */
export function settledIds(results: ActivityResult[]): string[] {
  return results.filter((r) => r.status === "created" || r.status === "duplicate" || r.status === "rejected").map((r) => r.id)
}
