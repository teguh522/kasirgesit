import { describe, expect, it } from "vitest"

import { ACTION_LABEL, actionLabel, activityQuery, EMPTY_FILTER, exportQuery, pageCount, retentionNote } from "@/lib/activity"

describe("activity", () => {
  it("query kosong untuk filter bawaan", () => expect(activityQuery(EMPTY_FILTER)).toBe(""))
  it("hanya mengirim filter yang diisi", () => {
    const q = activityQuery({ ...EMPTY_FILTER, action: "product.update", from: "2026-12-01", page: 3 })
    expect(q).toBe("action=product.update&from=2026-12-01&page=3")
  })
  it("label Indonesia, kunci tak dikenal apa adanya", () => {
    expect(actionLabel("return.create")).toBe("Retur")
    expect(actionLabel("lain.lagi")).toBe("lain.lagi")
    expect(actionLabel("sale.price_below")).toBe("Harga jual di bawah harga produk")
    expect(Object.keys(ACTION_LABEL)).toHaveLength(24)
  })
  it("jumlah halaman minimal 1", () => {
    expect(pageCount({ total: 0, per_page: 50 })).toBe(1)
    expect(pageCount({ total: 101, per_page: 50 })).toBe(3)
  })
  it("keterangan masa simpan", () => {
    expect(retentionNote(183)).toBe("Log disimpan 183 hari, sekitar 6 bulan; catatan yang lebih lama dihapus otomatis. Unduh CSV bila perlu arsip.")
    expect(retentionNote(30)).toContain("30 hari;")
    expect(retentionNote(0)).toBe("Log disimpan tanpa batas waktu.")
  })
  it("query unduhan tanpa halaman", () => {
    expect(exportQuery({ ...EMPTY_FILTER, action: "user.create", page: 4 })).toBe("action=user.create")
  })
})
