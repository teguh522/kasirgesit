import { ApiError, OfflineError } from "@/lib/api"

const KEY = "kg.platformToken"

export const platformToken = {
  get: () => localStorage.getItem(KEY),
  set: (t: string) => localStorage.setItem(KEY, t),
  clear: () => localStorage.removeItem(KEY),
}

/** Panggilan ke /api/platform/*. Token terpisah dari token tenant (kg.token). 401 selain login = sesi habis. */
export async function platformApi<T>(path: string, init: { method?: string; json?: unknown; onExpired?: () => void } = {}): Promise<T> {
  const headers = new Headers()
  const token = platformToken.get()
  if (token) headers.set("Authorization", `Bearer ${token}`)
  if (init.json !== undefined) headers.set("Content-Type", "application/json")
  let res: Response
  try {
    res = await fetch(`/api/platform${path}`, { method: init.method, headers, body: init.json === undefined ? undefined : JSON.stringify(init.json) })
  } catch {
    throw new OfflineError()
  }
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    if (res.status === 401 && token && path !== "/auth/login") init.onExpired?.()
    throw new ApiError(res.status, data?.error ?? "Terjadi gangguan. Coba lagi sebentar.")
  }
  return data as T
}

export interface PlatformFeature {
  key: string
  label: string
  description: string
  group: string
  core: boolean
}

export interface TenantRow {
  id: number
  code: string
  name: string
  business_type: string
  status: "active" | "suspended"
  max_stores: number
  max_users: number
  store_count: number
  user_count: number
  /** Pengguna aktif: angka yang dibandingkan dengan max_users (tahap 23). */
  active_user_count: number
  /** Langganan (tahap 24): tanggal YYYY-MM-DD; kosong = tanpa batas. Status dihitung server. */
  plan: "" | "monthly" | "yearly"
  subscription_start: string
  subscription_end: string
  subscription_state: "none" | "active" | "expiring" | "grace" | "expired"
  days_left: number | null
}

export interface TenantUser {
  id: string
  username: string
  name: string
  role: "owner" | "admin" | "cashier"
  active: boolean
}

export interface TenantDetail extends TenantRow {
  stores: { id: number; name: string; active: boolean }[]
  features: string[]
  users: TenantUser[]
}

/** Balasan reset sandi: sandi sementara hanya muncul sekali. */
export interface ResetResult {
  username: string
  name: string
  role: TenantUser["role"]
  password: string
}

/** 0 = tanpa batas. */
export function limitText(used: number, max: number): string {
  return max === 0 ? `${used} (tanpa batas)` : `${used} dari ${max}`
}
