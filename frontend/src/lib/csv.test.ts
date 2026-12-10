import { describe, expect, it } from "vitest"

import { CSV_TEMPLATE, parseCsv, parseMoney, parseProductCsv } from "@/lib/csv"

describe("parseCsv", () => {
  it("koma, kutip ganda, kutip di dalam kutip, dan baris baru di dalam kutip", () => {
    const t = parseCsv('a,b,c\r\n1,"x, y","dia bilang ""hai"""\r\n"baris\nbaru",2,3\r\n')
    expect(t).toEqual([["a", "b", "c"], ["1", "x, y", 'dia bilang "hai"'], ["baris\nbaru", "2", "3"]])
  })
  it("mendeteksi titik koma (Excel Indonesia) dan membuang BOM", () => {
    expect(parseCsv("﻿a;b\n1;2")).toEqual([["a", "b"], ["1", "2"]])
  })
  it("baris kosong dilewati", () => {
    expect(parseCsv("a,b\n\n,\n1,2\n")).toEqual([["a", "b"], ["1", "2"]])
  })
})

describe("parseMoney", () => {
  it("menerima rupiah bulat", () => {
    expect(parseMoney("18000")).toBe(18000)
    expect(parseMoney("18.000")).toBe(18000)
    expect(parseMoney("Rp 1.250.000")).toBe(1250000)
    expect(parseMoney("")).toBe(0)
  })
  it("menolak desimal dan teks, tidak membulatkan diam-diam", () => {
    expect(parseMoney("18000,50")).toBeNull()
    expect(parseMoney("18.5")).toBeNull()
    expect(parseMoney("1.2345")).toBeNull()
    expect(parseMoney("-5")).toBeNull()
    expect(parseMoney("abc")).toBeNull()
  })
})

describe("parseProductCsv", () => {
  it("contoh CSV valid", () => {
    const r = parseProductCsv(CSV_TEMPLATE)
    expect(r.fatal).toBeUndefined()
    expect(r.errors).toEqual([])
    expect(r.rows).toHaveLength(2)
    expect(r.rows[0]).toEqual({ barcode: "8991234500011", name: "Indomie Goreng", category: "Makanan", unit: "pcs", cost_price: 3000, sell_price: 3500, stock: 40, min_stock: 5 })
  })
  it("alias Inggris, urutan kolom bebas, kolom opsional kosong", () => {
    const r = parseProductCsv("sell_price;Name;BARCODE\n5.000;Wafer;777")
    expect(r.rows).toEqual([{ barcode: "777", name: "Wafer", category: "", unit: "pcs", cost_price: 0, sell_price: 5000, stock: 0, min_stock: 0 }])
  })
  it("kolom wajib hilang = fatal dengan nama kolom", () => {
    expect(parseProductCsv("barcode,nama\n1,x").fatal).toContain("harga_jual")
  })
  it("berkas kosong, hanya judul, dan terlalu besar", () => {
    expect(parseProductCsv("").fatal).toBeTruthy()
    expect(parseProductCsv("barcode,nama,harga_jual").fatal).toContain("hanya berisi judul")
    const big = "barcode,nama,harga_jual\n" + Array.from({ length: 1001 }, (_, i) => `${i},p${i},1`).join("\n")
    expect(parseProductCsv(big).fatal).toContain("maksimal 1000")
  })
  it("galat per baris dengan nomor baris data", () => {
    const r = parseProductCsv(
      ["barcode,nama,harga_jual,stok", "1,A,1000,5", ",B,1000,5", "3,C,10,50x", "1,D,1000,1", "5,,1000,1", "6,E,12,5,", "8.99E+12,F,1,1", "9,G,1000,-2"].join("\n"),
    )
    expect(r.rows.map((x) => x.barcode)).toEqual(["1", "6"])
    const m = Object.fromEntries(r.errors.map((e) => [e.row, e.error]))
    expect(m[2]).toContain("Barcode kosong")
    expect(m[3]).toContain("stok")
    expect(m[4]).toContain("baris 1")
    expect(m[5]).toContain("Nama")
    expect(m[7]).toContain("notasi ilmiah")
    expect(m[8]).toContain("stok")
  })
  it("harga desimal ditolak dengan pesan", () => {
    const r = parseProductCsv("barcode,nama,harga_jual\n1,A,18000.50")
    expect(r.rows).toHaveLength(0)
    expect(r.errors[0].error).toContain("harga_jual")
  })
})
