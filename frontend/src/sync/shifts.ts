import { ApiError, api } from "@/lib/api"
import { db, type Shift } from "@/db/db"

const BATCH = 50

interface ShiftResult {
  id: string
  status: "created" | "updated" | "duplicate" | "rejected" | "error"
  error?: string
}

/** Bentuk yang diterima server (lihat api.md); field lokal tidak ikut. */
function toPayload(s: Shift) {
  return {
    id: s.id,
    cashier_id: s.cashier_id,
    opened_at: s.opened_at,
    closed_at: s.closed_at,
    opening_cash: s.opening_cash,
    expected_cash: s.closed_at ? (s.expected_cash ?? null) : null,
    counted_cash: s.closed_at ? (s.counted_cash ?? null) : null,
    note: s.note ?? "",
  }
}

/**
 * Kirim shift berstatus pending (urut waktu buka), per 50. Harus dijalankan SEBELUM pushSales
 * karena server menolak transaksi yang shift-nya belum dikenal.
 * created/updated/duplicate -> synced; rejected -> failed; error/jaringan -> tetap pending.
 */
export async function pushShifts(): Promise<void> {
  for (;;) {
    const batch = (await db.shifts.where("sync_status").equals("pending").sortBy("opened_at")).slice(0, BATCH)
    if (batch.length === 0) return

    const res = await api<{ results: ShiftResult[] }>("/sync/shifts", {
      method: "POST",
      json: { device_id: batch[0].device_code, shifts: batch.map(toPayload) },
    })
    if (!res || !Array.isArray(res.results)) throw new ApiError(502, "Balasan server tidak dikenali.")

    const byId = new Map(res.results.map((r) => [r.id, r]))
    let progressed = 0
    await db.transaction("rw", db.shifts, async () => {
      for (const s of batch) {
        const r = byId.get(s.id)
        if (r && (r.status === "created" || r.status === "updated" || r.status === "duplicate")) {
          // Jangan menimpa perubahan yang terjadi saat kiriman berjalan (mis. shift ditutup di tengah jalan).
          const cur = await db.shifts.get(s.id)
          if (cur && cur.closed_at === s.closed_at) await db.shifts.update(s.id, { sync_status: "synced", sync_error: undefined })
          progressed++
        } else if (r && r.status === "rejected") {
          await db.shifts.update(s.id, { sync_status: "failed", sync_error: r.error ?? "Ditolak server." })
          progressed++
        }
      }
    })
    if (progressed < batch.length) throw new ApiError(502, "Server belum bisa menyimpan shift. Akan dicoba lagi.")
  }
}

export async function retryFailedShifts(ids?: string[]): Promise<void> {
  const failed = await db.shifts.where("sync_status").equals("failed").toArray()
  await db.transaction("rw", db.shifts, async () => {
    for (const s of failed) if (!ids || ids.includes(s.id)) await db.shifts.update(s.id, { sync_status: "pending", sync_error: undefined })
  })
}
