import { useEffect, useState, type FormEvent } from "react"
import { useLiveQuery } from "dexie-react-hooks"
import { Link } from "react-router-dom"
import { CircleAlert, History, RefreshCw, RotateCcw, Store, Users } from "lucide-react"
import { toast } from "sonner"

import { Button, buttonVariants } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { ChangePasswordCard } from "@/components/pos/ChangePasswordCard"
import { db } from "@/db/db"
import { api } from "@/lib/api"
import { useAuth } from "@/lib/auth"
import { readDeviceCode } from "@/db/device"
import { getPaper, setPaper, type Paper } from "@/lib/settings"
import { cn } from "@/lib/utils"
import { useTheme, type Theme } from "@/hooks/useTheme"
import { readStoreProfile, useSync, type StoreProfile } from "@/sync/SyncProvider"
import { retryFailed } from "@/sync/sales"
import { retryFailedShifts } from "@/sync/shifts"
import { formatDateTime } from "@/lib/format"

function Choice<T extends string>({ label, value, options, onChange }: { label: string; value: T; options: { id: T; label: string }[]; onChange: (v: T) => void }) {
  return (
    <div role="group" aria-label={label} className="flex gap-2">
      {options.map((o) => (
        <button
          key={o.id}
          type="button"
          aria-pressed={value === o.id}
          onClick={() => onChange(o.id)}
          className={cn(
            "h-control rounded-md border px-4 text-[15px] font-semibold transition-colors duration-150",
            value === o.id ? "border-primary-text bg-accent text-accent-foreground" : "border-input bg-card hover:bg-muted",
          )}
        >
          {o.label}
        </button>
      ))}
    </div>
  )
}

