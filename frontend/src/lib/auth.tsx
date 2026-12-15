import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react"

import { api, ApiError, OfflineError, setUnauthorizedHandler, tokenStore } from "@/lib/api"
import { saveCredential, updateCredentialSession, verifyCredential } from "@/lib/localAuth"
import { hasFeature, isAdminRole } from "@/lib/features"
import { openStoreDb, type SessionInfo, type StoreBrief, type User } from "@/db/db"

const USER_KEY = "kg.user"
const SESSION_KEY = "kg.session"
const TENANT_KEY = "kg.tenantCode"
const lastStoreKey = (code: string) => `kg.lastStore.${code}`

/** Bentuk jawaban login, switch-store, dan GET /me (token hanya ada pada dua yang pertama). */
interface SessionResponse extends SessionInfo {
  token?: string
  user: User
}

interface AuthState {
  user: User | null
  session: SessionInfo | null
  /** Nama database toko aktif; dipakai sebagai `key` agar antarmuka dipasang ulang saat toko berganti. */
  dbName: string | null
  activeStore: StoreBrief | null
  isAdmin: boolean
  /** true bila masuk saat offline: data lokal bisa dipakai, tapi belum bisa sinkron. */
  needsOnlineLogin: boolean
  login: (tenantCode: string, username: string, secret: string) => Promise<void>
  logout: () => void
  /** Pindah toko (online). Menerbitkan token baru dan membuka database toko tujuan. */
  switchStore: (storeId: number) => Promise<void>
  /** Segarkan toko dan fitur dari server (online, diam-diam gagal bila offline). */
  refreshSession: () => Promise<void>
  has: (feature: string) => boolean
}

const AuthContext = createContext<AuthState | null>(null)

function readJson<T>(key: string): T | null {
  try {
    const raw = localStorage.getItem(key)
    return raw ? (JSON.parse(raw) as T) : null
  } catch {
    return null
  }
}

function toSession(r: SessionResponse): SessionInfo {
  return { tenant: r.tenant, stores: r.stores, active_store_id: r.active_store_id, features: r.features, subscription: r.subscription }
}

/** Buka database toko aktif dan simpan sesi. Dipanggil setiap sesi berubah. */
function persist(user: User, session: SessionInfo): string {
  localStorage.setItem(USER_KEY, JSON.stringify(user))
  localStorage.setItem(SESSION_KEY, JSON.stringify(session))
  localStorage.setItem(TENANT_KEY, session.tenant.code)
  localStorage.setItem(lastStoreKey(session.tenant.code), String(session.active_store_id))
  return openStoreDb(session.tenant.code, session.active_store_id)
}

interface Restored {
  user: User | null
  session: SessionInfo | null
  dbName: string | null
}

