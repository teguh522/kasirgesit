import { useMemo, useState } from "react"
import { useLiveQuery } from "dexie-react-hooks"
import { CircleAlert, Plus, Save, Search, Trash2, X } from "lucide-react"
import { toast } from "sonner"

import { DatePicker } from "@/components/pos/DatePicker"
import { RupiahInput } from "@/components/pos/RupiahInput"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { db } from "@/db/db"
import { api } from "@/lib/api"
import { formatRupiah } from "@/lib/format"
import { lineFromItem, lineFromProduct, lineTotal, poTotal, searchProducts, toPayload, validateDraft, type DraftLine, type PODetail, type Supplier } from "@/lib/purchasing"

function todayStr(): string {
  const d = new Date()
  const p = (n: number) => String(n).padStart(2, "0")
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}`
}

/** Buat PO baru atau ubah draf. Produk dipilih dari data produk lokal. Kontrak: api.md (POST/PUT /purchase-orders). */
export function PurchaseOrderForm({
  po, suppliers, onClose, onSaved, onGoSuppliers,
}: { po: PODetail | null; suppliers: Supplier[]; onClose: () => void; onSaved: (po: PODetail) => void; onGoSuppliers: () => void }) {
  const products = useLiveQuery(() => db.products.toArray(), [])
  const [supplierId, setSupplierId] = useState(po?.supplier_id ?? "")
  const [expected, setExpected] = useState(po?.expected_date ?? "")
  const [note, setNote] = useState(po?.note ?? "")
  const [lines, setLines] = useState<DraftLine[]>(() => po?.items.map(lineFromItem) ?? [])
  const [query, setQuery] = useState("")
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  // Supplier nonaktif tetap muncul bila PO draf ini memakainya (agar tampil), tetapi ditolak server saat simpan.
  const options = useMemo(() => {
    const list = suppliers.filter((s) => s.active)
    if (po && !list.some((s) => s.id === po.supplier_id)) list.push({ id: po.supplier_id, name: po.supplier_name, phone: "", address: "", note: "", active: false })
    return list
  }, [suppliers, po])
  const used = useMemo(() => new Set(lines.map((l) => l.product_id)), [lines])
  const results = useMemo(() => searchProducts(products ?? [], query, used), [products, query, used])

  const setLine = (id: string, patch: Partial<DraftLine>) => setLines((ls) => ls.map((l) => (l.product_id === id ? { ...l, ...patch } : l)))

  async function save() {
    const msg = validateDraft(supplierId, lines)
    if (msg) return setError(msg)
    setBusy(true)
    setError(null)
    try {
      const body = toPayload(supplierId, expected, note, lines)
      const saved = po
        ? await api<PODetail>(`/purchase-orders/${po.id}`, { method: "PUT", json: body })
        : await api<PODetail>("/purchase-orders", { method: "POST", json: body })
      toast.success(po ? "Draf PO diperbarui." : `Draf PO ${saved.number} dibuat.`)
      onSaved(saved)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menyimpan PO. Coba lagi.")
      setBusy(false)
    }
  }

  return (
    <Sheet open onOpenChange={(o) => !o && !busy && onClose()}>
      <SheetContent side="right" className="gap-0 overflow-y-auto p-4 data-[side=right]:w-full data-[side=right]:sm:max-w-2xl">
        <SheetHeader className="p-0 pb-3">
          <SheetTitle className="text-lg font-bold">{po ? `Ubah ${po.number}` : "Buat PO"}</SheetTitle>
          <SheetDescription>PO disimpan sebagai draf. Pesan ke supplier dari halaman detail.</SheetDescription>
        </SheetHeader>

        <div className="grid gap-4">
          <div className="grid gap-1.5">
            <Label htmlFor="po-supplier">Supplier</Label>
            {options.length === 0 ? (
              <p className="flex flex-wrap items-center gap-2 rounded-md border px-3 py-2 text-sm text-muted-foreground">
                Belum ada supplier aktif.
                <Button type="button" variant="secondary" onClick={onGoSuppliers}>Tambah supplier</Button>
              </p>
            ) : (
              <Select value={supplierId} onValueChange={(v) => setSupplierId(v ?? "")} items={options.map((s) => ({ value: s.id, label: s.name }))}>
                <SelectTrigger id="po-supplier" className="h-control w-full">
                  <SelectValue placeholder="Pilih supplier" />
                </SelectTrigger>
                <SelectContent>
                  {options.map((s) => (
                    <SelectItem key={s.id} value={s.id}>{s.name}{s.active ? "" : " (nonaktif)"}</SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="grid min-w-0 gap-1.5">
              <Label htmlFor="po-expected">Perkiraan tiba (opsional)</Label>
              <div className="flex gap-2">
                <DatePicker id="po-expected" className="min-w-0 flex-1" value={expected} min={todayStr()} onChange={setExpected} />
                {expected && (
                  <Button type="button" variant="secondary" aria-label="Kosongkan tanggal" className="size-control shrink-0 px-0" onClick={() => setExpected("")}>
                    <X strokeWidth={1.75} />
                  </Button>
                )}
              </div>
            </div>
            <div className="grid min-w-0 gap-1.5">
              <Label htmlFor="po-note">Catatan (opsional)</Label>
              <Input id="po-note" maxLength={200} value={note} onChange={(e) => setNote(e.target.value)} />
            </div>
          </div>

          <div className="grid gap-2">
            <Label htmlFor="po-search">Tambah barang</Label>
            <div className="relative">
              <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
              <Input id="po-search" className="pl-9" placeholder="Cari nama atau barcode produk" value={query} onChange={(e) => setQuery(e.target.value)} />
            </div>
            {query.trim() !== "" && (
              <ul aria-label="Hasil pencarian produk" className="grid gap-1 rounded-md border p-1">
                {results.length === 0 ? (
                  <li className="px-3 py-2 text-sm text-muted-foreground">Produk tidak ditemukan atau sudah ada di PO ini.</li>
                ) : (
                  results.map((p) => (
                    <li key={p.id}>
                      <button
                        type="button"
                        className="flex w-full items-center justify-between gap-3 rounded-sm px-3 py-2 text-left hover:bg-muted"
                        onClick={() => {
                          setLines((ls) => [...ls, lineFromProduct(p)])
                          setQuery("")
                        }}
                      >
                        <span>
                          {p.name}
                          <span className="block text-xs text-muted-foreground">{p.barcode} · stok {p.stock} {p.unit}</span>
                        </span>
                        <Plus className="size-4 shrink-0" aria-hidden />
                      </button>
                    </li>
                  ))
                )}
              </ul>
            )}
          </div>

          {lines.length === 0 ? (
            <p className="rounded-md border border-dashed px-3 py-6 text-center text-sm text-muted-foreground">Belum ada barang. Cari produk di atas untuk menambahkannya.</p>
          ) : (
            <ul aria-label="Barang dalam PO" className="grid gap-2">
              {lines.map((l, i) => (
                <li key={l.product_id} className="grid gap-2 rounded-md border p-3">
                  <div className="flex items-start justify-between gap-2">
                    <span className="font-medium">
                      {i + 1}. {l.name}
                      <span className="block text-xs font-normal text-muted-foreground">{l.barcode} · {l.unit}</span>
                    </span>
                    <Button type="button" variant="secondary" aria-label={`Hapus ${l.name} dari PO`} className="size-control shrink-0 px-0" onClick={() => setLines((ls) => ls.filter((x) => x.product_id !== l.product_id))}>
                      <Trash2 strokeWidth={1.75} />
                    </Button>
                  </div>
                  <div className="grid grid-cols-2 items-end gap-3 sm:grid-cols-3">
                    <div className="grid gap-1">
                      <Label htmlFor={`qty-${l.product_id}`} className="text-xs">Jumlah</Label>
                      <Input id={`qty-${l.product_id}`} inputMode="numeric" className="num" value={l.qty ? String(l.qty) : ""} placeholder="0" onChange={(e) => setLine(l.product_id, { qty: Number(e.target.value.replace(/\D/g, "")) })} />
                    </div>
                    <div className="grid gap-1">
                      <Label htmlFor={`cost-${l.product_id}`} className="text-xs">Harga beli</Label>
                      <RupiahInput id={`cost-${l.product_id}`} value={l.unit_cost} onChange={(n) => setLine(l.product_id, { unit_cost: n })} />
                    </div>
                    <p className="num col-span-2 text-right text-sm font-semibold sm:col-span-1">{formatRupiah(lineTotal(l))}</p>
                  </div>
                </li>
              ))}
            </ul>
          )}

          <div className="flex items-center justify-between border-t pt-3">
            <span className="font-semibold">Total</span>
            <span className="num text-xl font-extrabold">{formatRupiah(poTotal(lines))}</span>
          </div>

          {error && (
            <p role="alert" className="flex items-start gap-2 text-sm font-medium text-destructive">
              <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {error}
            </p>
          )}
          <div className="flex gap-2 max-sm:flex-col-reverse sm:justify-end">
            <Button type="button" variant="secondary" onClick={onClose} disabled={busy}>Batal</Button>
            <Button type="button" onClick={() => void save()} disabled={busy}>
              <Save strokeWidth={1.75} /> {busy ? "Menyimpan..." : "Simpan draf"}
            </Button>
          </div>
        </div>
      </SheetContent>
    </Sheet>
  )
}
