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
import type { Role } from "@/db/db"
import { api } from "@/lib/api"
import { useAuth } from "@/lib/auth"
import { roleLabel } from "@/lib/features"
import { cn } from "@/lib/utils"
import { useOnline } from "@/hooks/useOnline"
import type { OwnerStore } from "@/pages/Stores"

type OwnerUser = { id: string; username: string; name: string; role: Role; active: boolean; store_ids: number[] }

function UserDialog({ target, stores, onClose, onSaved }: { target: OwnerUser | null; stores: OwnerStore[]; onClose: () => void; onSaved: () => void }) {
  const isOwner = target?.role === "owner"
  const [form, setForm] = useState({ name: target?.name ?? "", username: target?.username ?? "", role: (target?.role ?? "cashier") as Role, password: "" })
  const [storeIds, setStoreIds] = useState<number[]>(target?.store_ids ?? [])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  function toggle(id: number) {
    setStoreIds((cur) => (cur.includes(id) ? cur.filter((x) => x !== id) : [...cur, id]))
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!form.name.trim() || !form.username.trim()) return setError("Nama lengkap dan nama pengguna wajib diisi.")
    if (!target && !form.password) return setError("Isi kata sandi (admin) atau PIN (kasir).")
    if (!isOwner && storeIds.length === 0) return setError("Pilih minimal satu toko yang boleh diakses pengguna ini.")
    setBusy(true)
    setError(null)
    try {
      const json: Record<string, unknown> = { name: form.name, username: form.username, role: form.role, password: form.password }
      if (!isOwner) json.store_ids = storeIds
      if (target) await api(`/users/${target.id}`, { method: "PUT", json: { ...json, active: target.active } })
      else await api("/users", { method: "POST", json })
      toast.success(target ? "Pengguna diperbarui." : "Pengguna ditambahkan.")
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
            <DialogTitle>{target ? "Ubah pengguna" : "Tambah pengguna"}</DialogTitle>
            <DialogDescription>Admin mengelola produk dan laporan. Kasir hanya berjualan.</DialogDescription>
          </DialogHeader>
          <div className="grid gap-1.5">
            <Label htmlFor="u-name">Nama lengkap</Label>
            <Input id="u-name" autoFocus value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="u-username">Nama pengguna</Label>
            <Input id="u-username" autoCapitalize="none" value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} />
          </div>
          {!isOwner && (
            <div role="group" aria-label="Peran" className="grid gap-1.5">
              <Label>Peran</Label>
              <div className="flex gap-2">
                {(["cashier", "admin"] as const).map((r) => (
                  <button
                    key={r}
                    type="button"
                    aria-pressed={form.role === r}
                    onClick={() => setForm({ ...form, role: r })}
                    className={cn(
                      "h-control rounded-md border px-4 text-[15px] font-semibold transition-colors duration-150",
                      form.role === r ? "border-primary-text bg-accent text-accent-foreground" : "border-input bg-card hover:bg-muted",
                    )}
                  >
                    {roleLabel(r)}
                  </button>
                ))}
              </div>
            </div>
          )}
          <div className="grid gap-1.5">
            <Label htmlFor="u-pass">{form.role === "cashier" ? "PIN (minimal 4 karakter)" : "Kata sandi (minimal 8 karakter)"}</Label>
            <Input id="u-pass" type="password" autoComplete="new-password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
            {target && <p className="text-xs text-muted-foreground">Kosongkan bila tidak ingin mengubahnya.</p>}
          </div>
          {isOwner ? (
            <p className="text-sm text-muted-foreground">Pemilik otomatis bisa mengakses semua toko.</p>
          ) : (
            <fieldset className="grid gap-2">
              <legend className="mb-1 text-sm font-medium">Toko yang boleh diakses</legend>
              {stores.map((s) => (
                <label key={s.id} className="flex min-h-10 items-center gap-3 rounded-md border px-3">
                  <input type="checkbox" className="size-4 accent-primary" checked={storeIds.includes(s.id)} onChange={() => toggle(s.id)} />
                  <span className="text-[15px]">{s.name}</span>
                  {!s.active && <Badge variant="warning" className="ml-auto"><CircleSlash aria-hidden /> Nonaktif</Badge>}
                </label>
              ))}
            </fieldset>
          )}
          {error && (
            <p role="alert" className="flex items-center gap-2 text-sm font-medium text-destructive">
              <CircleAlert className="size-4" aria-hidden /> {error}
            </p>
          )}
          <DialogFooter>
            <Button type="button" variant="secondary" onClick={onClose} disabled={busy}>Batal</Button>
            <Button type="submit" disabled={busy}>{busy ? "Menyimpan..." : "Simpan pengguna"}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}

