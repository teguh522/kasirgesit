import { describe, expect, it } from "vitest"

import type { Product } from "@/db/db"
import { categoriesOf, countSheetProducts, diffLabel, findByBarcode, parseCount, signed, sortLatestFirst, summarize } from "./opname"

const prod = (o: Partial<Product>): Product =>
  ({ id: "p", barcode: "111", name: "Kopi", category: "Minuman", unit: "pcs", cost_price: 0, sell_price: 0, stock: 0, min_stock: 0, active: true, updated_at: "", ...o }) as Product

describe("opname", () => {
  it("menampilkan selisih dengan tanda dan kata", () => {
    expect(signed(3)).toBe("+3")
    expect(signed(-2)).toBe("−2")
    expect(signed(0)).toBe("0")
    expect(diffLabel(3)).toBe("+3 lebih")
    expect(diffLabel(-2)).toBe("−2 kurang")
    expect(diffLabel(0)).toBe("Sesuai")
  })
  it("mengurai jumlah fisik", () => {
    expect(parseCount("0")).toBe(0)
    expect(parseCount(" 12 ")).toBe(12)
    expect(parseCount("")).toBeNull()
    expect(parseCount("-1")).toBeNull()
    expect(parseCount("1,5")).toBeNull()
    expect(parseCount("1000000")).toBe(1_000_000)
    expect(parseCount("1000001")).toBeNull()
  })
  it("meringkas kurang, lebih, dan sesuai", () => {
    const s = summarize([
      { diff_qty: -2, diff_value: -1400 },
      { diff_qty: 3, diff_value: 900 },
      { diff_qty: 0, diff_value: 0 },
    ])
    expect(s).toEqual({ count: 3, short: 1, over: 1, same: 1, diffQty: 1, diffValue: -500 })
    expect(summarize([]).count).toBe(0)
  })
  it("mencari produk menurut barcode persis dan hanya yang aktif", () => {
    const list = [prod({ id: "a", barcode: "111" }), prod({ id: "b", barcode: "222", active: false })]
    expect(findByBarcode(list, " 111 ")?.id).toBe("a")
    expect(findByBarcode(list, "11")).toBeUndefined()
    expect(findByBarcode(list, "222")).toBeUndefined()
    expect(findByBarcode(list, "")).toBeUndefined()
  })
  it("menyusun lembar hitung per kategori dan urut nama", () => {
    const list = [prod({ id: "1", name: "Teh", category: "Minuman" }), prod({ id: "2", name: "Roti", category: "Makanan" }), prod({ id: "3", name: "Abu", category: "Minuman", active: false }), prod({ id: "4", name: "Kopi", category: "Minuman" })]
    expect(countSheetProducts(list, null).map((p) => p.name)).toEqual(["Kopi", "Roti", "Teh"])
    expect(countSheetProducts(list, "Minuman").map((p) => p.name)).toEqual(["Kopi", "Teh"])
    expect(categoriesOf(list)).toEqual(["Makanan", "Minuman"])
  })
  it("mengurutkan hitungan terbaru di atas", () => {
    const r = sortLatestFirst([{ counted_at: "2026-12-11T01:00:00Z", n: 1 }, { counted_at: "2026-12-11T03:00:00Z", n: 3 }, { counted_at: "2026-12-11T02:00:00Z", n: 2 }])
    expect(r.map((x) => x.n)).toEqual([3, 2, 1])
  })
})
