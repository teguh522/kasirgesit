import { describe, expect, it } from "vitest"

import { draftPayload, draftQty, draftSummary, draftTotal, methodWords, refundPreview, refundSentence, validateDraft, type Draft, type SaleItemDetail } from "./returns"

const item = (o: Partial<SaleItemDetail>): SaleItemDetail => ({
  id: "a", product_id: "p", barcode: "111", name: "Kopi", qty: 3, unit_price: 3000, line_total: 9000, net_amount: 8591, returned_qty: 0, remaining_qty: 3, ...o,
})

describe("returns", () => {
  it("menghitung nilai retur kumulatif seperti server", () => {
    expect(refundPreview(8591, 3, 0, 1)).toBe(2863)
    expect(refundPreview(8591, 3, 1, 2)).toBe(5728)
    for (const split of [[1, 1, 1], [2, 1], [3], [1, 2]]) {
      let p = 0
      let sum = 0
      for (const q of split) {
        sum += refundPreview(8591, 3, p, q)
        p += q
      }
      expect(sum).toBe(8591)
    }
    expect(refundPreview(8591, 3, 0, 0)).toBe(0)
    expect(refundPreview(0, 3, 0, 2)).toBe(0)
  })
  it("tidak kehilangan ketelitian pada angka besar", () => {
    // 1e12 * 9999 melewati 2^53; BigInt tetap tepat
    expect(refundPreview(1_000_000_000_000, 9999, 0, 9999)).toBe(1_000_000_000_000)
    expect(refundPreview(999_999_999_999, 9999, 0, 1)).toBe(100_010_001)
  })
  it("menjumlah total, jumlah barang, dan payload hanya baris > 0", () => {
    const items = [item({ id: "a" }), item({ id: "b", net_amount: 1909, qty: 2, remaining_qty: 2 })]
    const d: Draft = { a: { qty: 1, restock: true }, b: { qty: 1, restock: false }, c: { qty: 0, restock: true } }
    expect(draftTotal(items, d)).toBe(2863 + 954)
    expect(draftQty(d)).toBe(2)
    expect(draftPayload(items, d)).toEqual([{ sale_item_id: "a", qty: 1, restock: true }, { sale_item_id: "b", qty: 1, restock: false }])
    expect(draftSummary(items, d)).toEqual({ qty: 2, damaged: 1, lines: 2 })
  })
  it("memvalidasi isian", () => {
    const items = [item({ id: "a", remaining_qty: 2 })]
    expect(validateDraft(items, {})).toMatch(/minimal satu/)
    expect(validateDraft(items, { a: { qty: 0, restock: true } })).toMatch(/minimal satu/)
    expect(validateDraft(items, { a: { qty: 3, restock: true } })).toMatch(/melebihi sisa/)
    expect(validateDraft(items, { a: { qty: -1, restock: true } })).toMatch(/tidak valid/)
    expect(validateDraft(items, { a: { qty: 2, restock: true } })).toBeNull()
  })
  it("kalimat pengembalian mengikuti metode", () => {
    expect(methodWords("cash")).toBe("secara tunai")
    expect(methodWords("qris")).toBe("lewat QRIS")
    expect(refundSentence(18000, "transfer", (n) => `Rp ${n}`)).toBe("Kembalikan Rp 18000 lewat transfer")
  })
})
