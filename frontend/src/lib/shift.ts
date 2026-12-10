import type { Sale } from "@/db/db"
import { formatRupiah } from "@/lib/format"

/** Kas seharusnya = modal awal + semua pembayaran tunai pada shift (jumlah yang dialokasikan, kembalian sudah terpotong). */
export function expectedCash(opening: number, sales: Pick<Sale, "payments">[]): number {
  let cash = opening
  for (const s of sales) for (const p of s.payments) if (p.method === "cash") cash += p.amount
  return cash
}

/** Total per metode bayar pada shift. */
export function totalsByMethod(sales: Pick<Sale, "payments">[]): { cash: number; qris: number; transfer: number } {
  const t = { cash: 0, qris: 0, transfer: 0 }
  for (const s of sales) for (const p of s.payments) t[p.method] += p.amount
  return t
}

/** Selisih = uang fisik - kas seharusnya. Selalu berupa kata, bukan hanya warna/tanda. */
export function differenceLabel(diff: number): string {
  if (diff === 0) return "Pas"
  return diff > 0 ? `Lebih ${formatRupiah(diff)}` : `Kurang ${formatRupiah(-diff)}`
}
