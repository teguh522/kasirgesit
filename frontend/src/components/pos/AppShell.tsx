import { useEffect, useRef } from "react"
import { NavLink, Outlet, useLocation } from "react-router-dom"
import { useLiveQuery } from "dexie-react-hooks"
import { BarChart3, CalendarClock, CircleAlert, ClipboardCheck, Clock, LogOut, Moon, Package, PackageX, RefreshCw, Settings, ShoppingCart, Sun, Truck, Undo2 } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { LogoMark } from "@/components/pos/Logo"
import { ConnectionBadge } from "@/components/pos/StatusBadge"
import { db } from "@/db/db"
import { StoreSwitcher } from "@/components/pos/StoreSwitcher"
import { useAuth } from "@/lib/auth"
import { bannerInfo, todayLocal } from "@/lib/subscription"
import { FEATURE, roleLabel } from "@/lib/features"
import { useTheme } from "@/hooks/useTheme"
import { readStoreProfile, useSync } from "@/sync/SyncProvider"
import { cn } from "@/lib/utils"

type NavCtx = { isAdmin: boolean; has: (feature: string) => boolean }
type NavEntry = { to: string; label: string; icon: typeof Package; end?: boolean; show?: (c: NavCtx) => boolean }
const NAV: NavEntry[] = [
  { to: "/", label: "Kasir", icon: ShoppingCart, end: true },
  { to: "/produk", label: "Produk", icon: Package },
  { to: "/pembelian", label: "Pembelian", icon: Truck, show: (c) => c.isAdmin && c.has(FEATURE.purchasing) },
  { to: "/retur", label: "Retur", icon: Undo2, show: (c) => c.isAdmin && c.has(FEATURE.returns) },
  { to: "/rusak", label: "Rusak", icon: PackageX, show: (c) => c.isAdmin && c.has(FEATURE.writeoff) },
  { to: "/opname", label: "Opname", icon: ClipboardCheck, show: (c) => c.isAdmin && c.has(FEATURE.opname) },
  { to: "/laporan", label: "Laporan", icon: BarChart3, show: (c) => c.isAdmin && (c.has(FEATURE.reportsSales) || c.has(FEATURE.reportsStock)) },
  { to: "/pengaturan", label: "Pengaturan", icon: Settings },
]

function NavItem({ item, bottom }: { item: NavEntry; bottom?: boolean }) {
  return (
    <NavLink
      to={item.to}
      end={item.end}
      className={({ isActive }) =>
        cn(
          "flex flex-col items-center justify-center gap-1 rounded-md text-xs font-semibold transition-colors duration-150",
          bottom ? "min-h-touch min-w-[4.5rem] flex-1 shrink-0 px-2" : "min-h-16 w-full px-1",
          isActive ? "bg-accent text-accent-foreground" : "text-muted-foreground hover:bg-muted hover:text-foreground",
        )
      }
    >
      <item.icon className="size-5" strokeWidth={1.75} aria-hidden />
      {item.label}
    </NavLink>
  )
}

