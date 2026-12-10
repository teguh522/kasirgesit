import { ApiError, api } from "@/lib/api"
import { db, type Sale } from "@/db/db"

const BATCH = 50

interface SaleResult {
  id: string
  status: "created" | "duplicate" | "rejected" | "error"
  error?: string
}

/** Bentuk yang diterima server (lihat api.md). Field lokal (cashier_name, sync_status, dst.) tidak ikut. */
function toPayload(s: Sale) {
  return {
    id: s.id,
    receipt_no: s.receipt_no,
    cashier_id: s.cashier_id,
    shift_id: s.shift_id,
    sold_at: s.sold_at,
    subtotal: s.subtotal,
    discount: s.discount,
    total: s.total,
    paid: s.paid,
    change: s.change,
    items: s.items.map((i) => ({
      product_id: i.product_id,
      barcode: i.barcode,
      name: i.name,
      qty: i.qty,
      unit_price: i.unit_price,
      cost_price: i.cost_price,
      discount: i.discount,
      line_total: i.line_total,
    })),
    payments: s.payments.map((p) => ({ method: p.method, amount: p.amount })),
  }
}

export interface PushSummary {
  sent: number
  failed: number
}

/**
 * Kirim semua transaksi berstatus pending ke server, berurutan menurut waktu jual, per 50.
 * created/duplicate -> synced; rejected -> failed (dengan alasan); error/jaringan -> tetap pending dan berhenti.
 * Melempar error bila gagal di tengah; hasil batch sebelumnya sudah tersimpan.
 */
export async function pushSales(): Promise<PushSummary> {
  const summary: PushSummary = { sent: 0, failed: 0 }
  for (;;) {
    const batch = (await db.sales.where("sync_status").equals("pending").sortBy("sold_at")).slice(0, BATCH)
    if (batch.length === 0) return summary

    const deviceId = batch[0].device_code
    const res = await api<{ results: SaleResult[] }>("/sync/transactions", {
      method: "POST",
      json: { device_id: deviceId, sales: batch.map(toPayload) },
    })
    if (!res || !Array.isArray(res.results)) throw new ApiError(502, "Balasan server tidak dikenali.")

    const byId = new Map(res.results.map((r) => [r.id, r]))
    const now = new Date().toISOString()
    let progressed = 0
    let transient = false
    await db.transaction("rw", db.sales, async () => {
      for (const s of batch) {
        const r = byId.get(s.id)
        if (r && (r.status === "created" || r.status === "duplicate")) {
          await db.sales.update(s.id, { sync_status: "synced", synced_at: now, sync_error: undefined })
          summary.sent++
          progressed++
        } else if (r && r.status === "rejected") {
          await db.sales.update(s.id, { sync_status: "failed", sync_error: r.error ?? "Ditolak server." })
          summary.failed++
          progressed++
        } else {
          transient = true // error sementara atau tidak ada di balasan: tetap pending
        }
      }
    })
    if (transient && progressed === 0) throw new ApiError(502, "Server belum bisa menyimpan transaksi. Akan dicoba lagi.")
    if (transient) return summary
  }
}

/** Kembalikan transaksi gagal ke antrean (setelah masalahnya diperbaiki, mis. produk dibuat ulang). */
export async function retryFailed(ids?: string[]): Promise<void> {
  const failed = await db.sales.where("sync_status").equals("failed").toArray()
  const target = failed.filter((s) => !ids || ids.includes(s.id))
  await db.transaction("rw", db.sales, async () => {
    for (const s of target) await db.sales.update(s.id, { sync_status: "pending", sync_error: undefined })
  })
}
