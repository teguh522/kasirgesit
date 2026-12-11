import { describe, expect, it } from "vitest"

import { ACTION_LABEL, actionLabel, activityQuery, EMPTY_FILTER, pageCount } from "@/lib/activity"

describe("activity", () => {
  it("query kosong untuk filter bawaan", () => expect(activityQuery(EMPTY_FILTER)).toBe(""))
  it("hanya mengirim filter yang diisi", () => {
    const q = activityQuery({ ...EMPTY_FILTER, action: "product.update", from: "2026-12-01", page: 3 })
    expect(q).toBe("action=product.update&from=2026-12-01&page=3")
  })
  it("label Indonesia, kunci tak dikenal apa adanya", () => {
    expect(actionLabel("return.create")).toBe("Retur")
    expect(actionLabel("lain.lagi")).toBe("lain.lagi")
    expect(Object.keys(ACTION_LABEL)).toHaveLength(18)
  })
  it("jumlah halaman minimal 1", () => {
    expect(pageCount({ total: 0, per_page: 50 })).toBe(1)
    expect(pageCount({ total: 101, per_page: 50 })).toBe(3)
  })
})
