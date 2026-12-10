import { useCallback, useEffect, useState, type FormEvent } from "react"
import { Link } from "react-router-dom"
import { ArrowLeft, CircleAlert, CircleCheck, CircleSlash, Pencil, Plus, Power, WifiOff } from "lucide-react"
import { toast } from "sonner"

import {
  AlertDialog, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Badge } from "@/components/ui/badge"
import { Button, buttonVariants } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { api } from "@/lib/api"
import { useAuth } from "@/lib/auth"
import { useOnline } from "@/hooks/useOnline"

export type OwnerStore = { id: number; name: string; address: string; footer: string; active: boolean }

function StoreDialog({ store, onClose, onSaved }: { store: OwnerStore | null; onClose: () => void; onSaved: () => void }) {
  const [form, setForm] = useState({ name: store?.name ?? "", address: store?.address ?? "", footer: store?.footer ?? "" })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!form.name.trim()) return setError("Nama toko wajib diisi.")
    setBusy(true)
    setError(null)
    try {
      if (store) await api(`/stores/${store.id}`, { method: "PUT", json: { ...form, active: store.active } })
      else await api("/stores", { method: "POST", json: form })
      toast.success(store ? "Toko diperbarui." : "Toko ditambahkan.")
      onSaved()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan. Coba lagi.")
      setBusy(false)
    }
  }

  return (
    <Dialog open onOpenChange={(o) => !o && !busy && onClose()}>
      <DialogContent className="sm:max-w-md">
        <form onSubmit={submit} className="grid gap-4" noValidate>
          <DialogHeader>
            <DialogTitle>{store ? "Ubah toko" : "Tambah toko"}</DialogTitle>
            <DialogDescription>Nama dan alamat tampil di struk toko ini.</DialogDescription>
          </DialogHeader>
          <div className="grid gap-1.5">
            <Label htmlFor="st-name">Nama toko</Label>
            <Input id="st-name" autoFocus maxLength={100} value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="st-address">Alamat</Label>
            <Input id="st-address" maxLength={255} value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="st-footer">Catatan kaki struk</Label>
            <Input id="st-footer" maxLength={255} value={form.footer} onChange={(e) => setForm({ ...form, footer: e.target.value })} />
          </div>
          {error && (
            <p role="alert" className="flex items-center gap-2 text-sm font-medium text-destructive">
              <CircleAlert className="size-4" aria-hidden /> {error}
            </p>
          )}
          <DialogFooter>
            <Button type="button" variant="secondary" onClick={onClose} disabled={busy}>Batal</Button>
            <Button type="submit" disabled={busy}>{busy ? "Menyimpan..." : "Simpan toko"}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

/** Halaman owner: daftar, tambah, ubah, dan nonaktifkan toko (api.md: /api/stores). Hanya online. */
export function Stores() {
  const { user, refreshSession, session } = useAuth()
  const online = useOnline()
  const [stores, setStores] = useState<OwnerStore[] | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [editing, setEditing] = useState<OwnerStore | "new" | null>(null)
  const [toggling, setToggling] = useState<OwnerStore | null>(null)
  const [busy, setBusy] = useState(false)

  const load = useCallback(async () => {
    try {
      setStores(await api<OwnerStore[]>("/stores"))
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal memuat toko. Coba lagi.")
    }
  }, [])
  useEffect(() => {
    if (online) void load()
  }, [online, load])

  if (user?.role !== "owner") return <p className="py-10 text-center text-muted-foreground">Halaman ini hanya untuk pemilik usaha.</p>

  const activeCount = stores?.filter((s) => s.active).length ?? 0
  async function saved() {
    setEditing(null)
    await load()
    await refreshSession() // pemilih toko di header ikut diperbarui
  }
  async function setActive(s: OwnerStore, active: boolean) {
    setBusy(true)
    try {
      await api(`/stores/${s.id}`, { method: "PUT", json: { name: s.name, address: s.address, footer: s.footer, active } })
      toast.success(active ? "Toko diaktifkan." : "Toko dinonaktifkan.")
      setToggling(null)
      await load()
      await refreshSession()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Gagal menyimpan. Coba lagi.")
      setToggling(null)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="mx-auto grid max-w-2xl gap-5">
      <div className="flex flex-wrap items-center gap-3">
        <Link to="/pengaturan" aria-label="Kembali ke Pengaturan" className={buttonVariants({ variant: "ghost", size: "icon" })}>
          <ArrowLeft strokeWidth={1.75} />
        </Link>
        <h2 className="flex-1 text-2xl font-bold">Toko</h2>
        <Button disabled={!online} onClick={() => setEditing("new")}>
          <Plus strokeWidth={1.75} /> Tambah toko
        </Button>
      </div>
      {!online && (
        <p role="status" className="flex gap-2 rounded-md bg-warning-soft p-3 text-sm font-medium text-warning">
          <WifiOff className="mt-0.5 size-4 shrink-0" aria-hidden /> Tidak ada internet. Toko hanya bisa dikelola saat online.
        </p>
      )}
      {error && (
        <p role="alert" className="flex items-center gap-2 text-sm font-medium text-destructive">
          <CircleAlert className="size-4" aria-hidden /> {error}
        </p>
      )}
      {stores && <p className="text-sm text-muted-foreground">{activeCount} toko aktif dari {stores.length} toko. {session?.tenant.name}</p>}
      <ul className="grid gap-3" aria-label="Daftar toko">
        {stores?.map((s) => (
          <li key={s.id}>
            <Card className="shadow-card">
              <CardContent className="flex flex-wrap items-center gap-3">
                <div className="min-w-0 flex-1">
                  <p className="truncate font-semibold">{s.name}</p>
                  <p className="truncate text-sm text-muted-foreground">{s.address || "Alamat belum diisi"}</p>
                </div>
                {s.active ? (
                  <Badge variant="success"><CircleCheck aria-hidden /> Aktif</Badge>
                ) : (
                  <Badge variant="warning"><CircleSlash aria-hidden /> Nonaktif</Badge>
                )}
                <Button variant="secondary" disabled={!online} onClick={() => setEditing(s)}>
                  <Pencil strokeWidth={1.75} /> Ubah
                </Button>
                {s.active ? (
                  <Button variant="destructive" disabled={!online} onClick={() => setToggling(s)}>
                    <Power strokeWidth={1.75} /> Nonaktifkan
                  </Button>
                ) : (
                  <Button variant="secondary" disabled={!online || busy} onClick={() => void setActive(s, true)}>
                    <Power strokeWidth={1.75} /> Aktifkan
                  </Button>
                )}
              </CardContent>
            </Card>
          </li>
        ))}
      </ul>
      {editing && <StoreDialog store={editing === "new" ? null : editing} onClose={() => setEditing(null)} onSaved={() => void saved()} />}
      <AlertDialog open={!!toggling} onOpenChange={(o) => !o && !busy && setToggling(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Nonaktifkan {toggling?.name}?</AlertDialogTitle>
            <AlertDialogDescription>
              Kasir tidak bisa lagi memakai toko ini, dan transaksi yang belum terkirim dari toko ini akan ditolak server. Data tidak dihapus; Anda bisa mengaktifkannya kembali.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
            <Button variant="destructive" disabled={busy} onClick={() => toggling && void setActive(toggling, false)}>
              <Power strokeWidth={1.75} /> {busy ? "Menyimpan..." : "Nonaktifkan toko"}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
