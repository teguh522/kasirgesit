import { useEffect, useState, type FormEvent } from "react"
import { useLiveQuery } from "dexie-react-hooks"
import { CircleAlert } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { db } from "@/db/db"
import { api } from "@/lib/api"
import { useAuth } from "@/lib/auth"
import { getPaper, setPaper, type Paper } from "@/lib/settings"
import { cn } from "@/lib/utils"
import { useTheme, type Theme } from "@/hooks/useTheme"
import { readStoreProfile, useSync, type StoreProfile } from "@/sync/SyncProvider"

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
  const { user } = useAuth()
  const { online } = useSync()
  const isAdmin = user?.role === "admin"
  const canEditStore = isAdmin && online
  const store = useLiveQuery(readStoreProfile, [], undefined)
  const deviceCode = useLiveQuery(() => db.meta.get("device.code").then((r) => r?.value), [], undefined)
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
            <p className="num font-semibold">{deviceCode ?? "Dibuat saat transaksi pertama"}</p>
            <p className="text-xs text-muted-foreground">Menjadi awalan nomor struk agar tidak bentrok antar perangkat.</p>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
