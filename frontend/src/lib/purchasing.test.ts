import { describe, expect, it } from "vitest"

import type { Product } from "@/db/db"
import {
  actionsFor, lineFromProduct, outstanding, poTotal, receiveDefaults, receivePayload, searchProducts, toPayload, validateDraft,
  type DraftLine, type POItem,
} from "./purchasing"

const prod = (o: Partial<Product>): Product => ({ id: "p1", store_id: 1, barcode: "111", name: "Kopi Susu", category: "", unit: "pcs", cost_price: 12000, sell_price: 18000, stock: 0, min_stock: 0, active: true, updated_at: "", ...o })
const line = (o: Partial<DraftLine> = {}): DraftLine => ({ product_id: "p1", barcode: "111", name: "Kopi", unit: "pcs", qty: 2, unit_cost: 5000, ...o })
const item = (o: Partial<POItem> = {}): POItem => ({ id: "i1", product_id: "p1", barcode: "111", name: "Kopi", unit: "pcs", qty_ordered: 10, qty_received: 4, unit_cost: 5000, line_total: 50000, ...o })

describe("purchasing", () => {
  it("menghitung total PO", () => {
    expect(poTotal([line(), line({ qty: 3, unit_cost: 1000 })])).toBe(13000)
    expect(poTotal([])).toBe(0)
  })
  it("memvalidasi form PO dengan pesan Indonesia", () => {
    expect(validateDraft("", [line()])).toMatch(/supplier/)
    expect(validateDraft("s", [])).toMatch(/minimal satu barang/)
    expect(validateDraft("s", [line({ qty: 0 })])).toMatch(/baris 1/)
    expect(validateDraft("s", [line({ qty: 1.5 })])).toMatch(/bilangan bulat/)
    expect(validateDraft("s", [line(), line({ unit_cost: -1 })])).toMatch(/baris 2/)
    expect(validateDraft("s", [line()])).toBeNull()
  })
  it("membentuk payload tanpa field berlebih dan tanggal kosong menjadi null", () => {
    const p = toPayload("s1", "", "  catatan ", [line()])
    expect(p).toEqual({ supplier_id: "s1", expected_date: null, note: "catatan", items: [{ product_id: "p1", qty: 2, unit_cost: 5000 }] })
    expect(toPayload("s1", "2026-12-20", "", [line()]).expected_date).toBe("2026-12-20")
  })
  it("baris dari produk memakai harga beli produk", () => {
    expect(lineFromProduct(prod({}))).toMatchObject({ product_id: "p1", qty: 1, unit_cost: 12000 })
  })
  it("mencari produk: aktif, belum dipakai, dibatasi", () => {
    const list = [prod({ id: "a", name: "Kopi A" }), prod({ id: "b", name: "Kopi B", active: false }), prod({ id: "c", name: "Teh", barcode: "KOP9" }), prod({ id: "d", name: "Kopi D" })]
    expect(searchProducts(list, "kop", new Set()).map((p) => p.id)).toEqual(["a", "c", "d"])
    expect(searchProducts(list, "kop", new Set(["a"])).map((p) => p.id)).toEqual(["c", "d"])
    expect(searchProducts(list, "kop", new Set(), 1)).toHaveLength(1)
    expect(searchProducts(list, "  ", new Set())).toEqual([])
  })
  it("menghitung sisa dan jumlah awal penerimaan", () => {
    expect(outstanding(item())).toBe(6)
    expect(outstanding(item({ qty_received: 12 }))).toBe(0)
    expect(receiveDefaults([item(), item({ id: "i2", qty_received: 10 })])).toEqual({ i1: 6, i2: 0 })
  })
  it("memvalidasi penerimaan: hanya qty > 0, tidak melebihi sisa", () => {
    const items = [item(), item({ id: "i2", name: "Teh", qty_ordered: 3, qty_received: 0 })]
    expect(receivePayload(items, { i1: 6, i2: 0 })).toEqual({ lines: [{ item_id: "i1", qty: 6 }], error: null })
    expect(receivePayload(items, { i1: 7 }).error).toMatch(/melebihi sisa/)
    expect(receivePayload(items, { i1: 0, i2: 0 }).error).toMatch(/minimal pada satu baris/)
    expect(receivePayload(items, { i1: 1.5 }).error).toMatch(/bilangan bulat/)
  })
  it("aksi per status cocok dengan aturan server", () => {
    expect(actionsFor("draft")).toMatchObject({ edit: true, order: true, cancel: true, receive: false, print: false })
    expect(actionsFor("ordered")).toMatchObject({ receive: true, cancel: true, close: false, edit: false, print: true })
    expect(actionsFor("partial")).toMatchObject({ receive: true, close: true, cancel: false })
    expect(actionsFor("received")).toMatchObject({ receive: false, close: false, cancel: false, print: true })
    expect(actionsFor("cancelled")).toMatchObject({ receive: false, cancel: false })
  })
})
