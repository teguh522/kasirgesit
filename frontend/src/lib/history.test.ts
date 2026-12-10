import { describe, expect, it } from "vitest"

import { historyMatcher } from "@/lib/history"

const now = new Date(2026, 11, 10, 15, 0, 0) // 10 Des 2026, jam perangkat
const at = (y: number, m: number, d: number, h: number, min = 0) => new Date(y, m - 1, d, h, min).toISOString()
const s = (receipt_no: string, sold_at: string) => ({ receipt_no, sold_at })

describe("historyMatcher", () => {
  it("hari ini: termasuk 00:00 dan 23:59, tidak termasuk kemarin dan besok", () => {
    const m = historyMatcher({ query: "", todayOnly: true, now })
    expect(m(s("A-1", at(2026, 12, 10, 0, 0)))).toBe(true)
    expect(m(s("A-2", at(2026, 12, 10, 23, 59)))).toBe(true)
    expect(m(s("A-3", at(2026, 12, 9, 23, 59)))).toBe(false)
    expect(m(s("A-4", at(2026, 12, 11, 0, 0)))).toBe(false)
  })
  it("semua: tidak membatasi tanggal", () => {
    expect(historyMatcher({ query: "", todayOnly: false, now })(s("A-1", at(2020, 1, 1, 1)))).toBe(true)
  })
  it("cari potongan nomor struk tanpa peduli huruf besar/kecil dan spasi tepi", () => {
    const m = historyMatcher({ query: "  uaby-2026 ", todayOnly: false, now })
    expect(m(s("UABY-20261210-0003", at(2026, 12, 10, 9)))).toBe(true)
    expect(m(s("ZZZZ-20261210-0003", at(2026, 12, 10, 9)))).toBe(false)
  })
  it("pencarian dan hari ini digabung", () => {
    const m = historyMatcher({ query: "0003", todayOnly: true, now })
    expect(m(s("UABY-20261210-0003", at(2026, 12, 10, 9)))).toBe(true)
    expect(m(s("UABY-20261209-0003", at(2026, 12, 9, 9)))).toBe(false)
  })
})
