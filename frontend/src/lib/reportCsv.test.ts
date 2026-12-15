import { describe, expect, it } from "vitest"

import { cell, reportCsv, reportFileName, type DailyReport } from "./reportCsv"

const base: DailyReport = {
  date: "2026-12-09", from: "2026-12-09", to: "2026-12-10", sales_count: 2, total: 68000, discount: 2000, cost: 45000, gross_profit: 23000,
  returns_count: 1, returns_total: 18000, returns_cost: 6000, net_total: 50000, net_profit: 11000, writeoff_count: 1, writeoff_loss: 3000, profit_after_writeoff: 8000,
  returns_by_payment: [{ method: "cash", count: 1, amount: 18000 }],
  daily: [
    { date: "2026-12-09", sales_count: 2, total: 68000, discount: 2000, cost: 45000, gross_profit: 23000, returns_total: 18000, writeoff_loss: 3000 },
    { date: "2026-12-10", sales_count: 0, total: 0, discount: 0, cost: 0, gross_profit: 0, returns_total: 0, writeoff_loss: 0 },
  ],
  by_payment: [{ method: "cash", count: 2, amount: 68000 }],
  by_cashier: [{ cashier_id: "u", name: "Sari; Kasir", sales_count: 2, total: 68000 }],
  top_products: [{ product_id: "p", name: "=HYPERLINK(\"x\")", qty: 3, revenue: 68000 }],
  shifts: [],
}

describe("reportCsv", () => {
  it("memakai BOM, pemisah titik koma, dan uang polos", () => {
    const out = reportCsv(base, "Hasna Mart")
    expect(out.startsWith("﻿")).toBe(true)
    expect(out).toContain("Omzet;68000")
    expect(out).toContain("2026-12-10;0;0;0;0;0;0;0")
    expect(out).toContain("2026-12-09;2;68000;2000;45000;23000;18000;3000")
    expect(out).toContain("Kerugian barang rusak;3000")
    expect(out).toContain("Laba setelah kerugian;8000")
    expect(out).toContain("Nilai retur;18000")
    expect(out).toContain("Omzet bersih;50000")
    expect(out).toContain("Tunai;1;18000")
    expect(out).toContain("Tunai;2;68000")
  })
  it("mengutip sel bertanda ; dan menetralkan rumus", () => {
    const out = reportCsv(base, "Hasna Mart")
    expect(out).toContain('"Sari; Kasir"')
    expect(out).toContain("'=HYPERLINK")
    expect(cell("a\"b")).toBe('"a""b"')
    expect(cell(-500)).toBe("-500")
    expect(cell(null)).toBe("")
  })
  it("nama berkas memuat rentang", () => {
    expect(reportFileName("2026-12-01", "2026-12-10")).toBe("laporan-2026-12-01_sd_2026-12-10.csv")
  })
})
