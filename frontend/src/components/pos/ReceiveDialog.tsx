import { useState, type FormEvent } from "react"
import { CircleAlert, PackageCheck } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { api } from "@/lib/api"
import { formatRupiah } from "@/lib/format"
import { outstanding, receiveDefaults, receivePayload, type PODetail } from "@/lib/purchasing"

/** Terima barang dari PO (sebagian atau penuh): menambah stok dan mengganti harga beli. Kontrak: api.md (/receive). */
export function ReceiveDialog({ po, onClose, onDone }: { po: PODetail; onClose: () => void; onDone: (po: PODetail) => void }) {
  const open = po.items.filter((i) => outstanding(i) > 0)
  const [qtys, setQtys] = useState<Record<string, number>>(() => receiveDefaults(po.items))
  const [note, setNote] = useState("")
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function submit(e: FormEvent) {
    e.preventDefault()
    const { lines, error: msg } = receivePayload(po.items, qtys)
    if (msg) return setError(msg)
    setBusy(true)
    setError(null)
    try {
      const body: { items: typeof lines; note?: string } = { items: lines }
      if (note.trim()) body.note = note.trim()
      const saved = await api<PODetail>(`/purchase-orders/${po.id}/receive`, { method: "POST", json: body })
      toast.success("Barang diterima. Stok diperbarui.")
      onDone(saved)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan penerimaan. Coba lagi.")
      setBusy(false)
    }
  }

  return (
    <Dialog open onOpenChange={(o) => !o && !busy && onClose()}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto sm:max-w-lg">
        <form onSubmit={submit} className="grid gap-4" noValidate>
          <DialogHeader>
            <DialogTitle>Terima barang</DialogTitle>
            <DialogDescription>{po.number} · {po.supplier_name}. Isi jumlah yang benar-benar datang; kurangi bila baru sebagian.</DialogDescription>
          </DialogHeader>
          <ul aria-label="Barang yang diterima" className="grid gap-3">
            {open.map((i) => (
              <li key={i.id} className="grid gap-1.5 rounded-md border p-3">
                <Label htmlFor={`rcv-${i.id}`} className="grid gap-0.5">
                  {i.name}
                  <span className="text-xs font-normal text-muted-foreground">
                    Sisa {outstanding(i)} {i.unit} dari {i.qty_ordered}. Harga beli produk menjadi {formatRupiah(i.unit_cost)}.
                  </span>
                </Label>
                <Input
                  id={`rcv-${i.id}`}
                  inputMode="numeric"
                  className="num"
                  value={String(qtys[i.id] ?? 0)}
                  onChange={(e) => setQtys({ ...qtys, [i.id]: Number(e.target.value.replace(/\D/g, "")) })}
                />
              </li>
            ))}
          </ul>
          <div className="grid gap-1.5">
            <Label htmlFor="rcv-note">Catatan (opsional)</Label>
            <Input id="rcv-note" maxLength={200} value={note} onChange={(e) => setNote(e.target.value)} placeholder="Mis. nomor surat jalan" />
          </div>
          {error && (
            <p role="alert" className="flex items-start gap-2 text-sm font-medium text-destructive">
              <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {error}
            </p>
          )}
          <DialogFooter>
            <Button type="button" variant="secondary" onClick={onClose} disabled={busy}>Batal</Button>
            <Button type="submit" disabled={busy}>
              <PackageCheck strokeWidth={1.75} /> {busy ? "Menyimpan..." : "Terima barang"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
