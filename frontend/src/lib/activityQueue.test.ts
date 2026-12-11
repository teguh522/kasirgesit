import { describe, expect, it } from "vitest"

import { reprintEvent, settledIds } from "@/lib/activityQueue"

describe("activityQueue", () => {
  it("membuat peristiwa cetak ulang", () => {
    const e = reprintEvent("HM01-20261212-0003", "u1", new Date("2026-12-12T07:03:00Z"), "id-1")
    expect(e).toEqual({
      id: "id-1", type: "receipt.reprint", at: "2026-12-12T07:03:00.000Z", user_id: "u1",
      receipt_no: "HM01-20261212-0003", created_at: "2026-12-12T07:03:00.000Z",
    })
  })
  it("id acak berbeda tiap peristiwa", () => {
    const now = new Date()
    expect(reprintEvent("A", "u", now).id).not.toBe(reprintEvent("A", "u", now).id)
  })
  it("hanya hasil final yang dihapus dari antrean", () => {
    expect(
      settledIds([
        { id: "a", status: "created" },
        { id: "b", status: "duplicate" },
        { id: "c", status: "rejected", error: "x" },
        { id: "d", status: "error" },
      ]),
    ).toEqual(["a", "b", "c"])
  })
})