export function Settings() {
  const { isAdmin, user } = useAuth()
  const { online, syncing, syncNow } = useSync()
  const canEditStore = isAdmin && online
  const store = useLiveQuery(readStoreProfile, [], undefined)
  const deviceCode = readDeviceCode()
  const pending = useLiveQuery(() => db.sales.where("sync_status").equals("pending").count(), [], 0)
  const failedShifts = useLiveQuery(() => db.shifts.where("sync_status").equals("failed").toArray(), [], [])
  const failed = useLiveQuery(() => db.sales.where("sync_status").equals("failed").toArray(), [], [])
  const [theme, setTheme] = useTheme()
  const [paper, setPaperState] = useState<Paper>(getPaper)

  const [form, setForm] = useState({ name: "", address: "", footer: "" })
  const [loaded, setLoaded] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  // Isi form sekali setelah profil toko tersedia dari cache lokal.
  useEffect(() => {
    if (store && !loaded) {
      setForm({ name: store.name, address: store.address, footer: store.footer })
      setLoaded(true)
    }
  }, [store, loaded])

  async function save(e: FormEvent) {
    e.preventDefault()
    setError(null)
    if (!form.name.trim()) return setError("Nama toko wajib diisi.")
    setBusy(true)
    try {
      const saved = await api<StoreProfile>("/store", { method: "PUT", json: form })
      await db.meta.put({ key: "store.profile", value: JSON.stringify(saved) })
      toast.success("Profil toko disimpan.")
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan. Coba lagi.")
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="mx-auto grid max-w-2xl gap-5">
      <h2 className="text-2xl font-bold">Pengaturan</h2>

      <Card className="shadow-card">
        <CardHeader>
          <CardTitle className="text-lg font-bold">Profil toko</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={save} className="grid gap-4" noValidate>
            {!isAdmin && <p className="text-sm text-muted-foreground">Hanya admin yang bisa mengubah profil toko.</p>}
            {isAdmin && !online && (
              <p role="status" className="rounded-md bg-warning-soft p-3 text-sm font-medium text-warning">
                Tidak ada internet. Profil toko hanya bisa diubah saat online.
              </p>
            )}
            <div className="grid gap-1.5">
              <Label htmlFor="s-name">Nama toko</Label>
              <Input id="s-name" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} disabled={!canEditStore} maxLength={100} />
            </div>
            <div className="grid gap-1.5">
              <Label htmlFor="s-address">Alamat (tampil di struk)</Label>
              <Input id="s-address" value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} disabled={!canEditStore} maxLength={255} />
            </div>
            <div className="grid gap-1.5">
              <Label htmlFor="s-footer">Catatan kaki struk</Label>
              <Input id="s-footer" value={form.footer} onChange={(e) => setForm({ ...form, footer: e.target.value })} disabled={!canEditStore} maxLength={255} placeholder="Terima kasih sudah berbelanja" />
            </div>
            {error && (
              <div role="alert" className="flex gap-2 rounded-md bg-accent p-3 text-sm font-medium text-destructive">
                <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
                <span>{error}</span>
              </div>
            )}
            {isAdmin && (
              <div>
                <Button type="submit" disabled={!canEditStore || busy}>
                  {busy ? "Menyimpan..." : "Simpan profil toko"}
                </Button>
              </div>
            )}
          </form>
        </CardContent>
      </Card>

      <ChangePasswordCard online={online} />

      {user?.role === "owner" && (
        <Card className="shadow-card">
          <CardHeader>
            <CardTitle className="text-lg font-bold">Kelola usaha</CardTitle>
          </CardHeader>
          <CardContent className="grid gap-3">
            <p className="text-sm text-muted-foreground">Tambah toko, atur siapa yang boleh memakainya, dan lihat log aktivitas. Butuh internet.</p>
            <div className="flex flex-wrap gap-2">
              <Link to="/toko" className={buttonVariants({ variant: "secondary" })}>
                <Store strokeWidth={1.75} /> Toko
              </Link>
              <Link to="/pengguna" className={buttonVariants({ variant: "secondary" })}>
                <Users strokeWidth={1.75} /> Pengguna
              </Link>
              <Link to="/aktivitas" className={buttonVariants({ variant: "secondary" })}>
                <History strokeWidth={1.75} /> Log aktivitas
              </Link>
            </div>
          </CardContent>
        </Card>
      )}

      <Card className="shadow-card">
        <CardHeader>
          <CardTitle className="text-lg font-bold">Sinkronisasi</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-4">
          <p className="text-[15px]">
            {pending === 0 && failed.length === 0 && failedShifts.length === 0
              ? "Semua transaksi sudah terkirim ke server."
              : `${pending} transaksi menunggu dikirim, ${failed.length + failedShifts.length} ditolak server.`}
          </p>
          {failedShifts.length > 0 && (
            <ul className="grid gap-2" aria-label="Shift gagal dikirim">
              {failedShifts.map((s) => (
                <li key={s.id} className="flex flex-wrap items-center gap-3 rounded-md border bg-accent p-3">
                  <CircleAlert className="size-5 shrink-0 text-destructive" strokeWidth={1.75} aria-hidden />
                  <div className="min-w-0 flex-1">
                    <p className="text-sm font-semibold">Shift {formatDateTime(s.opened_at)}</p>
                    <p className="text-sm text-muted-foreground">{s.sync_error}</p>
                  </div>
                  <Button
                    variant="secondary"
                    onClick={() => {
                      void retryFailedShifts([s.id]).then(() => syncNow())
                    }}
                  >
                    <RotateCcw strokeWidth={1.75} /> Coba kirim lagi
                  </Button>
                </li>
              ))}
            </ul>
          )}
          {failed.length > 0 && (
            <ul className="grid gap-2" aria-label="Transaksi gagal dikirim">
              {failed.map((s) => (
                <li key={s.id} className="flex flex-wrap items-center gap-3 rounded-md border bg-accent p-3">
                  <CircleAlert className="size-5 shrink-0 text-destructive" strokeWidth={1.75} aria-hidden />
                  <div className="min-w-0 flex-1">
                    <p className="num text-sm font-semibold">{s.receipt_no}</p>
                    <p className="text-sm text-muted-foreground">{s.sync_error}</p>
                  </div>
                  <Button
                    variant="secondary"
                    onClick={() => {
                      void retryFailed([s.id]).then(() => syncNow())
                    }}
                  >
                    <RotateCcw strokeWidth={1.75} /> Coba kirim lagi
                  </Button>
                </li>
              ))}
            </ul>
          )}
          <div>
            <Button variant="secondary" disabled={!online || syncing} onClick={() => void syncNow()}>
              <RefreshCw className={cn(syncing && "animate-spin")} strokeWidth={1.75} /> Kirim sekarang
            </Button>
            {!online && <p className="mt-2 text-xs text-muted-foreground">Tidak ada internet. Transaksi dikirim otomatis saat tersambung.</p>}
          </div>
        </CardContent>
      </Card>

      <Card className="shadow-card">
        <CardHeader>
          <CardTitle className="text-lg font-bold">Perangkat ini</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-5">
          <div className="grid gap-2">
            <Label>Lebar kertas struk</Label>
            <Choice
              label="Lebar kertas struk"
              value={paper}
              options={[{ id: "58", label: "58 mm" }, { id: "80", label: "80 mm" }]}
              onChange={(p) => {
                setPaper(p)
                setPaperState(p)
              }}
            />
          </div>
          <div className="grid gap-2">
            <Label>Tampilan</Label>
            <Choice<Theme>
              label="Tema"
              value={theme}
              options={[{ id: "light", label: "Terang" }, { id: "dark", label: "Gelap" }]}
              onChange={setTheme}
            />
          </div>
          <div className="grid gap-1">
            <Label>Kode perangkat</Label>
            <p className="num font-semibold">{deviceCode ?? "Dibuat saat shift atau transaksi pertama"}</p>
            <p className="text-xs text-muted-foreground">Menjadi awalan nomor struk agar tidak bentrok antar perangkat.</p>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
