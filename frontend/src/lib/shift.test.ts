import { describe, expect, it } from "vitest"

import { differenceLabel, expectedCash, totalsByMethod } from "@/lib/shift"

const sale = (...p: [("cash" | "qris" | "transfer"), number][]) => ({ payments: p.map(([method, amount]) => ({ method, amount })) })

describe("shift", () => {
  it("kas seharusnya = modal + tunai saja", () => {
    expect(expectedCash(200000, [sale(["cash", 50000]), sale(["qris", 18000]), sale(["cash", 10000])])).toBe(260000)
  })
  it("tanpa transaksi = modal awal", () => {
    expect(expectedCash(150000, [])).toBe(150000)
  })
  it("total per metode", () => {
    expect(totalsByMethod([sale(["cash", 5], ["qris", 3]), sale(["transfer", 7])])).toEqual({ cash: 5, qris: 3, transfer: 7 })
  })
  it("selisih selalu berupa kata", () => {
    expect(differenceLabel(0)).toBe("Pas")
    expect(differenceLabel(5000)).toBe("Lebih Rp 5.000")
    expect(differenceLabel(-5000)).toBe("Kurang Rp 5.000")
  })
})