/** Halaman owner: kelola pengguna tenant dan akses tokonya (api.md: /api/users). Hanya online. */
export function Users() {
  const { user: me } = useAuth()
  const online = useOnline()
  const [users, setUsers] = useState<OwnerUser[] | null>(null)
  const [stores, setStores] = useState<OwnerStore[]>([])
  const [error, setError] = useState<string | null>(null)
  const [editing, setEditing] = useState<OwnerUser | "new" | null>(null)
  const [toggling, setToggling] = useState<OwnerUser | null>(null)
  const [busy, setBusy] = useState(false)

  const load = useCallback(async () => {
    try {
      const [u, s] = await Promise.all([api<OwnerUser[]>("/users"), api<OwnerStore[]>("/stores")])
      setUsers(u)
      setStores(s)
      setError(null)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal memuat pengguna. Coba lagi.")
    }
  }, [])
  useEffect(() => {
    if (online) void load()
  }, [online, load])

  if (me?.role !== "owner") return <p className="py-10 text-center text-muted-foreground">Halaman ini hanya untuk pemilik usaha.</p>

  const storeName = (id: number) => stores.find((s) => s.id === id)?.name ?? `Toko ${id}`
  async function setActive(u: OwnerUser, active: boolean) {
    setBusy(true)
    try {
      await api(`/users/${u.id}`, { method: "PUT", json: { name: u.name, username: u.username, role: u.role, active } })
      toast.success(active ? "Pengguna diaktifkan." : "Pengguna dinonaktifkan.")
      await load()
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Gagal menyimpan. Coba lagi.")
    } finally {
      setToggling(null)
      setBusy(false)
    }
  }

  return (
    <div className="mx-auto grid max-w-2xl gap-5">
      <div className="flex flex-wrap items-center gap-3">
        <Link to="/pengaturan" aria-label="Kembali ke Pengaturan" className={buttonVariants({ variant: "ghost", size: "icon" })}>
          <ArrowLeft strokeWidth={1.75} />
        </Link>
        <h2 className="flex-1 text-2xl font-bold">Pengguna</h2>
        <Button disabled={!online || stores.length === 0} onClick={() => setEditing("new")}>
          <Plus strokeWidth={1.75} /> Tambah pengguna
        </Button>
      </div>
      {!online && (
        <p role="status" className="flex gap-2 rounded-md bg-warning-soft p-3 text-sm font-medium text-warning">
          <WifiOff className="mt-0.5 size-4 shrink-0" aria-hidden /> Tidak ada internet. Pengguna hanya bisa dikelola saat online.
        </p>
      )}
      {error && (
        <p role="alert" className="flex items-center gap-2 text-sm font-medium text-destructive">
          <CircleAlert className="size-4" aria-hidden /> {error}
        </p>
      )}
      <ul className="grid gap-3" aria-label="Daftar pengguna">
        {users?.map((u) => (
          <li key={u.id}>
            <Card className="shadow-card">
              <CardContent className="flex flex-wrap items-center gap-3">
                <div className="min-w-0 flex-1">
                  <p className="truncate font-semibold">{u.name} <span className="font-normal text-muted-foreground">({u.username})</span></p>
                  <p className="truncate text-sm text-muted-foreground">
                    {roleLabel(u.role)} · {u.role === "owner" ? "Semua toko" : u.store_ids.map(storeName).join(", ") || "Belum punya akses toko"}
                  </p>
                </div>
                {u.active ? (
                  <Badge variant="success"><CircleCheck aria-hidden /> Aktif</Badge>
                ) : (
                  <Badge variant="warning"><CircleSlash aria-hidden /> Nonaktif</Badge>
                )}
                <Button variant="secondary" disabled={!online} onClick={() => setEditing(u)}>
                  <Pencil strokeWidth={1.75} /> Ubah
                </Button>
                {u.active ? (
                  u.id !== me.id && (
                    <Button variant="destructive" disabled={!online} onClick={() => setToggling(u)}>
                      <Power strokeWidth={1.75} /> Nonaktifkan
                    </Button>
                  )
                ) : (
                  <Button variant="secondary" disabled={!online || busy} onClick={() => void setActive(u, true)}>
                    <Power strokeWidth={1.75} /> Aktifkan
                  </Button>
                )}
              </CardContent>
            </Card>
          </li>
        ))}
      </ul>
      {editing && (
        <UserDialog
          target={editing === "new" ? null : editing}
          stores={stores}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setEditing(null)
            void load()
          }}
        />
      )}
      <AlertDialog open={!!toggling} onOpenChange={(o) => !o && !busy && setToggling(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Nonaktifkan {toggling?.name}?</AlertDialogTitle>
            <AlertDialogDescription>
              Pengguna ini tidak bisa masuk lagi di perangkat mana pun. Riwayat transaksinya tetap tersimpan. Anda bisa mengaktifkannya kembali.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
            <Button variant="destructive" disabled={busy} onClick={() => toggling && void setActive(toggling, false)}>
              <Power strokeWidth={1.75} /> {busy ? "Menyimpan..." : "Nonaktifkan pengguna"}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
