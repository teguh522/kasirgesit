import { ApiError, api } from "@/lib/api"
import { db } from "@/db/db"
import { applyResults, expiredSyncedIds, toPayload, type WriteoffResult } from "@/lib/writeoff"

const BATCH = 100

/**
 * Kirim laporan barang rusak yang menunggu, per 100 (api.md, POST /api/sync/writeoffs).
 * created/duplicate -> synced; rejected -> failed (tetap tampil di perangkat); gangguan jaringan/server membiarkannya pending.
 */
export async function pushWriteoffs(): Promise<void> {
  for (;;) {
    const batch = await db.writeoffQueue.where("sync_status").equals("pending").limit(BATCH).toArray()
    if (batch.length === 0) break
    const res = await api<{ results: WriteoffResult[] }>("/sync/writeoffs", { method: "POST", json: { reports: batch.map(toPayload) } })
    if (!res || !Array.isArray(res.results)) throw new ApiError(502, "Balasan server tidak dikenali.")
    const next = applyResults(batch, res.results, new Date())
    const changed = next.filter((q, i) => q !== batch[i])
    if (changed.length === 0) throw new ApiError(502, "Server belum bisa menyimpan laporan. Akan dicoba lagi.")
    await db.writeoffQueue.bulkPut(changed)
    if (changed.length < batch.length) break // sisa belum final: coba lagi pada sinkron berikutnya
  }
  const old = expiredSyncedIds(await db.writeoffQueue.where("sync_status").equals("synced").toArray(), new Date())
  if (old.length) await db.writeoffQueue.bulkDelete(old)
}
