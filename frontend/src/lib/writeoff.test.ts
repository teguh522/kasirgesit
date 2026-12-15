import { describe, expect, it } from "vitest"

import type { Product, QueuedWriteoff } from "@/db/db"
import { applyResults, effectiveQty, expiredSyncedIds, newReport, toPayload, validateReport } from "./writeoff"

const product = { id: "p1", barcode: "111", name: "Kopi", unit: "pcs", stock: 5 } as Product
const row = (o: Partial<QueuedWriteoff> = {}): QueuedWriteoff => ({ ...newReport("w1", product, 2, "damaged", " jatuh ", "u1", new Date("2026-12-16T01:00:00Z")), ...o })

describe("writeoff", () => {
  it("memvalidasi form lapor", () => {
    expect(validateReport(null, 1, "damaged", "")).toMatch(/produk/i)
    expect(validateReport(product, 0, "damaged", "")).toMatch(/jumlah/i)
    expect(validateReport(product, 1.5, "damaged", "")).toMatch(/jumlah/i)
    expect(validateReport(product, 10000, "damaged", "")).toMatch(/jumlah/i)
    expect(validateReport(product, 1, "", "")).toMatch(/alasan/i)
    expect(validateReport(product, 1, "expired", "x".repeat(201))).toMatch(/catatan/i)
    expect(validateReport(product, 9999, "other", "")).toBeNull()
  })
  it("laporan baru pending dan catatan dirapikan", () => {
    const r = row()
    expect(r.sync_status).toBe("pending")
    expect(r.note).toBe("jatuh")
    expect(toPayload(r)).toEqual({ id: "w1", product_id: "p1", qty: 2, reason: "damaged", note: "jatuh", reported_by: "u1", reported_at: "2026-12-16T01:00:00.000Z" })
  })
  it("menerapkan hasil server", () => {
    const now = new Date("2026-12-16T02:00:00Z")
    const out = applyResults([row({ id: "a" }), row({ id: "b" }), row({ id: "c" }), row({ id: "d" })], [
      { id: "a", status: "created", number: "WO-1" },
      { id: "b", status: "duplicate" },
      { id: "c", status: "rejected", error: "Produk dihapus." },
      { id: "d", status: "error" },
    ], now)
    expect(out.map((q) => q.sync_status)).toEqual(["synced", "synced", "failed", "pending"])
    expect(out[0].number).toBe("WO-1")
    expect(out[2].sync_error).toBe("Produk dihapus.")
  })
  it("membersihkan laporan terkirim lewat 7 hari", () => {
    const now = new Date("2026-12-16T00:00:00Z")
    const rows = [row({ id: "old", sync_status: "synced", synced_at: "2026-12-01T00:00:00Z" }), row({ id: "new", sync_status: "synced", synced_at: "2026-12-14T00:00:00Z" }), row({ id: "fail", sync_status: "failed" })]
    expect(expiredSyncedIds(rows, now)).toEqual(["old"])
  })
  it("jumlah efektif memakai jumlah disetujui", () => {
    expect(effectiveQty({ qty: 4, approved_qty: 3, status: "approved" })).toBe(3)
    expect(effectiveQty({ qty: 4, approved_qty: null, status: "pending" })).toBe(4)
  })
})
