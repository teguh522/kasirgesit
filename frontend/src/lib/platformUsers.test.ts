import { describe, expect, it } from "vitest"

import type { TenantUser } from "./platformApi"
import { activeByRole, resetWarning, userRoleText } from "./platformUsers"

const u = (role: TenantUser["role"], active = true): TenantUser => ({ id: Math.random().toString(), username: "x", name: "X", role, active })

describe("platformUsers", () => {
  it("merinci pengguna aktif per peran dan mengabaikan yang nonaktif", () => {
    expect(activeByRole([u("owner"), u("admin"), u("admin"), u("cashier"), u("cashier", false)])).toBe("Pemilik 1, Admin 2, Kasir 1")
    expect(activeByRole([u("cashier"), u("cashier")])).toBe("Kasir 2")
    expect(activeByRole([u("admin", false)])).toBe("Belum ada pengguna aktif")
  })
  it("label peran", () => {
    expect(userRoleText("owner")).toBe("Pemilik")
    expect(userRoleText("cashier")).toBe("Kasir")
  })
  it("peringatan reset menyebut PIN untuk kasir dan sandi untuk lainnya", () => {
    expect(resetWarning({ name: "Sari", role: "cashier" })).toMatch(/^PIN lama Sari/)
    expect(resetWarning({ name: "Budi", role: "admin" })).toMatch(/^Sandi lama Budi/)
  })
})
