import type { Role } from "@/db/db"

/**
 * Katalog fitur. Kunci SAMA dengan backend (backend/internal/features). Fitur inti selalu aktif;
 * modul hanya aktif bila ada di daftar fitur tenant (dari login dan GET /me). Server tetap menolak
 * (403) modul yang mati; menyembunyikan menu hanya kenyamanan.
 */
export const CORE_FEATURES = ["pos.cashier", "catalog.products", "shift", "settings", "sync"] as const

export const FEATURE = {
  restock: "inventory.restock",
  import: "inventory.import",
  reportsSales: "reports.sales",
  reportsStock: "reports.stock",
  purchasing: "purchasing",
  opname: "inventory.opname",
  returns: "sales.returns",
  writeoff: "inventory.writeoff",
} as const

export function hasFeature(active: readonly string[], key: string): boolean {
  return (CORE_FEATURES as readonly string[]).includes(key) || active.includes(key)
}

/** owner mencakup semua hak admin. */
export function isAdminRole(role: Role | undefined): boolean {
  return role === "owner" || role === "admin"
}

export function roleLabel(role: Role | undefined): string {
  switch (role) {
    case "owner":
      return "Pemilik"
    case "admin":
      return "Admin"
    default:
      return "Kasir"
  }
}
