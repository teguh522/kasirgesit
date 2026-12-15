import { useMemo, useRef, useState } from "react"
import { useLiveQuery } from "dexie-react-hooks"
import { CircleAlert, PackageX, Plus, Search, X } from "lucide-react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { db, type Product } from "@/db/db"
import { api } from "@/lib/api"
import { useAuth } from "@/lib/auth"
import { searchProducts } from "@/lib/purchasing"
import { MAX_NOTE, MAX_WRITEOFF_QTY, newReport, REASON_LABEL, validateReport, type Writeoff, type WriteoffReason } from "@/lib/writeoff"
import { useSync } from "@/sync/SyncProvider"

const REASONS = Object.keys(REASON_LABEL) as WriteoffReason[]

/**
 * Lapor barang rusak/kedaluwarsa. mode "report": masuk antrean perangkat (offline pun bisa), stok berkurang setelah admin menyetujui.
 * mode "direct" (admin, online): langsung disetujui lewat POST /writeoffs. Kontrak: api.md (tahap 22).
 */
export function WriteoffReportForm({ mode, onClose, onDone }: { mode: "report" | "direct"; onClose: () => void; onDone?: (w?: Writeoff) => void }) {
  const { user } = useAuth()
  const { syncNow } = useSync()
  const products = useLiveQuery(() => db.products.toArray(), [])
  const id = useRef(crypto.randomUUID()) // dipakai ulang bila kirim diulang (idempoten)
  const [product, setProduct] = useState<Product | null>(null)
  const [qty, setQty] = useState(1)
  const [reason, setReason] = useState<WriteoffReason | "">("")
  const [note, setNote] = useState("")
  const [query, setQuery] = useState("")
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const results = useMemo(() => searchProducts(products ?? [], query, new Set()), [products, query])

  async function save() {
    const msg = validateReport(product, qty, reason, note)
    if (msg || !product || !reason) return setError(msg)
    setBusy(true)
    setError(null)
    try {
      if (mode === "direct") {
        const saved = await api<Writeoff>("/writeoffs", { method: "POST", json: { id: id.current, product_id: product.id, qty, reason, note: note.trim() } })
        toast.success(`Barang rusak ${saved.number} dicatat. Stok berkurang.`)
        void syncNow() // tarik stok baru ke perangkat ini
        onDone?.(saved)
      } else {
        if (!user) throw new Error("Sesi berakhir. Masuk ulang, lalu coba lagi.")
        await db.writeoffQueue.put(newReport(id.current, product, qty, reason, note, user.id, new Date()))
        toast.success("Laporan disimpan. Stok berkurang setelah admin menyetujui.")
        void syncNow()
        onDone?.()
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal menyimpan laporan. Coba lagi.")
      setBusy(false)
    }
  }

  return (
    <Sheet open onOpenChange={(o) => !o && !busy && onClose()}>
      <SheetContent side="right" className="gap-0 overflow-y-auto p-4 data-[side=right]:w-full data-[side=right]:sm:max-w-lg">
        <SheetHeader className="p-0 pb-3">
          <SheetTitle className="text-lg font-bold">{mode === "direct" ? "Catat barang rusak" : "Lapor barang rusak atau kedaluwarsa"}</SheetTitle>
          <SheetDescription>
            {mode === "direct" ? "Stok langsung berkurang dan kerugian dicatat." : "Laporan dikirim ke admin. Stok baru berkurang setelah admin menyetujui."}
          </SheetDescription>
        </SheetHeader>

        <div className="grid gap-4">
          <p className="rounded-md bg-accent px-3 py-2 text-sm text-muted-foreground">
            Bila supplier mau menerima barang ini, minta admin membuat Retur ke supplier. Pakai form ini untuk barang yang dibuang.
          </p>

          <div className="grid gap-2">
            <Label htmlFor="wo-search">Produk</Label>
            {product ? (
              <div className="flex items-start justify-between gap-2 rounded-md border p-3">
                <span className="font-medium">
                  {product.name}
                  <span className="block text-xs font-normal text-muted-foreground">{product.barcode} · stok {product.stock} {product.unit}</span>
                </span>
                <Button type="button" variant="secondary" aria-label="Ganti produk" className="size-control shrink-0 px-0" onClick={() => setProduct(null)} disabled={busy}>
                  <X strokeWidth={1.75} />
                </Button>
              </div>
            ) : (
              <>
                <div className="relative">
                  <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
                  <Input id="wo-search" className="pl-9" placeholder="Cari nama atau barcode produk" value={query} onChange={(e) => setQuery(e.target.value)} />
                </div>
                {query.trim() !== "" && (
                  <ul aria-label="Hasil pencarian produk" className="grid gap-1 rounded-md border p-1">
                    {results.length === 0 ? (
                      <li className="px-3 py-2 text-sm text-muted-foreground">Produk tidak ditemukan.</li>
                    ) : (
                      results.map((p) => (
                        <li key={p.id}>
                          <button type="button" className="flex w-full items-center justify-between gap-3 rounded-sm px-3 py-2 text-left hover:bg-muted" onClick={() => { setProduct(p); setQuery("") }}>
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
              </>
            )}
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            <div className="grid gap-1.5">
              <Label htmlFor="wo-qty">Jumlah</Label>
              <Input id="wo-qty" inputMode="numeric" className="num h-control" value={qty ? String(qty) : ""} placeholder="0" onChange={(e) => setQty(Math.min(MAX_WRITEOFF_QTY, Number(e.target.value.replace(/\D/g, ""))))} />
            </div>
            <div className="grid gap-1.5">
              <Label htmlFor="wo-reason">Alasan</Label>
              <Select value={reason} onValueChange={(v) => setReason((v ?? "") as WriteoffReason | "")} items={REASONS.map((r) => ({ value: r, label: REASON_LABEL[r] }))}>
                <SelectTrigger id="wo-reason" className="h-control w-full"><SelectValue placeholder="Pilih alasan" /></SelectTrigger>
                <SelectContent>
                  {REASONS.map((r) => <SelectItem key={r} value={r}>{REASON_LABEL[r]}</SelectItem>)}
                </SelectContent>
              </Select>
            </div>
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="wo-note">Catatan (opsional)</Label>
            <Input id="wo-note" maxLength={MAX_NOTE} value={note} onChange={(e) => setNote(e.target.value)} />
          </div>

          {error && (
            <p role="alert" className="flex items-start gap-2 text-sm font-medium text-destructive">
              <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {error}
            </p>
          )}
          <div className="flex gap-2 max-sm:flex-col-reverse sm:justify-end">
            <Button type="button" variant="secondary" onClick={onClose} disabled={busy}>Batal</Button>
            <Button type="button" onClick={() => void save()} disabled={busy}>
              <PackageX strokeWidth={1.75} /> {busy ? "Menyimpan..." : mode === "direct" ? "Catat dan kurangi stok" : "Kirim laporan"}
            </Button>
          </div>
        </div>
      </SheetContent>
    </Sheet>
  )
}
