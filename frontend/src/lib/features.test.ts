import { describe, expect, it } from "vitest"

import { CORE_FEATURES, FEATURE, hasFeature, isAdminRole, roleLabel } from "@/lib/features"
import { credentialKey } from "@/lib/localAuth"
import { storeDbName } from "@/db/db"

describe("hasFeature", () => {
  it("fitur inti selalu aktif walau daftar kosong", () => {
    for (const k of CORE_FEATURES) expect(hasFeature([], k)).toBe(true)
  })

  it("modul hanya aktif bila ada di daftar tenant", () => {
    const active = [FEATURE.reportsStock]
    expect(hasFeature(active, FEATURE.reportsStock)).toBe(true)
    expect(hasFeature(active, FEATURE.reportsSales)).toBe(false)
    expect(hasFeature(active, FEATURE.restock)).toBe(false)
  })

  it("kunci tak dikenal dianggap mati", () => {
    expect(hasFeature(["inventory.restock"], "restaurant.tables")).toBe(false)
  })

  it("kunci sama dengan katalog backend", () => {
    expect(FEATURE).toEqual({
      restock: "inventory.restock",
      import: "inventory.import",
      reportsSales: "reports.sales",
      reportsStock: "reports.stock",
      purchasing: "purchasing",
      opname: "inventory.opname",
      returns: "sales.returns",
      writeoff: "inventory.writeoff",
    })
  })
})

describe("peran", () => {
  it("owner dan admin dianggap admin, kasir bukan", () => {
    expect(isAdminRole("owner")).toBe(true)
    expect(isAdminRole("admin")).toBe(true)
    expect(isAdminRole("cashier")).toBe(false)
    expect(isAdminRole(undefined)).toBe(false)
  })

  it("label peran", () => {
    expect(roleLabel("owner")).toBe("Pemilik")
    expect(roleLabel("admin")).toBe("Admin")
    expect(roleLabel("cashier")).toBe("Kasir")
  })
})

describe("kunci data lokal", () => {
  it("kredensial berkunci kode usaha + username, tak peka huruf besar dan spasi", () => {
    expect(credentialKey(" HasnaMart ", " Sari ")).toBe("hasnamart|sari")
    // username sama di usaha berbeda tidak boleh bertabrakan
    expect(credentialKey("usaha-a", "sari")).not.toBe(credentialKey("usaha-b", "sari"))
  })

  it("nama database dipisah per usaha dan toko", () => {
    expect(storeDbName("hasnamart", 1)).toBe("kasirgesit-hasnamart-1")
    expect(storeDbName("hasnamart", 2)).not.toBe(storeDbName("hasnamart", 1))
    expect(storeDbName("usaha-b", 1)).not.toBe(storeDbName("hasnamart", 1))
  })
})
