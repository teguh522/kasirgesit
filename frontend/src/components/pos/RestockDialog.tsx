import { useState, type FormEvent } from "react"
import { CircleAlert, PackagePlus } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { RupiahInput } from "@/components/pos/RupiahInput"
import type { Product } from "@/db/db"
import { api } from "@/lib/api"
import { formatRupiah } from "@/lib/format"

/** Barang masuk: tambah stok satu produk di server (admin, online). Lihat api.md. */
export function RestockDialog({ product, onClose, onDone }: { product: Product; onClose: () => void; onDone: () => void }) {
  const [qty, setQty] = useState("")
  const [cost, setCost] = useState(product.cost_price)
  const [note, setNote] = useState("")
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function submit(e: FormEvent) {
    e.preventDefault()
    const n = Number(qty)
    if (!/^\d+$/.test(qty) || n < 1) return setError("Isi jumlah masuk dengan bilangan bulat minimal 1.")
    setBusy(true)
    setError(null)
    try {
      const body: { qty: number; cost_price?: number; note?: string } = { qty: n }
      if (cost !== product.cost_price) body.cost_price = cost
      if (note.trim()) body.note = note.trim()
      const p = await api<Product>(`/products/${product.id}/restock`, { method: "POST", json: body })
      toast.success(`Stok ${product.name} bertambah ${n} (jadi ${p.stock}).`)
      onDone()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan barang masuk. Coba lagi.")
      setBusy(false)
    }
  }

  return (
    <Dialog open onOpenChange={(o) => !o && !busy && onClose()}>
      <DialogContent className="sm:max-w-md">
        <form onSubmit={submit} className="grid gap-4">
          <DialogHeader>
            <DialogTitle>Barang masuk</DialogTitle>
            <DialogDescription>
              {product.name} · stok sekarang <span className="num font-semibold">{product.stock}</span>
            </DialogDescription>
          </DialogHeader>
          <div className="grid gap-2">
            <Label htmlFor="restock-qty">Jumlah masuk</Label>
            <Input id="restock-qty" inputMode="numeric" autoFocus placeholder="0" value={qty} onChange={(e) => setQty(e.target.value.replace(/\D/g, ""))} className="num" />
          </div>
          <div className="grid gap-2">
            <Label htmlFor="restock-cost">Harga beli baru (opsional)</Label>
            <RupiahInput id="restock-cost" value={cost} onChange={setCost} />
            {cost !== product.cost_price && <p className="text-xs text-muted-foreground">Harga beli berubah dari {formatRupiah(product.cost_price)}.</p>}
          </div>
          <div className="grid gap-2">
            <Label htmlFor="restock-note">Catatan (opsional)</Label>
            <Input id="restock-note" maxLength={200} value={note} onChange={(e) => setNote(e.target.value)} />
          </div>
          {error && (
            <p role="alert" className="flex items-center gap-2 text-sm font-medium text-destructive">
              <CircleAlert className="size-4" aria-hidden /> {error}
            </p>
          )}
          <DialogFooter>
            <Button type="button" variant="secondary" onClick={onClose} disabled={busy}>
              Batal
            </Button>
            <Button type="submit" disabled={busy}>
              <PackagePlus strokeWidth={1.75} /> {busy ? "Menyimpan..." : "Simpan barang masuk"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