function restore(): Restored {
  const user = readJson<User>(USER_KEY)
  const session = readJson<SessionInfo>(SESSION_KEY)
  // Sesi dari versi sebelum tahap 7 (tanpa tenant) tidak berlaku: harus masuk lagi dengan kode usaha.
  if (!user || !session?.tenant?.code || !session.active_store_id) return { user: null, session: null, dbName: null }
  return { user, session, dbName: openStoreDb(session.tenant.code, session.active_store_id) }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState<Restored>(restore)
  const [hasToken, setHasToken] = useState(() => !!tokenStore.get())
  const { user, session, dbName } = state

  const logout = useCallback(() => {
    tokenStore.clear()
    localStorage.removeItem(USER_KEY)
    localStorage.removeItem(SESSION_KEY)
    setHasToken(false)
    setState({ user: null, session: null, dbName: null })
  }, [])

  useEffect(() => {
    setUnauthorizedHandler(logout)
    return () => setUnauthorizedHandler(null)
  }, [logout])

  const commit = useCallback((u: User, s: SessionInfo) => {
    setState({ user: u, session: s, dbName: persist(u, s) })
  }, [])

  const login = useCallback(
    async (rawCode: string, rawUsername: string, secret: string) => {
      const code = rawCode.trim().toLowerCase()
      const username = rawUsername.trim().toLowerCase()
      try {
        const res = await api<SessionResponse>("/auth/login", {
          method: "POST",
          json: { tenant_code: code, username, password: secret },
        })
        tokenStore.set(res.token!)
        let session = toSession(res)
        // Kembali ke toko terakhir yang dipakai di perangkat ini (server selalu memilih toko pertama).
        const last = Number(localStorage.getItem(lastStoreKey(code)))
        if (last && last !== session.active_store_id && session.stores.some((s) => s.id === last)) {
          try {
            const sw = await api<SessionResponse>("/auth/switch-store", { method: "POST", json: { store_id: last } })
            tokenStore.set(sw.token!)
            session = toSession(sw)
          } catch {
            // tetap di toko pertama
          }
        }
        await saveCredential(code, username, secret, res.user, session)
        setHasToken(true)
        commit(res.user, session)
      } catch (e) {
        if (!(e instanceof OfflineError)) throw e // salah kata sandi, terkunci, ditangguhkan, dll.
        const local = await verifyCredential(code, username, secret)
        if (!local) {
          throw new ApiError(
            401,
            "Tidak ada internet dan akun ini belum pernah masuk di perangkat ini. Sambungkan internet untuk masuk pertama kali.",
          )
        }
        const last = Number(localStorage.getItem(lastStoreKey(code)))
        const session = { ...local.session }
        if (last && session.stores.some((s) => s.id === last)) session.active_store_id = last
        tokenStore.clear()
        setHasToken(false)
        commit(local.user, session)
      }
    },
    [commit],
  )

  const switchStore = useCallback(
    async (storeId: number) => {
      const res = await api<SessionResponse>("/auth/switch-store", { method: "POST", json: { store_id: storeId } })
      tokenStore.set(res.token!)
      const next = toSession(res)
      await updateCredentialSession(next.tenant.code, res.user.username, res.user, next)
      commit(res.user, next)
    },
    [commit],
  )

  const refreshSession = useCallback(async () => {
    if (!user || !session || !tokenStore.get() || !navigator.onLine) return
    try {
      const res = await api<SessionResponse>("/me")
      const next = toSession(res)
      if (JSON.stringify(next) === JSON.stringify(session) && JSON.stringify(res.user) === JSON.stringify(user)) return
      await updateCredentialSession(next.tenant.code, res.user.username, res.user, next)
      commit(res.user, next)
    } catch {
      // offline atau ditolak: pakai salinan lokal; 401 ditangani handler umum
    }
  }, [user, session, commit])

  // Saat online, pastikan sesi masih sah dan fitur/toko mutakhir (offline: lewati).
  useEffect(() => {
    if (!user || !hasToken || !navigator.onLine) return
    void refreshSession()
    // hanya saat sesi dimulai; sinkron berkala memanggil refreshSession sendiri
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user?.id, hasToken])

  const value = useMemo<AuthState>(() => {
    const features = session?.features ?? []
    return {
      user,
      session,
      dbName,
      activeStore: session?.stores.find((s) => s.id === session.active_store_id) ?? null,
      isAdmin: isAdminRole(user?.role),
      needsOnlineLogin: !!user && !hasToken,
      login,
      logout,
      switchStore,
      refreshSession,
      has: (f: string) => hasFeature(features, f),
    }
  }, [user, session, dbName, hasToken, login, logout, switchStore, refreshSession])
  return <AuthContext value={value}>{children}</AuthContext>
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error("useAuth harus di dalam AuthProvider")
  return ctx
}

/** Kode usaha terakhir yang dipakai di perangkat ini (untuk mengisi form login). */
export function lastTenantCode(): string {
  return localStorage.getItem(TENANT_KEY) ?? ""
}
