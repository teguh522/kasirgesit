import { useState, type FormEvent } from "react"
import { CircleAlert, Save, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { ConfirmDialog } from "@/components/pos/ConfirmDialog"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import { api } from "@/lib/api"
import type { Supplier } from "@/lib/purchasing"

/** Tambah atau ubah supplier (admin, online). Kontrak: api.md, bagian Supplier. */
export function SupplierForm({ supplier, onClose, onSaved }: { supplier: Supplier | null; onClose: () => void; onSaved: () => void }) {
  const [form, setForm] = useState({
    name: supplier?.name ?? "", phone: supplier?.phone ?? "", address: supplier?.address ?? "", note: supplier?.note ?? "", active: supplier?.active ?? true,
  })
  const [busy, setBusy] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!form.name.trim()) return setError("Nama supplier wajib diisi.")
    setBusy(true)
    setError(null)
    try {
      if (supplier) await api(`/suppliers/${supplier.id}`, { method: "PUT", json: form })
      else await api("/suppliers", { method: "POST", json: form })
      toast.success(supplier ? "Supplier diperbarui." : "Supplier ditambahkan.")
      onSaved()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan supplier. Coba lagi.")
      setBusy(false)
    }
  }

  async function remove() {
    if (!supplier) return
    setBusy(true)
    setError(null)
    try {
      await api(`/suppliers/${supplier.id}`, { method: "DELETE" })
      toast.success("Supplier dihapus.")
      onSaved()
    } catch (err) {
      setConfirmDelete(false)
      setError(err instanceof Error ? err.message : "Gagal menghapus supplier. Coba lagi.")
      setBusy(false)
    }
  }

  return (
    <>
      <Dialog open onOpenChange={(o) => !o && !busy && onClose()}>
        <DialogContent className="sm:max-w-md">
          <form onSubmit={submit} className="grid gap-4" noValidate>
            <DialogHeader>
              <DialogTitle>{supplier ? "Ubah supplier" : "Tambah supplier"}</DialogTitle>
              <DialogDescription>Supplier dipilih saat membuat pesanan pembelian (PO).</DialogDescription>
            </DialogHeader>
            <div className="grid gap-1.5">
              <Label htmlFor="sp-name">Nama supplier</Label>
              <Input id="sp-name" autoFocus maxLength={100} value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
            </div>
            <div className="grid gap-1.5">
              <Label htmlFor="sp-phone">Telepon</Label>
              <Input id="sp-phone" inputMode="tel" maxLength={30} value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} />
            </div>
            <div className="grid gap-1.5">
              <Label htmlFor="sp-address">Alamat</Label>
              <Input id="sp-address" maxLength={255} value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} />
            </div>
            <div className="grid gap-1.5">
              <Label htmlFor="sp-note">Catatan</Label>
              <Input id="sp-note" maxLength={200} value={form.note} onChange={(e) => setForm({ ...form, note: e.target.value })} />
            </div>
            <div className="flex items-center justify-between gap-3 rounded-md border px-3 py-2">
              <Label htmlFor="sp-active" className="grid gap-0.5">
                Supplier aktif
                <span className="text-xs font-normal text-muted-foreground">Supplier nonaktif tidak bisa dipilih untuk PO baru.</span>
              </Label>
              <Switch id="sp-active" checked={form.active} onCheckedChange={(v) => setForm({ ...form, active: v })} />
            </div>
            {error && (
              <p role="alert" className="flex items-start gap-2 text-sm font-medium text-destructive">
                <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {error}
              </p>
            )}
            <DialogFooter className="sm:justify-between">
              {supplier ? (
                <Button type="button" variant="destructive" disabled={busy} onClick={() => setConfirmDelete(true)}>
                  <Trash2 strokeWidth={1.75} /> Hapus supplier
                </Button>
              ) : (
                <span />
              )}
              <div className="flex gap-2 max-sm:flex-col-reverse">
                <Button type="button" variant="secondary" onClick={onClose} disabled={busy}>
                  Batal
                </Button>
                <Button type="submit" disabled={busy}>
                  <Save strokeWidth={1.75} /> {busy ? "Menyimpan..." : "Simpan supplier"}
                </Button>
              </div>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>
      <ConfirmDialog
        open={confirmDelete}
        title="Hapus supplier?"
        description={`${supplier?.name ?? "Supplier"} tidak akan muncul lagi di daftar. PO lama tetap menyimpan namanya. Supplier yang masih punya PO terbuka tidak bisa dihapus.`}
        confirmLabel="Hapus supplier"
        icon={<Trash2 strokeWidth={1.75} />}
        busy={busy}
        onConfirm={() => void remove()}
        onCancel={() => setConfirmDelete(false)}
      />
    </>
  )
}
