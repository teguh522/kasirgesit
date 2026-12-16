import { describe, expect, it } from "vitest"

import { validatePasswordChange as v } from "@/lib/password"

describe("validatePasswordChange", () => {
  it("menerima sandi sah", () => expect(v("admin", "lama-123", "baru-12345", "baru-12345")).toBeNull())
  it("admin minimal 8, kasir minimal 6", () => {
    expect(v("admin", "lama", "pendek", "pendek")).toMatch(/minimal 8/)
    expect(v("owner", "lama", "1234567", "1234567")).toMatch(/minimal 8/)
    expect(v("cashier", "123456", "12345", "12345")).toMatch(/PIN baru minimal 6/)
    expect(v("cashier", "123456", "567890", "567890")).toBeNull()
  })
  it("menolak sandi lama kosong, sama dengan lama, atau ulangan beda", () => {
    expect(v("admin", "", "baru-12345", "baru-12345")).toMatch(/Isi sandi saat ini/)
    expect(v("admin", "samasama1", "samasama1", "samasama1")).toMatch(/berbeda/)
    expect(v("admin", "lama-123", "baru-12345", "baru-12346")).toMatch(/tidak sama/)
  })
  it("menolak lebih dari 72 byte", () => expect(v("admin", "lama", "a".repeat(73), "a".repeat(73))).toMatch(/terlalu panjang/))
})
