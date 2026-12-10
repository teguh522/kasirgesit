import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom"

import { Toaster } from "@/components/ui/sonner"
import { AppShell } from "@/components/pos/AppShell"
import { AuthProvider, useAuth } from "@/lib/auth"
import { SyncProvider } from "@/sync/SyncProvider"
import { Cashier } from "@/pages/Cashier"
import { Login } from "@/pages/Login"
import { Products } from "@/pages/Products"
import { Reports } from "@/pages/Reports"
import { Settings } from "@/pages/Settings"

function Gate() {
  const { user } = useAuth()
  if (!user) return <Login />
  return (
    <SyncProvider>
      <Routes>
        <Route element={<AppShell />}>
          <Route index element={<Cashier />} />
          <Route path="produk" element={<Products />} />
          <Route path="laporan" element={user.role === "admin" ? <Reports /> : <Navigate to="/" replace />} />
          <Route path="pengaturan" element={<Settings />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      </Routes>
    </SyncProvider>
  )
}

export default function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <Gate />
      </BrowserRouter>
      <Toaster position="top-center" />
    </AuthProvider>
  )
}
