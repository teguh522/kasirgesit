import { describe, expect, it } from "vitest"

import { resolutionSentence, returnTotal, toPayload, validateReturn, type ReturnLine } from "./supplierReturn"

const line = (o: Partial<ReturnLine> = {}): ReturnLine => ({ product_id: "p1", barcode: "111", name: "Kopi", unit: "pcs", stock: 10, cost_price: 3000, qty: 2, reason: "damaged", ...o })

describe("supplierReturn", () => {
  it("menghitung total dari harga modal", () => {
    expect(returnTotal([line(), line({ qty: 1, cost_price: 1500 })])).toBe(7500)
  })
  it("memvalidasi form", () => {
    expect(validateReturn("", "credit", "", [line()])).toMatch(/supplier/i)
    expect(validateReturn("s", "", "", [line()])).toMatch(/penyelesaian/i)
    expect(validateReturn("s", "credit", "", [])).toMatch(/minimal satu/i)
    expect(validateReturn("s", "credit", "x".repeat(61), [line()])).toMatch(/referensi/i)
    expect(validateReturn("s", "credit", "", [line({ qty: 0 })])).toMatch(/baris 1/)
    expect(validateReturn("s", "credit", "", [line({ qty: 1.5 })])).toMatch(/baris 1/)
    expect(validateReturn("s", "credit", "", [line({ qty: 11 })])).toMatch(/melebihi stok/)
    expect(validateReturn("s", "credit", "", [line({ qty: 10 })])).toBeNull()
  })
  it("payload tidak memuat harga", () => {
    const p = toPayload("id1", "s", "refund", " PO-1 ", " rusak ", [line()])
    expect(p).toEqual({ id: "id1", supplier_id: "s", resolution: "refund", reference: "PO-1", note: "rusak", items: [{ product_id: "p1", qty: 2, reason: "damaged" }] })
  })
  it("kalimat penyelesaian", () => {
    const f = (n: number) => `Rp ${n}`
    expect(resolutionSentence("refund", 5, f)).toContain("mengembalikan uang")
    expect(resolutionSentence("credit", 5, f)).toContain("memotong tagihan")
    expect(resolutionSentence("replacement", 5, f)).toContain("menukar")
  })
})
