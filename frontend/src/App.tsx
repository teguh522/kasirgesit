import { BrowserRouter, Navigate, Route, Routes, useLocation } from "react-router-dom"

import { Toaster } from "@/components/ui/sonner"
import { AppShell } from "@/components/pos/AppShell"
import { AuthProvider, useAuth } from "@/lib/auth"
import { FEATURE } from "@/lib/features"
import { SyncProvider } from "@/sync/SyncProvider"
import { Cashier } from "@/pages/Cashier"
import { Login } from "@/pages/Login"
import { Products } from "@/pages/Products"
import { Purchasing } from "@/pages/Purchasing"
import { Reports } from "@/pages/Reports"
import { Activity } from "@/pages/Activity"
import { Returns } from "@/pages/Returns"
import { Settings } from "@/pages/Settings"
import { StockOpname } from "@/pages/StockOpname"
import { Stores } from "@/pages/Stores"
import { Users } from "@/pages/Users"
import { Writeoffs } from "@/pages/Writeoffs"
import { Platform } from "@/pages/Platform"

function Gate() {
  const { user, session, dbName, isAdmin, has } = useAuth()
  if (!user || !session || !dbName) return <Login />
  const canPurchase = isAdmin && has(FEATURE.purchasing)
  const canOpname = isAdmin && has(FEATURE.opname)
  const canReturn = isAdmin && has(FEATURE.returns)
  const canWriteoff = isAdmin && has(FEATURE.writeoff)
  const canReport = isAdmin && (has(FEATURE.reportsSales) || has(FEATURE.reportsStock))
  return (
    // key = nama database toko: ganti toko memasang ulang seluruh antarmuka agar semua kueri memakai database baru.
    <SyncProvider key={dbName}>
      <Routes>
        <Route element={<AppShell />}>
          <Route index element={<Cashier />} />
          <Route path="produk" element={<Products />} />
          <Route path="laporan" element={canReport ? <Reports /> : <Navigate to="/" replace />} />
          <Route path="pembelian" element={canPurchase ? <Purchasing /> : <Navigate to="/" replace />} />
          <Route path="opname" element={canOpname ? <StockOpname /> : <Navigate to="/" replace />} />
          <Route path="rusak" element={canWriteoff ? <Writeoffs /> : <Navigate to="/" replace />} />
          <Route path="retur" element={canReturn ? <Returns /> : <Navigate to="/" replace />} />
          <Route path="pengaturan" element={<Settings />} />
          <Route path="toko" element={<Stores />} />
          <Route path="pengguna" element={<Users />} />
          <Route path="aktivitas" element={<Activity />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
    </SyncProvider>
  )
}

/** Konsol platform (/platform) berdiri sendiri: tanpa sesi tenant, tanpa Dexie, hanya online. */
function Root() {
  const { pathname } = useLocation()
  if (pathname === "/platform" || pathname.startsWith("/platform/")) return <Platform />
  return (
    <AuthProvider>
      <Gate />
    </AuthProvider>
  )
}

export default function App() {
  return (
    <>
      <BrowserRouter>
        <Root />
      </BrowserRouter>
      <Toaster position="top-center" />
    </>
  )
}
