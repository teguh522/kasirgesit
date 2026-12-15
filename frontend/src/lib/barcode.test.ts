import { describe, expect, it } from "vitest"
import { ean13Check, generateBarcode } from "./barcode"

describe("barcode", () => {
  it("angka cek EAN-13", () => {
    expect(ean13Check("400638133393")).toBe(1)
  })
  it("membuat 13 digit berawalan 200 dengan angka cek benar dan unik", () => {
    const taken = new Set<string>()
    for (let i = 0; i < 200; i++) {
      const c = generateBarcode(taken)
      expect(c).toMatch(/^200\d{10}$/)
      expect(Number(c[12])).toBe(ean13Check(c.slice(0, 12)))
      expect(taken.has(c)).toBe(false)
      taken.add(c)
    }
  })
})
