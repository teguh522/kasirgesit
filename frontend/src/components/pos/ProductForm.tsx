import { useState, type FormEvent } from "react"
import { CircleAlert, Wand2 } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { api } from "@/lib/api"
import { generateBarcode } from "@/lib/barcode"
import { db, type Product } from "@/db/db"
import { loadPendingMap } from "@/db/sales"
import { applyPendingStock } from "@/db/stock"
import { RupiahInput } from "@/components/pos/RupiahInput"

interface Props {
  /** null = tambah produk baru. */
  product: Product | null
  categories: string[]
  onClose: () => void
  onSaved: (p: Product) => void
}

type Form = {
  barcode: string
  name: string
  category: string
  unit: string
  cost_price: number
  sell_price: number
  stock: string
  min_stock: string
}

function RupiahField({ id, label, value, onChange }: { id: string; label: string; value: number; onChange: (n: number) => void }) {
  return (
    <div className="grid gap-1.5">
      <Label htmlFor={id}>{label}</Label>
      <RupiahInput id={id} value={value} onChange={onChange} />
    </div>
  )
}

export function ProductForm({ product, categories, onClose, onSaved }: Props) {
  const [f, setF] = useState<Form>({
    barcode: product?.barcode ?? "",
    name: product?.name ?? "",
    category: product?.category ?? "",
    unit: product?.unit ?? "pcs",
    cost_price: product?.cost_price ?? 0,
    sell_price: product?.sell_price ?? 0,
    stock: String(product?.stock ?? 0),
    min_stock: String(product?.min_stock ?? 0),
  })
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const set = <K extends keyof Form>(k: K, v: Form[K]) => setF((p) => ({ ...p, [k]: v }))

  async function autoBarcode() {
    const all = await db.products.toArray()
    set("barcode", generateBarcode(new Set(all.map((p) => p.barcode))))
  }

  async function submit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    if (!f.barcode.trim()) return setError("Barcode wajib diisi. Pindai barcode atau ketik kodenya.")
    if (!f.name.trim()) return setError("Nama produk wajib diisi.")
    if (f.sell_price <= 0) return setError("Harga jual harus lebih dari Rp 0.")
    const stock = Number.parseInt(f.stock || "0", 10)
    const minStock = Number.parseInt(f.min_stock || "0", 10)
    if (Number.isNaN(stock) || Number.isNaN(minStock) || minStock < 0) return setError("Stok harus berupa angka bulat.")

    setBusy(true)
    try {
      const body = { ...f, stock, min_stock: minStock, active: product?.active ?? true }
      const saved = product
        ? await api<Product>(`/products/${product.id}`, { method: "PUT", json: body })
        : await api<Product>("/products", { method: "POST", json: body })
      await db.products.put(applyPendingStock([saved], await loadPendingMap())[0])
      onSaved(saved)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan. Coba lagi.")
    } finally {
      setBusy(false)
    }
  }

  return (
    <Dialog open onOpenChange={(open) => !open && !busy && onClose()}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{product ? "Ubah produk" : "Tambah produk"}</DialogTitle>
          <DialogDescription>Harga dalam rupiah. Barcode harus unik.</DialogDescription>
        </DialogHeader>
        <form onSubmit={submit} className="grid gap-4" noValidate>
          <div className="grid gap-1.5">
            <Label htmlFor="p-barcode">Barcode</Label>
            <div className="flex gap-2">
              <Input id="p-barcode" className="min-w-0 flex-1" value={f.barcode} onChange={(e) => set("barcode", e.target.value)} autoFocus inputMode="numeric" />
              <Button type="button" variant="secondary" onClick={() => void autoBarcode()}>
                <Wand2 strokeWidth={1.75} /> Buat otomatis
              </Button>
            </div>
            <p className="text-xs text-muted-foreground">Barang tanpa barcode? Tekan Buat otomatis.</p>
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="p-name">Nama produk</Label>
            <Input id="p-name" value={f.name} onChange={(e) => set("name", e.target.value)} />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div className="grid gap-1.5">
              <Label htmlFor="p-cat">Kategori</Label>
              <Input id="p-cat" list="p-cats" value={f.category} onChange={(e) => set("category", e.target.value)} />
              <datalist id="p-cats">
                {categories.map((c) => (
                  <option key={c} value={c} />
                ))}
              </datalist>
            </div>
            <div className="grid gap-1.5">
              <Label htmlFor="p-unit">Satuan</Label>
              <Input id="p-unit" value={f.unit} onChange={(e) => set("unit", e.target.value)} />
            </div>
          </div>
          <div className="grid grid-cols-2 gap-3">
            <RupiahField id="p-cost" label="Harga beli" value={f.cost_price} onChange={(n) => set("cost_price", n)} />
            <RupiahField id="p-sell" label="Harga jual" value={f.sell_price} onChange={(n) => set("sell_price", n)} />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div className="grid gap-1.5">
              <Label htmlFor="p-stock">Stok</Label>
              <Input id="p-stock" inputMode="numeric" value={f.stock} onChange={(e) => set("stock", e.target.value.replace(/[^\d-]/g, ""))} className="num" />
            </div>
            <div className="grid gap-1.5">
              <Label htmlFor="p-min">Stok minimum</Label>
              <Input id="p-min" inputMode="numeric" value={f.min_stock} onChange={(e) => set("min_stock", e.target.value.replace(/\D/g, ""))} className="num" />
            </div>
          </div>
          {error && (
            <div role="alert" className="flex gap-2 rounded-md bg-accent p-3 text-sm font-medium text-destructive">
              <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
              <span>{error}</span>
            </div>
          )}
          <DialogFooter>
            <Button type="button" variant="secondary" onClick={onClose} disabled={busy}>
              Batal
            </Button>
            <Button type="submit" disabled={busy}>
              {busy ? "Menyimpan..." : "Simpan produk"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
