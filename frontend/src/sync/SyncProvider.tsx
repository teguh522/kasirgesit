import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react"

import { api } from "@/lib/api"
import { useAuth } from "@/lib/auth"
import { useOnline } from "@/hooks/useOnline"
import { db } from "@/db/db"
import { pullProducts } from "@/sync/products"
import { pushActivity } from "@/sync/activity"
import { pushWriteoffs } from "@/sync/writeoffs"
import { pushSales } from "@/sync/sales"
import { pushShifts } from "@/sync/shifts"

export interface StoreProfile {
  id: number
  name: string
  address: string
  footer: string
}

interface SyncState {
  online: boolean
  syncing: boolean
  lastError: string | null
  syncNow: () => Promise<void>
}

const SyncContext = createContext<SyncState | null>(null)
const STORE_KEY = "store.profile"
const INTERVAL_MS = 60_000

export function SyncProvider({ children }: { children: ReactNode }) {
  const online = useOnline()
  const { user, needsOnlineLogin, refreshSession } = useAuth()
  const [syncing, setSyncing] = useState(false)
  const [lastError, setLastError] = useState<string | null>(null)
  const running = useRef(false)

  const canSync = online && !!user && !needsOnlineLogin

  const syncNow = useCallback(async () => {
    if (!canSync || running.current) return
    running.current = true
    setSyncing(true)
    try {
      // Urutan wajib: kirim shift -> kirim transaksi -> tandai terkirim -> tarik produk (stok server sudah memuat penjualan itu).
      await refreshSession() // toko dan fitur mutakhir (diam-diam gagal bila ditolak/offline)
      await pushShifts() // shift lebih dulu: server menolak transaksi dengan shift yang belum dikenal
      await pushSales()
      const store = await api<StoreProfile>("/store")
      await db.meta.put({ key: STORE_KEY, value: JSON.stringify(store) })
      await pullProducts()
      // Log aktivitas paling akhir: kegagalannya tidak boleh menggagalkan sinkron transaksi di atas.
      await pushActivity().catch(() => {})
      await pushWriteoffs().catch(() => {})
      setLastError(null)
    } catch (e) {
      setLastError(e instanceof Error ? e.message : "Sinkronisasi gagal.")
    } finally {
      running.current = false
      setSyncing(false)
    }
  }, [canSync, refreshSession])

  useEffect(() => {
    if (!canSync) return
    void syncNow()
    const t = setInterval(() => void syncNow(), INTERVAL_MS)
    return () => clearInterval(t)
  }, [canSync, syncNow])

  const value = useMemo(() => ({ online, syncing, lastError, syncNow }), [online, syncing, lastError, syncNow])
  return <SyncContext value={value}>{children}</SyncContext>
}

export function useSync(): SyncState {
  const ctx = useContext(SyncContext)
  if (!ctx) throw new Error("useSync harus di dalam SyncProvider")
  return ctx
}

export async function readStoreProfile(): Promise<StoreProfile | null> {
  const row = await db.meta.get(STORE_KEY)
  return row ? (JSON.parse(row.value) as StoreProfile) : null
}
