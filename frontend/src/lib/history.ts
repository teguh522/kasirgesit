import type { Sale } from "@/db/db"

export const HISTORY_LIMIT = 100

export interface HistoryFilter {
  /** Potongan nomor struk (tak peka huruf besar/kecil). */
  query: string
  /** true = hanya transaksi hari ini menurut jam perangkat. */
  todayOnly: boolean
  now: Date
}

function startOfDay(d: Date): number {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()
}

/** Predikat untuk daftar riwayat transaksi di perangkat ini. */
export function historyMatcher(f: HistoryFilter): (s: Pick<Sale, "receipt_no" | "sold_at">) => boolean {
  const q = f.query.trim().toLowerCase()
  const from = startOfDay(f.now)
  const to = from + 24 * 60 * 60 * 1000
  return (s) => {
    if (q && !s.receipt_no.toLowerCase().includes(q)) return false
    if (f.todayOnly) {
      const t = new Date(s.sold_at).getTime()
      if (!(t >= from && t < to)) return false
    }
    return true
  }
}