export function AppShell() {
  const { user, session, logout, needsOnlineLogin, isAdmin, has } = useAuth()
  const sub = bannerInfo(session?.subscription, todayLocal())
  const multiStore = (session?.stores.length ?? 0) > 1
  const { online, syncing, lastError, syncNow } = useSync()
  const [theme, setTheme] = useTheme()
  const nav = NAV.filter((i) => !i.show || i.show({ isAdmin, has }))
  const store = useLiveQuery(readStoreProfile, [], undefined)
  const { pathname } = useLocation()
  const bottomNav = useRef<HTMLElement>(null)
  // Menu bawah bisa digeser: bawa menu yang aktif ke tengah saat halaman berpindah.
  useEffect(() => {
    bottomNav.current?.querySelector('[aria-current="page"]')?.scrollIntoView({ inline: "center", block: "nearest" })
  }, [pathname])
  const pendingSales = useLiveQuery(() => db.sales.where("sync_status").equals("pending").count(), [], 0)
  const failedSales = useLiveQuery(async () => (await db.sales.where("sync_status").equals("failed").count()) + (await db.shifts.where("sync_status").equals("failed").count()), [], 0)

  return (
    <div className="min-h-dvh bg-background lg:pl-[88px]">
      <nav
        aria-label="Menu utama"
        className="fixed inset-y-0 left-0 z-30 hidden w-[88px] flex-col gap-2 border-r bg-card p-2 lg:flex"
      >
        <div className="grid h-14 place-items-center">
          <LogoMark className="size-10" />
        </div>
        {nav.map((i) => (
          <NavItem key={i.to} item={i} />
        ))}
      </nav>

      <header className="sticky top-0 z-20 flex flex-wrap items-center gap-x-3 gap-y-2 border-b bg-card px-4 py-3 lg:px-6">
        <div className="min-w-0 flex-1">
          <h1 className="truncate text-lg font-bold leading-6">{store?.name ?? "Kasirgesit"}</h1>
          <p className="truncate text-xs font-medium text-muted-foreground">
            {roleLabel(user?.role)}: {user?.name}
          </p>
        </div>
        {/* Dengan pemilih toko, di HP kontrol turun bersama ke baris kedua (satu baris penuh) agar nama toko tidak terpotong.
            Selain itu pembungkus ini tidak mengubah tata letak (contents). */}
        <div className={cn("contents", multiStore && "max-sm:flex max-sm:w-full max-sm:items-center max-sm:justify-between max-sm:gap-2")}>
          <StoreSwitcher />
          <ConnectionBadge online={online} />
          {pendingSales > 0 && (
            <Badge variant="info">
              <Clock /> {pendingSales} belum terkirim
            </Badge>
          )}
          {failedSales > 0 && (
            <Badge variant="danger">
              <CircleAlert /> {failedSales} gagal dikirim
            </Badge>
          )}
          <Button
            variant="secondary"
            size="icon"
            aria-label="Sinkronkan sekarang"
            title="Sinkronkan sekarang"
            disabled={!online || syncing || needsOnlineLogin}
            onClick={() => void syncNow()}
          >
            <RefreshCw className={cn(syncing && "animate-spin")} strokeWidth={1.75} />
          </Button>
          <Button
            variant="secondary"
            size="icon"
            aria-label={theme === "dark" ? "Pakai tema terang" : "Pakai tema gelap"}
            onClick={() => setTheme(theme === "dark" ? "light" : "dark")}
          >
            {theme === "dark" ? <Sun strokeWidth={1.75} /> : <Moon strokeWidth={1.75} />}
          </Button>
          <Button variant="secondary" aria-label="Keluar" className="max-sm:size-control max-sm:px-0" onClick={logout}>
            <LogOut strokeWidth={1.75} />
            <span className="max-sm:hidden">Keluar</span>
          </Button>
        </div>
      </header>

      {needsOnlineLogin && (
        <div role="status" className="border-b bg-warning-soft px-4 py-2 text-sm font-medium text-warning lg:px-6">
          Anda masuk tanpa internet, jadi data belum bisa disinkronkan. Keluar lalu masuk lagi saat internet tersedia.
        </div>
      )}
      {lastError && online && !needsOnlineLogin && (
        <div role="alert" className="border-b bg-accent px-4 py-2 text-sm font-medium text-destructive lg:px-6">
          Sinkronisasi gagal: {lastError}
        </div>
      )}

      {sub && (
        <div
          role="status"
          className={cn(
            "flex items-start gap-2 border-b px-4 py-2 text-sm font-medium lg:px-6",
            sub.tone === "warning" ? "bg-warning-soft text-warning" : "bg-accent text-destructive",
          )}
        >
          <CalendarClock className="mt-0.5 size-4 shrink-0" aria-hidden />
          <span>{sub.text}</span>
        </div>
      )}

      <main className="px-4 pb-24 pt-5 lg:px-6 lg:pb-8">
        <Outlet />
      </main>

      <nav
        ref={bottomNav}
        aria-label="Menu utama"
        className="fixed inset-x-0 bottom-0 z-30 flex gap-1 overflow-x-auto overscroll-x-contain border-t bg-card p-1 pb-[max(0.25rem,env(safe-area-inset-bottom))] [scrollbar-width:none] lg:hidden [&::-webkit-scrollbar]:hidden"
      >
        {nav.map((i) => (
          <NavItem key={i.to} item={i} bottom />
        ))}
      </nav>
    </div>
  )
}
