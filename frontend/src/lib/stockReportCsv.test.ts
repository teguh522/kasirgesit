import { describe, expect, it } from "vitest"

import { filterStock, stockCsv, stockFileName, type StockItem, type StockReportData } from "./stockReportCsv"

const item = (o: Partial<StockItem>): StockItem => ({ product_id: "p", barcode: "111", name: "Kopi", category: "Minuman", unit: "pcs", stock: 8, min_stock: 5, cost_price: 12000, sell_price: 18000, stock_value: 96000, status: "ok", sold_qty: 2, restock_qty: 0, adjustment_qty: -3, return_qty: 2, supplier_return_qty: 1, writeoff_qty: 3, ...o })
const items = [item({ name: "Abu", barcode: "444", stock: 0, status: "out" }), item({ name: "Roti", barcode: "222", stock: 4, status: "low" }), item({})]
const data: StockReportData = { from: "2026-12-01", to: "2026-12-10", generated_at: "", items, summary: { product_count: 3, total_stock: 12, cost_value: 96000, sell_value: 0, out_count: 1, low_count: 1 }, supplier_returns: { count: 2, qty: 5, total: 13500, by_resolution: [{ resolution: "credit", count: 2, qty: 5, total: 13500 }] }, writeoffs: { count: 2, qty: 5, loss: 12000, by_reason: [{ reason: "damaged", count: 1, qty: 3, loss: 9000 }, { reason: "expired", count: 1, qty: 2, loss: 3000 }] } }

describe("stockReportCsv", () => {
  it("menyaring menurut status dan kata kunci", () => {
    expect(filterStock(items, "all", "").length).toBe(3)
    expect(filterStock(items, "low", "").map((i) => i.name)).toEqual(["Roti"])
    expect(filterStock(items, "all", " KOP ").map((i) => i.name)).toEqual(["Kopi"])
    expect(filterStock(items, "all", "444").map((i) => i.name)).toEqual(["Abu"])
  })
  it("membuat CSV dengan BOM, status berkata, dan hanya baris tersaring", () => {
    const out = stockCsv(data, filterStock(items, "out", ""), "Hasna Mart")
    expect(out.startsWith("﻿")).toBe(true)
    expect(out).toContain("444;Abu;Minuman;pcs;0;5;Habis;12000;18000;96000;2;0;-3;2;1;3")
    expect(out).not.toContain("Roti")
    expect(out).toContain("Nilai persediaan;96000")
    expect(out).toContain("Barang rusak/kedaluwarsa (jumlah laporan, barang, kerugian);2;5;12000")
    expect(out).toContain("Barang rusak: Kedaluwarsa (jumlah laporan, barang, kerugian);1;2;3000")
    expect(out).toContain("Retur ke supplier (jumlah retur, barang, nilai);2;5;13500")
    expect(out).toContain("Retur supplier: Potong tagihan (jumlah retur, barang, nilai);2;5;13500")
  })
  it("nama berkas memuat rentang", () => {
    expect(stockFileName("2026-12-01", "2026-12-10")).toBe("stok-2026-12-01_sd_2026-12-10.csv")
  })
})
