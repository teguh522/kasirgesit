import { useState } from "react"
import { Check, Store as StoreIcon } from "lucide-react"
import { toast } from "sonner"

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { db, type StoreBrief } from "@/db/db"
import { useAuth } from "@/lib/auth"
import { cn } from "@/lib/utils"
import { useSync } from "@/sync/SyncProvider"

/** Transaksi dan shift di toko aktif yang belum terkirim ke server. */
async function countUnsent(): Promise<number> {
  return (await db.sales.where("sync_status").equals("pending").count()) + (await db.shifts.where("sync_status").equals("pending").count())
}

/**
 * Pemilih toko. Hanya tampil bila pengguna punya lebih dari satu toko, dan hanya bisa dipakai saat online
 * (berpindah butuh token baru dari server). Bila toko lama masih punya data belum terkirim, pengguna diberi pilihan.
 */
export function StoreSwitcher() {
  const { session, activeStore, switchStore, needsOnlineLogin } = useAuth()
  const { online, syncNow } = useSync()
  const [open, setOpen] = useState(false)
  const [target, setTarget] = useState<StoreBrief | null>(null)
  const [unsent, setUnsent] = useState(0)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  if (!session || session.stores.length < 2) return null
  const canSwitch = online && !needsOnlineLogin

  async function change(store: StoreBrief) {
    setBusy(true)
    setError(null)
    try {
      await switchStore(store.id)
      toast.success(`Sekarang di ${store.name}.`)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal berpindah toko. Coba lagi.")
      setBusy(false)
    }
  }

  async function choose(store: StoreBrief) {
    setOpen(false)
    if (store.id === session!.active_store_id) return
    const n = await countUnsent()
    if (n > 0) {
      setUnsent(n)
      setError(null)
      setTarget(store)
      return
    }
    await change(store)
  }

  async function sendFirst() {
    if (!target) return
    setBusy(true)
    setError(null)
    await syncNow()
    const n = await countUnsent()
    if (n > 0) {
      setUnsent(n)
      setError("Belum semuanya terkirim. Periksa sinkronisasi di Pengaturan, atau pilih Tetap pindah.")
      setBusy(false)
      return
    }
    await change(target)
  }

  return (
    <>
      <Popover open={open} onOpenChange={(o) => canSwitch && setOpen(o)}>
        <PopoverTrigger
          render={
            <Button
              variant="secondary"
              aria-label="Ganti toko"
              title={canSwitch ? "Ganti toko" : "Ganti toko butuh internet."}
              disabled={!canSwitch}
              className="max-sm:size-control max-sm:px-0"
            />
          }
        >
          <StoreIcon strokeWidth={1.75} />
          <span className="max-w-40 truncate max-sm:hidden">{activeStore?.name}</span>
        </PopoverTrigger>
        <PopoverContent align="end" className="w-64 p-1">
          <p className="px-2 py-1.5 text-xs font-semibold text-muted-foreground">Pilih toko</p>
          <ul>
            {session.stores.map((s) => {
              const active = s.id === session.active_store_id
              return (
                <li key={s.id}>
                  <button
                    type="button"
                    onClick={() => void choose(s)}
                    aria-current={active ? "true" : undefined}
                    className={cn(
                      "flex min-h-touch w-full items-center gap-2 rounded-md px-2 text-left text-[15px] hover:bg-muted",
                      active && "bg-accent font-semibold text-accent-foreground",
                    )}
                  >
                    <span className="min-w-0 flex-1">
                      <span className="block truncate">{s.name}</span>
                      {s.address && <span className="block truncate text-xs font-normal text-muted-foreground">{s.address}</span>}
                    </span>
                    {active && <Check className="size-4 shrink-0" aria-label="Toko aktif" />}
                  </button>
                </li>
              )
            })}
          </ul>
        </PopoverContent>
      </Popover>

      <AlertDialog open={!!target} onOpenChange={(o) => !o && !busy && setTarget(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Masih ada data belum terkirim</AlertDialogTitle>
            <AlertDialogDescription>
              Ada {unsent} transaksi atau shift di {activeStore?.name} yang belum terkirim ke server. Kirim dulu agar laporan toko itu lengkap. Bila
              Anda tetap pindah, data tetap aman di perangkat ini dan terkirim saat Anda kembali ke toko tersebut.
            </AlertDialogDescription>
          </AlertDialogHeader>
          {error && (
            <p role="alert" className="rounded-md bg-accent p-3 text-sm font-medium text-destructive">
              {error}
            </p>
          )}
          <AlertDialogFooter>
            <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
            <Button variant="secondary" disabled={busy} onClick={() => target && void change(target)}>
              Tetap pindah
            </Button>
            <Button disabled={busy} onClick={() => void sendFirst()}>
              {busy ? "Memproses..." : "Kirim dulu"}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}
