import type { TenantUser } from "@/lib/platformApi"

const ROLE_ORDER: TenantUser["role"][] = ["owner", "admin", "cashier"]
const ROLE_TEXT: Record<TenantUser["role"], string> = { owner: "Pemilik", admin: "Admin", cashier: "Kasir" }

export const userRoleText = (r: TenantUser["role"]) => ROLE_TEXT[r] ?? ROLE_TEXT.cashier

/** Rincian pengguna aktif per peran, mis. "Pemilik 1, Admin 2, Kasir 4". Peran tanpa pengguna aktif tidak ditampilkan. */
export function activeByRole(users: TenantUser[]): string {
  const parts = ROLE_ORDER.map((r) => ({ r, n: users.filter((u) => u.active && u.role === r).length })).filter((x) => x.n > 0)
  return parts.length === 0 ? "Belum ada pengguna aktif" : parts.map((x) => `${ROLE_TEXT[x.r]} ${x.n}`).join(", ")
}

/** Kalimat dampak untuk dialog konfirmasi reset sandi. */
export function resetWarning(u: Pick<TenantUser, "name" | "role">): string {
  const secret = u.role === "cashier" ? "PIN" : "sandi"
  return `${secret.charAt(0).toUpperCase()}${secret.slice(1)} lama ${u.name} tidak berlaku lagi dan semua sesinya di perangkat mana pun akan keluar. ${secret.charAt(0).toUpperCase()}${secret.slice(1)} sementara yang baru hanya ditampilkan sekali.`
}
