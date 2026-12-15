import { cell } from "@/lib/reportCsv"
import { RESOLUTION_LABEL, type SupplierReturnResolution } from "@/lib/supplierReturn"

export type StockStatus = "out" | "low" | "ok"

export interface StockItem {
  product_id: string
  barcode: string
  name: string
  category: string
  unit: string
  stock: number
  min_stock: number
  cost_price: number
  sell_price: number
  stock_value: number
  status: StockStatus
  sold_qty: number
  restock_qty: number
  adjustment_qty: number
  return_qty: number
  supplier_return_qty: number
}

export interface SupplierReturnsSummary {
  count: number
  qty: number
  total: number
  by_resolution: { resolution: SupplierReturnResolution; count: number; qty: number; total: number }[]
}

export interface StockReportData {
  from: string
  to: string
  generated_at: string
  summary: { product_count: number; total_stock: number; cost_value: number; sell_value: number; out_count: number; low_count: number }
  supplier_returns: SupplierReturnsSummary
  items: StockItem[]
}

export const STATUS_LABEL: Record<StockStatus, string> = { out: "Habis", low: "Menipis", ok: "Aman" }

/** Menyaring menurut status dan kata kunci (nama atau barcode, tak peka huruf besar). */
export function filterStock(items: StockItem[], status: StockStatus | "all", query: string): StockItem[] {
  const q = query.trim().toLowerCase()
  return items.filter((i) => (status === "all" || i.status === status) && (!q || i.name.toLowerCase().includes(q) || i.barcode.toLowerCase().includes(q)))
}

/** CSV stok: pemisah `;`, BOM UTF-8, uang polos. `items` sudah disaring oleh pemanggil. */
export function stockCsv(r: StockReportData, items: StockItem[], storeName: string): string {
  const rows: (string | number)[][] = [
    ["Laporan stok", storeName],
    ["Dari (pergerakan)", r.from],
    ["Sampai (pergerakan)", r.to],
    ["Nilai persediaan", r.summary.cost_value],
    ["Retur ke supplier (jumlah retur, barang, nilai)", r.supplier_returns.count, r.supplier_returns.qty, r.supplier_returns.total],
    ...r.supplier_returns.by_resolution.map((x) => [`Retur supplier: ${RESOLUTION_LABEL[x.resolution]} (jumlah retur, barang, nilai)`, x.count, x.qty, x.total]),
    [],
    ["Barcode", "Nama", "Kategori", "Satuan", "Stok", "Stok minimum", "Status", "Harga beli", "Harga jual", "Nilai persediaan", "Terjual", "Masuk", "Penyesuaian", "Retur", "Retur supplier"],
    ...items.map((i) => [i.barcode, i.name, i.category, i.unit, i.stock, i.min_stock, STATUS_LABEL[i.status], i.cost_price, i.sell_price, i.stock_value, i.sold_qty, i.restock_qty, i.adjustment_qty, i.return_qty, i.supplier_return_qty]),
  ]
  return "﻿" + rows.map((row) => row.map(cell).join(";")).join("\r\n") + "\r\n"
}

export const stockFileName = (from: string, to: string) => `stok-${from}_sd_${to}.csv`
