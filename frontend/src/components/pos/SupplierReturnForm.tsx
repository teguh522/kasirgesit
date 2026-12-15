import { useMemo, useRef, useState } from "react"
import { useLiveQuery } from "dexie-react-hooks"
import { CircleAlert, PackageMinus, Plus, Search, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { ConfirmDialog } from "@/components/pos/ConfirmDialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { db } from "@/db/db"
import { api } from "@/lib/api"
import { formatRupiah } from "@/lib/format"
import { searchProducts } from "@/lib/purchasing"
import type { Supplier } from "@/lib/purchasing"
import {
  lineFromProduct, lineValue, MAX_SR_REFERENCE, REASON_LABEL, RESOLUTION_LABEL, resolutionSentence, returnTotal, toPayload, validateReturn,
  type ReturnLine, type SupplierReturnDetail, type SupplierReturnReason, type SupplierReturnResolution,
} from "@/lib/supplierReturn"
import { useSync } from "@/sync/SyncProvider"

const RESOLUTIONS = Object.keys(RESOLUTION_LABEL) as SupplierReturnResolution[]
const REASONS = Object.keys(REASON_LABEL) as SupplierReturnReason[]

/** Retur barang ke supplier. Langsung selesai dan mengurangi stok. Kontrak: api.md (POST /supplier-returns). */
export function SupplierReturnForm({
  suppliers, onClose, onSaved, onGoSuppliers,
}: { suppliers: Supplier[]; onClose: () => void; onSaved: (r: SupplierReturnDetail) => void; onGoSuppliers: () => void }) {
  const { syncNow } = useSync()
  const products = useLiveQuery(() => db.products.toArray(), [])
  const returnId = useRef(crypto.randomUUID()) // dipakai ulang bila kirim diulang (idempoten)
  const [supplierId, setSupplierId] = useState("")
  const [resolution, setResolution] = useState<SupplierReturnResolution | "">("")
  const [reference, setReference] = useState("")
  const [note, setNote] = useState("")
  const [lines, setLines] = useState<ReturnLine[]>([])
  const [query, setQuery] = useState("")
  const [confirm, setConfirm] = useState(false)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const options = useMemo(() => suppliers, [suppliers]) // nonaktif boleh dipakai (barang lama masih bisa diretur)
  const used = useMemo(() => new Set(lines.map((l) => l.product_id)), [lines])
  const results = useMemo(() => searchProducts(products ?? [], query, used).filter((p) => p.stock > 0), [products, query, used])
  const total = returnTotal(lines)
  const setLine = (id: string, patch: Partial<ReturnLine>) => setLines((ls) => ls.map((l) => (l.product_id === id ? { ...l, ...patch } : l)))

  function review() {
    const msg = validateReturn(supplierId, resolution, reference, lines)
    setError(msg)
    if (!msg) setConfirm(true)
  }

  async function save() {
    if (!resolution) return
    setBusy(true)
    setError(null)
    try {
      const saved = await api<SupplierReturnDetail>("/supplier-returns", { method: "POST", json: toPayload(returnId.current, supplierId, resolution, reference, note, lines) })
      toast.success(`Retur ${saved.number} tercatat. Stok berkurang.`)
      void syncNow() // tarik stok baru ke perangkat ini
      onSaved(saved)
    } catch (err) {
      setConfirm(false)
      setError(err instanceof Error ? err.message : "Gagal menyimpan retur. Coba lagi.")
      setBusy(false)
    }
  }

  return (
    <>
      <Sheet open onOpenChange={(o) => !o && !busy && onClose()}>
        <SheetContent side="right" className="gap-0 overflow-y-auto p-4 data-[side=right]:w-full data-[side=right]:sm:max-w-2xl">
          <SheetHeader className="p-0 pb-3">
            <SheetTitle className="text-lg font-bold">Retur ke supplier</SheetTitle>
            <SheetDescription>Retur langsung selesai: stok barang berkurang dan dokumen tidak bisa diubah.</SheetDescription>
          </SheetHeader>

          <div className="grid gap-4">
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="grid min-w-0 gap-1.5">
                <Label htmlFor="sr-supplier">Supplier</Label>
                {options.length === 0 ? (
                  <p className="flex flex-wrap items-center gap-2 rounded-md border px-3 py-2 text-sm text-muted-foreground">
                    Belum ada supplier.
                    <Button type="button" variant="secondary" onClick={onGoSuppliers}>Tambah supplier</Button>
                  </p>
                ) : (
                  <Select value={supplierId} onValueChange={(v) => setSupplierId(v ?? "")} items={options.map((s) => ({ value: s.id, label: s.name }))}>
                    <SelectTrigger id="sr-supplier" className="h-control w-full"><SelectValue placeholder="Pilih supplier" /></SelectTrigger>
                    <SelectContent>
                      {options.map((s) => <SelectItem key={s.id} value={s.id}>{s.name}{s.active ? "" : " (nonaktif)"}</SelectItem>)}
                    </SelectContent>
                  </Select>
                )}
              </div>
              <div className="grid min-w-0 gap-1.5">
                <Label htmlFor="sr-resolution">Penyelesaian</Label>
                <Select value={resolution} onValueChange={(v) => setResolution((v ?? "") as SupplierReturnResolution | "")} items={RESOLUTIONS.map((r) => ({ value: r, label: RESOLUTION_LABEL[r] }))}>
                  <SelectTrigger id="sr-resolution" className="h-control w-full"><SelectValue placeholder="Pilih penyelesaian" /></SelectTrigger>
                  <SelectContent>
                    {RESOLUTIONS.map((r) => <SelectItem key={r} value={r}>{RESOLUTION_LABEL[r]}</SelectItem>)}
                  </SelectContent>
                </Select>
              </div>
              <div className="grid min-w-0 gap-1.5">
                <Label htmlFor="sr-reference">Nomor PO atau faktur (opsional)</Label>
                <Input id="sr-reference" maxLength={MAX_SR_REFERENCE} value={reference} onChange={(e) => setReference(e.target.value)} />
              </div>
              <div className="grid min-w-0 gap-1.5">
                <Label htmlFor="sr-note">Catatan (opsional)</Label>
                <Input id="sr-note" maxLength={200} value={note} onChange={(e) => setNote(e.target.value)} />
              </div>
            </div>

            <div className="grid gap-2">
              <Label htmlFor="sr-search">Tambah barang</Label>
              <div className="relative">
                <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
                <Input id="sr-search" className="pl-9" placeholder="Cari nama atau barcode produk" value={query} onChange={(e) => setQuery(e.target.value)} />
              </div>
              {query.trim() !== "" && (
                <ul aria-label="Hasil pencarian produk" className="grid gap-1 rounded-md border p-1">
                  {results.length === 0 ? (
                    <li className="px-3 py-2 text-sm text-muted-foreground">Produk tidak ditemukan, stoknya kosong, atau sudah ada di daftar ini.</li>
                  ) : (
                    results.map((p) => (
                      <li key={p.id}>
                        <button type="button" className="flex w-full items-center justify-between gap-3 rounded-sm px-3 py-2 text-left hover:bg-muted" onClick={() => { setLines((ls) => [...ls, lineFromProduct(p)]); setQuery("") }}>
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
              <ul aria-label="Barang yang diretur" className="grid gap-2">
                {lines.map((l, i) => (
                  <li key={l.product_id} className="grid gap-2 rounded-md border p-3">
                    <div className="flex items-start justify-between gap-2">
                      <span className="font-medium">
                        {i + 1}. {l.name}
                        <span className="block text-xs font-normal text-muted-foreground">{l.barcode} · stok {l.stock} {l.unit} · modal {formatRupiah(l.cost_price)}</span>
                      </span>
                      <Button type="button" variant="secondary" aria-label={`Hapus ${l.name} dari retur`} className="size-control shrink-0 px-0" onClick={() => setLines((ls) => ls.filter((x) => x.product_id !== l.product_id))}>
                        <Trash2 strokeWidth={1.75} />
                      </Button>
                    </div>
                    <div className="grid grid-cols-2 items-end gap-3 sm:grid-cols-3">
                      <div className="grid gap-1">
                        <Label htmlFor={`srqty-${l.product_id}`} className="text-xs">Jumlah (maks. {l.stock})</Label>
                        <Input id={`srqty-${l.product_id}`} inputMode="numeric" className="num" value={l.qty ? String(l.qty) : ""} placeholder="0" onChange={(e) => setLine(l.product_id, { qty: Number(e.target.value.replace(/\D/g, "")) })} />
                      </div>
                      <div className="grid gap-1">
                        <Label htmlFor={`srreason-${l.product_id}`} className="text-xs">Alasan</Label>
                        <Select value={l.reason} onValueChange={(v) => setLine(l.product_id, { reason: (v ?? "other") as SupplierReturnReason })} items={REASONS.map((r) => ({ value: r, label: REASON_LABEL[r] }))}>
                          <SelectTrigger id={`srreason-${l.product_id}`} className="h-control w-full"><SelectValue /></SelectTrigger>
                          <SelectContent>
                            {REASONS.map((r) => <SelectItem key={r} value={r}>{REASON_LABEL[r]}</SelectItem>)}
                          </SelectContent>
                        </Select>
                      </div>
                      <p className="num col-span-2 text-right text-sm font-semibold sm:col-span-1">{formatRupiah(lineValue(l))}</p>
                    </div>
                  </li>
                ))}
              </ul>
            )}

            <div className="flex items-center justify-between border-t pt-3">
              <span className="font-semibold">Nilai retur (harga modal)</span>
              <span className="num text-xl font-extrabold">{formatRupiah(total)}</span>
            </div>

            {error && (
              <p role="alert" className="flex items-start gap-2 text-sm font-medium text-destructive">
                <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {error}
              </p>
            )}
            <div className="flex gap-2 max-sm:flex-col-reverse sm:justify-end">
              <Button type="button" variant="secondary" onClick={onClose} disabled={busy}>Batal</Button>
              <Button type="button" onClick={review} disabled={busy}>
                <PackageMinus strokeWidth={1.75} /> Simpan retur
              </Button>
            </div>
          </div>
        </SheetContent>
      </Sheet>
      <ConfirmDialog
        open={confirm}
        title="Simpan retur ke supplier?"
        description={`Stok ${lines.length} barang (${lines.reduce((s, l) => s + l.qty, 0)} pcs) akan berkurang dan retur tidak bisa diubah. ${resolution ? resolutionSentence(resolution, total, formatRupiah) : ""}.`}
        confirmLabel="Simpan retur"
        icon={<PackageMinus strokeWidth={1.75} />}
        busy={busy}
        onConfirm={() => void save()}
        onCancel={() => setConfirm(false)}
      />
    </>
  )
}
