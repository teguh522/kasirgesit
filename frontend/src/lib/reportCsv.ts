export interface DailyReport {
  date: string
  from: string
  to: string
  sales_count: number
  total: number
  discount: number
  cost: number
  gross_profit: number
  returns_count: number
  returns_total: number
  returns_cost: number
  net_total: number
  net_profit: number
  writeoff_count: number
  writeoff_loss: number
  profit_after_writeoff: number
  returns_by_payment: { method: string; count: number; amount: number }[]
  daily: { date: string; sales_count: number; total: number; discount: number; cost: number; gross_profit: number; returns_total: number; writeoff_loss: number }[]
  by_payment: { method: string; count: number; amount: number }[]
  by_cashier: { cashier_id: string; name: string; sales_count: number; total: number }[]
  top_products: { product_id: string; name: string; qty: number; revenue: number }[]
  shifts: {
    id: string
    cashier_name: string
    device_id: string
    opened_at: string
    closed_at: string | null
    opening_cash: number
    expected_cash: number | null
    counted_cash: number | null
    difference: number | null
    cash_refunds: number
    note: string
  }[]
}

export const METHOD_LABEL: Record<string, string> = { cash: "Tunai", qris: "QRIS", transfer: "Transfer" }

/** Sel CSV: kutip bila perlu; awalan = + - @ diberi apostrof agar Excel tidak menjalankannya sebagai rumus. */
export function cell(v: string | number | null): string {
  let s = v === null ? "" : String(v)
  if (typeof v === "string" && /^[=+\-@\t\r]/.test(s)) s = "'" + s
  return /[";\r\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s
}

const clock = (iso: string) =>
  new Intl.DateTimeFormat("id-ID", { hour: "2-digit", minute: "2-digit", hour12: false, timeZone: "Asia/Jakarta" }).format(new Date(iso))

/** CSV laporan: pemisah `;`, BOM UTF-8, uang berupa angka polos. */
export function reportCsv(r: DailyReport, storeName: string): string {
  const rows: (string | number | null)[][] = []
  const add = (...c: (string | number | null)[]) => rows.push(c)
  add("Laporan penjualan", storeName)
  add("Dari", r.from)
  add("Sampai", r.to)
  add()
  add("RINGKASAN")
  add("Omzet", r.total)
  add("Transaksi", r.sales_count)
  add("Diskon", r.discount)
  add("Harga pokok", r.cost)
  add("Laba kotor", r.gross_profit)
  add("Jumlah retur", r.returns_count)
  add("Nilai retur", r.returns_total)
  add("Omzet bersih", r.net_total)
  add("Laba bersih", r.net_profit)
  add("Jumlah laporan barang rusak disetujui", r.writeoff_count)
  add("Kerugian barang rusak", r.writeoff_loss)
  add("Laba setelah kerugian", r.profit_after_writeoff)
  add()
  add("PER HARI")
  add("Tanggal", "Transaksi", "Omzet", "Diskon", "Harga pokok", "Laba kotor", "Retur", "Kerugian barang rusak")
  for (const d of r.daily) add(d.date, d.sales_count, d.total, d.discount, d.cost, d.gross_profit, d.returns_total, d.writeoff_loss)
  add()
  add("PER METODE BAYAR")
  add("Metode", "Transaksi", "Jumlah")
  for (const p of r.by_payment) add(METHOD_LABEL[p.method] ?? p.method, p.count, p.amount)
  add()
  add("RETUR PER METODE BAYAR")
  add("Metode", "Retur", "Jumlah")
  for (const p of r.returns_by_payment) add(METHOD_LABEL[p.method] ?? p.method, p.count, p.amount)
  add()
  add("PER KASIR")
  add("Kasir", "Transaksi", "Total")
  for (const c of r.by_cashier) add(c.name || "Tidak dikenal", c.sales_count, c.total)
  add()
  add("PRODUK TERLARIS")
  add("Produk", "Terjual", "Pendapatan")
  for (const p of r.top_products) add(p.name, p.qty, p.revenue)
  add()
  add("SHIFT")
  add("Tanggal", "Kasir", "Buka", "Tutup", "Modal", "Seharusnya", "Retur tunai", "Uang fisik", "Selisih", "Catatan")
  for (const s of r.shifts) {
    add(s.opened_at.slice(0, 10), s.cashier_name || "Tidak dikenal", clock(s.opened_at), s.closed_at ? clock(s.closed_at) : "", s.opening_cash, s.expected_cash, s.cash_refunds, s.counted_cash, s.difference, s.note)
  }
  return "﻿" + rows.map((row) => row.map(cell).join(";")).join("\r\n") + "\r\n"
}

export function reportFileName(from: string, to: string): string {
  return `laporan-${from}_sd_${to}.csv`
}
