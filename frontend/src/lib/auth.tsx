import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react"

import { api, ApiError, OfflineError, setUnauthorizedHandler, tokenStore } from "@/lib/api"
import { saveCredential, verifyCredential } from "@/lib/localAuth"
import type { User } from "@/db/db"

const USER_KEY = "kg.user"

interface AuthState {
  user: User | null
  /** true bila masuk saat offline: data lokal bisa dipakai, tapi belum bisa sinkron. */
  needsOnlineLogin: boolean
  login: (username: string, secret: string) => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthState | null>(null)

function readUser(): User | null {
  try {
    const raw = localStorage.getItem(USER_KEY)
    return raw ? (JSON.parse(raw) as User) : null
  } catch {
    return null
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(readUser)
  const [hasToken, setHasToken] = useState(() => !!tokenStore.get())

  const logout = useCallback(() => {
    tokenStore.clear()
    localStorage.removeItem(USER_KEY)
    setHasToken(false)
    setUser(null)
  }, [])

  useEffect(() => {
    setUnauthorizedHandler(logout)
    return () => setUnauthorizedHandler(null)
  }, [logout])

  // Saat online, pastikan sesi masih sah (offline: lewati, aplikasi tetap bisa dipakai).
  useEffect(() => {
    if (!user || !hasToken || !navigator.onLine) return
    api<User>("/me").catch(() => {})
  }, [user, hasToken])

  const login = useCallback(async (rawUsername: string, secret: string) => {
    const username = rawUsername.trim().toLowerCase()
    try {
      const res = await api<{ token: string; user: User }>("/auth/login", {
        method: "POST",
        json: { username, password: secret },
      })
      tokenStore.set(res.token)
      localStorage.setItem(USER_KEY, JSON.stringify(res.user))
      await saveCredential(username, secret, res.user)
      setHasToken(true)
      setUser(res.user)
    } catch (e) {
      if (!(e instanceof OfflineError)) throw e // salah kata sandi, terkunci, dll.
      const local = await verifyCredential(username, secret)
      if (!local) {
        throw new ApiError(
          401,
          "Tidak ada internet dan akun ini belum pernah masuk di perangkat ini. Sambungkan internet untuk masuk pertama kali.",
        )
      }
      tokenStore.clear()
      localStorage.setItem(USER_KEY, JSON.stringify(local))
      setHasToken(false)
      setUser(local)
    }
  }, [])

  const value = useMemo(
    () => ({ user, needsOnlineLogin: !!user && !hasToken, login, logout }),
    [user, hasToken, login, logout],
  )
  return <AuthContext value={value}>{children}</AuthContext>
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error("useAuth harus di dalam AuthProvider")
  return ctx
}
