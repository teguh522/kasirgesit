import { ApiError, api } from "@/lib/api"
import { db } from "@/db/db"
import { reprintEvent, settledIds, type ActivityResult } from "@/lib/activityQueue"

const BATCH = 100

/** Catat cetak ulang ke antrean (offline pun bisa). Dipanggil sebelum dialog cetak dibuka. */
export async function queueReprint(receiptNo: string, userId: string): Promise<void> {
  await db.activityQueue.add(reprintEvent(receiptNo, userId, new Date()))
}

/**
 * Kirim antrean peristiwa ke log aktivitas, per 100 (api.md, POST /api/sync/activity).
 * Hasil final (created/duplicate/rejected) menghapus baris; kegagalan jaringan/server membiarkannya.
 */
export async function pushActivity(): Promise<void> {
  for (;;) {
    const batch = (await db.activityQueue.orderBy("created_at").limit(BATCH).toArray())
    if (batch.length === 0) return
    const res = await api<{ results: ActivityResult[] }>("/sync/activity", {
      method: "POST",
      json: { events: batch.map(({ id, type, at, user_id, receipt_no }) => ({ id, type, at, user_id, receipt_no })) },
    })
    if (!res || !Array.isArray(res.results)) throw new ApiError(502, "Balasan server tidak dikenali.")
    const done = settledIds(res.results)
    if (done.length === 0) throw new ApiError(502, "Server belum bisa menyimpan log. Akan dicoba lagi.")
    await db.activityQueue.bulkDelete(done)
    if (done.length < batch.length) return // sisa belum final: coba lagi pada sinkron berikutnya
  }
}
