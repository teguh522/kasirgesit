import { describe, expect, it } from "vitest"

import { ACTIVE_CART_MAX_AGE_MS, addToCart, buildSale, calcTotals, cashSuggestions, MAX_QTY, parseSavedCart, receiptNo, serializeCart, setQty, type CartLine } from "@/lib/cart"
import { applyPendingStock, pendingMap } from "@/db/stock"

const kopi = { id: "p1", barcode: "111", name: "Kopi", sell_price: 18000, cost_price: 12000 }
const roti = { id: "p2", barcode: "222", name: "Roti", sell_price: 16000, cost_price: 9000 }
const base = { id: "s1", receiptNo: "K7QM-20261210-0001", deviceCode: "K7QM", cashier: { id: "u1", name: "Sari" }, now: new Date("2026-12-10T02:30:00Z") }

describe("keranjang", () => {
  it("menambah produk baru dan menaikkan qty produk yang sama", () => {
    let l: CartLine[] = []
    l = addToCart(l, kopi)
    l = addToCart(l, kopi)
    l = addToCart(l, roti)
    expect(l).toHaveLength(2)
    expect(l[0].qty).toBe(2)
  })

  it("qty dibatasi MAX_QTY dan <= 0 menghapus baris", () => {
    let l = addToCart([], kopi, MAX_QTY)
    l = addToCart(l, kopi)
    expect(l[0].qty).toBe(MAX_QTY)
    expect(setQty(l, "p1", 0)).toEqual([])
    expect(setQty(l, "p1", -3)).toEqual([])
    expect(setQty(l, "p1", 2.9)[0].qty).toBe(2)
  })

  it("menghitung subtotal, diskon, dan total", () => {
    const l = addToCart(addToCart([], kopi, 2), roti)
    expect(calcTotals(l, 0)).toEqual({ subtotal: 52000, discount: 0, total: 52000 })
    expect(calcTotals(l, 2000)).toEqual({ subtotal: 52000, discount: 2000, total: 50000 })
  })

  it("diskon tidak boleh melebihi subtotal atau minus", () => {
    const l = addToCart([], roti)
    expect(calcTotals(l, 99999).total).toBe(0)
    expect(calcTotals(l, -500).discount).toBe(0)
    expect(calcTotals(l, Number.NaN).discount).toBe(0)
  })
})

describe("pembayaran", () => {
  const lines = addToCart(addToCart([], kopi, 2), roti) // 52.000

  it("tunai: kembalian = uang diterima - total", () => {
    const s = buildSale({ ...base, lines, discount: 2000, method: "cash", paid: 100000 })
    expect(s.total).toBe(50000)
    expect(s.paid).toBe(100000)
    expect(s.change).toBe(50000)
    expect(s.payments).toEqual([{ method: "cash", amount: 50000 }])
  })

  it("tunai kurang ditolak dengan pesan yang menyebut kekurangannya", () => {
    expect(() => buildSale({ ...base, lines, discount: 0, method: "cash", paid: 47000 })).toThrow("Uang diterima kurang Rp 5.000.")
  })

  it("QRIS/transfer: dibayar pas, tanpa kembalian, paid input diabaikan", () => {
    const s = buildSale({ ...base, lines, discount: 0, method: "qris", paid: 1 })
    expect(s.paid).toBe(52000)
    expect(s.change).toBe(0)
  })

  it("keranjang kosong ditolak", () => {
    expect(() => buildSale({ ...base, lines: [], discount: 0, method: "cash", paid: 0 })).toThrow("Keranjang masih kosong")
  })

  it("menyalin nama dan harga ke item, dan shift_id null", () => {
    const s = buildSale({ ...base, lines, discount: 0, method: "cash", paid: 52000 })
    expect(s.items[0]).toMatchObject({ name: "Kopi", qty: 2, unit_price: 18000, cost_price: 12000, line_total: 36000 })
    expect(s.shift_id).toBeNull()
    expect(s.sync_status).toBe("pending")
  })

  it("saran uang diterima: pas + pembulatan, unik, maks 4", () => {
    expect(cashSuggestions(3500)).toEqual([3500, 10000, 50000, 100000])
    expect(cashSuggestions(50000)).toEqual([50000, 100000])
    expect(cashSuggestions(150000)).toEqual([150000, 200000])
    expect(cashSuggestions(0)).toEqual([])
  })
})

describe("nomor struk", () => {
  it("format KODE-YYYYMMDD-0001", () => {
    expect(receiptNo("K7QM", new Date(2026, 11, 10, 9, 30), 1)).toBe("K7QM-20261210-0001")
    expect(receiptNo("K7QM", new Date(2026, 0, 5), 42)).toBe("K7QM-20260105-0042")
    expect(receiptNo("K7QM", new Date(2026, 0, 5), 12345)).toBe("K7QM-20260105-12345")
  })
})

describe("stok pending", () => {
  const s1 = buildSale({ ...base, lines: addToCart([], kopi, 3), discount: 0, method: "cash", paid: 54000 })
  const s2 = buildSale({ ...base, id: "s2", lines: addToCart(addToCart([], kopi, 2), roti), discount: 0, method: "qris", paid: 0 })

  it("menjumlahkan qty per produk dari semua transaksi pending", () => {
    const m = pendingMap([s1, s2])
    expect(m.get("p1")).toBe(5)
    expect(m.get("p2")).toBe(1)
  })

  it("stok dari server dikurangi pending, produk lain tidak berubah", () => {
    const out = applyPendingStock(
      [{ id: "p1", stock: 10 }, { id: "p2", stock: 4 }, { id: "p3", stock: 7 }],
      pendingMap([s1, s2]),
    )
    expect(out.map((p) => p.stock)).toEqual([5, 3, 7])
  })

  it("boleh minus dan tidak mengubah objek asli", () => {
    const src = [{ id: "p1", stock: 2 }]
    expect(applyPendingStock(src, pendingMap([s1]))[0].stock).toBe(-1)
    expect(src[0].stock).toBe(2)
  })

  it("tanpa pending mengembalikan data apa adanya", () => {
    const src = [{ id: "p1", stock: 2 }]
    expect(applyPendingStock(src, new Map())).toBe(src)
  })
})

describe("keranjang tersimpan", () => {
  const line = { product_id: "p1", barcode: "1", name: "Kopi", qty: 2, unit_price: 1000, cost_price: 600 }
  const now = new Date("2026-12-12T10:00:00Z")
  it("bolak-balik utuh", () => {
    expect(parseSavedCart(serializeCart([line], 500, now), now)).toEqual({ lines: [line], discount: 500 })
  })
  it("membuang kosong, rusak, kedaluwarsa, dan baris tak sah", () => {
    expect(parseSavedCart(undefined, now)).toBeNull()
    expect(parseSavedCart("bukan json", now)).toBeNull()
    expect(parseSavedCart(serializeCart([], 0, now), now)).toBeNull()
    const old = new Date(now.getTime() - ACTIVE_CART_MAX_AGE_MS - 1000)
    expect(parseSavedCart(serializeCart([line], 0, old), now)).toBeNull()
    expect(parseSavedCart(serializeCart([{ ...line, qty: 0 }], 0, now), now)).toBeNull()
    expect(parseSavedCart(serializeCart([{ ...line, unit_price: 1.5 }], 0, now), now)).toBeNull()
  })
})
