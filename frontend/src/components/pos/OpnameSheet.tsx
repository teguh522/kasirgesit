import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import { createPortal } from "react-dom"
import { useLiveQuery } from "dexie-react-hooks"
import { Ban, CircleAlert, ClipboardCheck, CloudOff, Plus, Printer, Search, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { ConfirmDialog } from "@/components/pos/ConfirmDialog"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { Skeleton } from "@/components/ui/skeleton"
import { db, type Product } from "@/db/db"
import { api } from "@/lib/api"
import { formatDateTime, formatRupiah } from "@/lib/format"
import { categoriesOf, countSheetProducts, diffLabel, findByBarcode, parseCount, signed, sortLatestFirst, summarize, type OpnameDetail, type OpnameItem } from "@/lib/opname"
import { searchProducts } from "@/lib/purchasing"
import { OpnameStatusBadge } from "@/components/pos/OpnameStatusBadge"
import { readStoreProfile, useSync } from "@/sync/SyncProvider"

const ALL = "__all__"
type Confirm = "complete" | "cancel" | null

/** Baris yang ditampilkan: hasil hitung dari server atau produk yang baru dipilih dan belum disimpan. */
interface Row {
  product_id: string
  name: string
  barcode: string
  unit: string
  cost_price: number
  system_qty: number
  saved: OpnameItem | null
  counted_at: string
}

/** Layar hitung stok opname (Sheet). Kontrak: api.md (bagian Stok opname). */
export function OpnameSheet({ id, onClose, onChanged }: { id: string; onClose: () => void; onChanged: () => void }) {
  const { online, syncNow, syncing } = useSync()
  const store = useLiveQuery(readStoreProfile, [], undefined)
  const products = useLiveQuery(() => db.products.toArray(), [])
  const outbox = useLiveQuery(() => db.sales.where("sync_status").anyOf("pending", "failed").count(), [], 0)

  const [op, setOp] = useState<OpnameDetail | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [confirm, setConfirm] = useState<Confirm>(null)
  const [query, setQuery] = useState("")
  const [added, setAdded] = useState<Product[]>([]) // dipilih, belum disimpan
  const [inputs, setInputs] = useState<Record<string, string>>({})
  const [savingId, setSavingId] = useState<string | null>(null)
  const [focusId, setFocusId] = useState<string | null>(null)
  const [printCat, setPrintCat] = useState<string | null | undefined>(undefined) // undefined = tidak mencetak
  const [category, setCategory] = useState(ALL)
  const searchRef = useRef<HTMLInputElement>(null)

  const load = useCallback(async () => {
    try {
      setOp(await api<OpnameDetail>(`/stock-opnames/${id}`))
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat opname. Coba lagi.")
    }
  }, [id])
  useEffect(() => {
    void load()
  }, [load])

  // F2 memfokuskan kolom cari/scan, sama seperti layar Kasir.
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "F2") {
        e.preventDefault()
        searchRef.current?.focus()
      }
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [])

  useEffect(() => {
    if (!focusId) return
    const el = document.getElementById(`count-${focusId}`) as HTMLInputElement | null
    el?.focus()
    el?.select()
    setFocusId(null)
  }, [focusId, op, added])

  // Cetak lembar hitung: render dulu, baru buka dialog cetak; bersihkan setelah selesai.
  useEffect(() => {
    if (printCat === undefined) return
    const done = () => setPrintCat(undefined)
    window.addEventListener("afterprint", done, { once: true })
    const t = requestAnimationFrame(() => window.print())
    return () => {
      cancelAnimationFrame(t)
      window.removeEventListener("afterprint", done)
    }
  }, [printCat])

  const draft = op?.status === "draft"
  const editable = !!draft && online

  const rows: Row[] = useMemo(() => {
    const saved = sortLatestFirst(op?.items ?? []).map<Row>((i) => ({ product_id: i.product_id, name: i.name, barcode: i.barcode, unit: i.unit, cost_price: i.cost_price, system_qty: i.system_qty, saved: i, counted_at: i.counted_at }))
    const savedIds = new Set(saved.map((r) => r.product_id))
    const fresh = added
      .filter((p) => !savedIds.has(p.id))
      .map<Row>((p) => ({ product_id: p.id, name: p.name, barcode: p.barcode, unit: p.unit, cost_price: p.cost_price, system_qty: p.stock, saved: null, counted_at: "" }))
      .reverse()
    return [...fresh, ...saved]
  }, [op, added])

  const sum = useMemo(() => summarize(op?.items ?? []), [op])
  const unsaved = rows.filter((r) => !r.saved).length
  const results = useMemo(() => searchProducts(products ?? [], query, new Set()), [products, query])
  const counted = useMemo(() => new Set((op?.items ?? []).map((i) => i.product_id)), [op])
  const categories = useMemo(() => categoriesOf(products ?? []), [products])

  function pick(p: Product) {
    setQuery("")
    setError(null)
    if (!counted.has(p.id)) setAdded((a) => (a.some((x) => x.id === p.id) ? a : [...a, p]))
    setFocusId(p.id)
  }

  function onSearchEnter() {
    const exact = findByBarcode(products ?? [], query)
    if (exact) return pick(exact)
    if (results.length === 1) return pick(results[0])
    if (query.trim()) setError("Produk tidak ditemukan. Periksa barcode atau cari dengan nama.")
  }

  async function commit(r: Row) {
    const raw = inputs[r.product_id]
    if (raw === undefined) return
    const qty = parseCount(raw)
    if (qty === null) {
      if (raw.trim() !== "") setError("Jumlah fisik harus bilangan bulat 0 sampai 1.000.000.")
      setInputs(({ [r.product_id]: _drop, ...rest }) => rest)
      return
    }
    if (r.saved && r.saved.counted_qty === qty) {
      setInputs(({ [r.product_id]: _drop, ...rest }) => rest)
      return
    }
    setSavingId(r.product_id)
    setError(null)
    try {
      const saved = await api<OpnameDetail>(`/stock-opnames/${id}/items`, { method: "PUT", json: { lines: [{ product_id: r.product_id, counted_qty: qty }] } })
      setOp(saved)
      setAdded((a) => a.filter((p) => p.id !== r.product_id))
      setInputs(({ [r.product_id]: _drop, ...rest }) => rest)
      onChanged()
      searchRef.current?.focus() // siap memindai produk berikutnya
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal menyimpan hitungan. Coba lagi.")
    } finally {
      setSavingId(null)
    }
  }

  async function removeRow(r: Row) {
    setError(null)
    if (!r.saved) return setAdded((a) => a.filter((p) => p.id !== r.product_id))
    setSavingId(r.product_id)
    try {
      await api(`/stock-opnames/${id}/items/${r.product_id}`, { method: "DELETE" })
      await load()
      onChanged()
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal menghapus hitungan. Coba lagi.")
    } finally {
      setSavingId(null)
    }
  }

  async function run(action: "complete" | "cancel") {
    setBusy(true)
    setError(null)
    try {
      setOp(await api<OpnameDetail>(`/stock-opnames/${id}/${action}`, { method: "POST" }))
      setAdded([])
      toast.success(action === "complete" ? "Opname selesai. Stok diperbarui." : "Opname dibatalkan.")
      onChanged()
      if (action === "complete") void syncNow() // tarik stok baru ke perangkat ini
    } catch (e) {
      setError(e instanceof Error ? e.message : "Aksi gagal. Coba lagi.")
      void load()
    } finally {
      setBusy(false)
      setConfirm(null)
    }
  }

  const printProducts = printCat === undefined ? [] : countSheetProducts(products ?? [], printCat)

  return (
    <>
      <Sheet open onOpenChange={(o) => !o && !busy && onClose()}>
        <SheetContent side="right" className="gap-0 overflow-y-auto p-4 data-[side=right]:w-full data-[side=right]:sm:max-w-3xl">
          <SheetHeader className="p-0 pb-3">
            <SheetTitle className="flex flex-wrap items-center gap-2 text-lg font-bold">
              {op ? op.number : "Stok opname"} {op && <OpnameStatusBadge status={op.status} />}
            </SheetTitle>
            <SheetDescription>
              {op ? `Dibuat ${formatDateTime(op.created_at)}${op.created_by ? ` oleh ${op.created_by}` : ""}${op.note ? `. ${op.note}` : ""}` : "Memuat..."}
            </SheetDescription>
          </SheetHeader>

          {draft && outbox > 0 && (
            <div role="alert" className="mb-3 grid gap-2 rounded-md border border-warning/30 bg-warning-soft px-3 py-2 text-sm text-warning sm:flex sm:items-center sm:justify-between">
              <p className="flex items-start gap-2 font-medium">
                <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
                <span>Masih ada {outbox} transaksi di perangkat ini yang belum terkirim. Kirim dulu agar stok sistem akurat, dan minta kasir lain melakukan hal yang sama sebelum menghitung.</span>
              </p>
              <Button type="button" variant="secondary" disabled={syncing || !online} onClick={() => void syncNow()}>{syncing ? "Mengirim..." : "Kirim sekarang"}</Button>
            </div>
          )}
          {draft && !online && (
            <p role="alert" className="mb-3 flex items-start gap-2 rounded-md bg-accent px-3 py-2 text-sm font-medium">
              <CloudOff className="mt-0.5 size-4 shrink-0" aria-hidden /> Anda sedang offline. Opname butuh internet; sambungkan lalu coba lagi.
            </p>
          )}
          {error && (
            <p role="alert" className="mb-3 flex items-start gap-2 rounded-md bg-accent px-3 py-2 text-sm font-medium text-destructive">
              <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {error}
            </p>
          )}

          {!op ? (
            !error && <Skeleton className="h-40" />
          ) : (
            <div className="grid gap-4">
              {draft && (
                <div className="grid gap-2">
                  <div className="relative">
                    <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
                    <Input
                      ref={searchRef}
                      aria-label="Pindai atau cari produk yang dihitung"
                      placeholder="Pindai atau cari produk (F2)"
                      className="h-control pl-9"
                      disabled={!editable}
                      value={query}
                      onChange={(e) => {
                        setQuery(e.target.value)
                        setError(null)
                      }}
                      onKeyDown={(e) => {
                        if (e.key === "Enter") {
                          e.preventDefault()
                          onSearchEnter()
                        }
                      }}
                    />
                  </div>
                  {query.trim() !== "" && (
                    <ul aria-label="Hasil pencarian produk" className="grid gap-1 rounded-md border p-1">
                      {results.length === 0 ? (
                        <li className="px-3 py-2 text-sm text-muted-foreground">Produk tidak ditemukan.</li>
                      ) : (
                        results.map((p) => (
                          <li key={p.id}>
                            <button type="button" className="flex w-full items-center justify-between gap-3 rounded-sm px-3 py-2 text-left hover:bg-muted" onClick={() => pick(p)}>
                              <span>
                                {p.name}
                                <span className="block text-xs text-muted-foreground">{p.barcode} · stok sistem {p.stock} {p.unit}{counted.has(p.id) ? " · sudah dihitung" : ""}</span>
                              </span>
                              <Plus className="size-4 shrink-0" aria-hidden />
                            </button>
                          </li>
                        ))
                      )}
                    </ul>
                  )}
                </div>
              )}

              {rows.length === 0 ? (
                <p className="rounded-md border border-dashed px-3 py-6 text-center text-sm text-muted-foreground">
                  {draft ? "Belum ada produk yang dihitung. Pindai barcode atau cari produk di atas, lalu isi jumlah fisiknya." : "Tidak ada produk yang dihitung pada opname ini."}
                </p>
              ) : (
                <div className="overflow-x-auto">
                  <table className="w-full text-[15px]">
                    <thead>
                      <tr>
                        <th className="py-2 pr-3 text-left text-xs font-semibold text-muted-foreground">Produk</th>
                        <th className="hidden py-2 pl-3 text-right text-xs font-semibold text-muted-foreground sm:table-cell">Stok sistem</th>
                        <th className="py-2 pl-3 text-right text-xs font-semibold text-muted-foreground">Jumlah fisik</th>
                        <th className="py-2 pl-3 text-right text-xs font-semibold text-muted-foreground">Selisih</th>
                        <th className="hidden py-2 pl-3 text-right text-xs font-semibold text-muted-foreground sm:table-cell">Nilai</th>
                        {draft && <th className="w-10" />}
                      </tr>
                    </thead>
                    <tbody>
                      {rows.map((r) => {
                        const val = inputs[r.product_id] ?? (r.saved ? String(r.saved.counted_qty) : "")
                        return (
                          <tr key={r.product_id} className="border-t align-top">
                            <td className="min-w-32 py-2 pr-3">
                              {r.name}
                              <span className="block text-xs text-muted-foreground">{r.barcode}{r.saved ? "" : " · belum disimpan"}</span>
                              <span className="num block text-xs text-muted-foreground sm:hidden">Sistem {r.system_qty} {r.unit}</span>
                            </td>
                            <td className="num hidden whitespace-nowrap py-2 pl-3 text-right sm:table-cell">{r.system_qty} {r.unit}</td>
                            <td className="py-2 pl-3 text-right">
                              {draft ? (
                                <Input
                                  id={`count-${r.product_id}`}
                                  aria-label={`Jumlah fisik ${r.name}`}
                                  inputMode="numeric"
                                  className="num ml-auto h-control w-20 text-right sm:w-24"
                                  placeholder="0"
                                  disabled={!editable || savingId === r.product_id}
                                  value={val}
                                  onChange={(e) => setInputs((m) => ({ ...m, [r.product_id]: e.target.value.replace(/\D/g, "") }))}
                                  onFocus={(e) => e.currentTarget.select()}
                                  onBlur={() => void commit(r)}
                                  onKeyDown={(e) => {
                                    if (e.key === "Enter") {
                                      e.preventDefault()
                                      void commit(r)
                                    }
                                  }}
                                />
                              ) : (
                                <span className="num">{r.saved?.counted_qty}</span>
                              )}
                            </td>
                            <td className="num whitespace-nowrap py-2 pl-3 text-right font-semibold">
                              {r.saved ? (
                                <>
                                  {signed(r.saved.diff_qty)}
                                  <span className="block text-xs font-normal text-muted-foreground">{diffLabel(r.saved.diff_qty)}</span>
                                </>
                              ) : (
                                <span className="text-xs font-normal text-muted-foreground">Isi jumlah</span>
                              )}
                            </td>
                            <td className="num hidden whitespace-nowrap py-2 pl-3 text-right sm:table-cell">{r.saved ? formatRupiah(r.saved.diff_value) : "-"}</td>
                            {draft && (
                              <td className="py-2 pl-2 text-right">
                                <Button type="button" variant="secondary" aria-label={`Hapus hitungan ${r.name}`} className="size-control px-0" disabled={!editable || savingId === r.product_id} onClick={() => void removeRow(r)}>
                                  <Trash2 strokeWidth={1.75} />
                                </Button>
                              </td>
                            )}
                          </tr>
                        )
                      })}
                    </tbody>
                  </table>
                </div>
              )}

              <dl className="grid grid-cols-2 gap-3 border-t pt-3 text-sm sm:grid-cols-4">
                <div><dt className="text-xs font-semibold text-muted-foreground">Dihitung</dt><dd className="num font-bold">{sum.count} produk</dd></div>
                <div><dt className="text-xs font-semibold text-muted-foreground">Kurang / lebih / sesuai</dt><dd className="num font-bold">{sum.short} / {sum.over} / {sum.same}</dd></div>
                <div><dt className="text-xs font-semibold text-muted-foreground">Selisih qty</dt><dd className="num font-bold">{signed(sum.diffQty)}</dd></div>
                <div><dt className="text-xs font-semibold text-muted-foreground">Selisih nilai</dt><dd className="num font-bold">{formatRupiah(sum.diffValue)}</dd></div>
              </dl>

              {op.status === "completed" && op.completed_at && (
                <p className="text-sm text-muted-foreground">Diselesaikan {formatDateTime(op.completed_at)}{op.completed_by ? ` oleh ${op.completed_by}` : ""}. Stok sistem sudah disesuaikan.</p>
              )}

              {draft && (
                <div className="grid gap-3 border-t pt-3">
                  <div className="grid gap-2 sm:flex sm:flex-wrap sm:items-center">
                    <Select value={category} onValueChange={(v) => setCategory(v ?? ALL)} items={[{ value: ALL, label: "Semua kategori" }, ...categories.map((c) => ({ value: c, label: c }))]}>
                      <SelectTrigger aria-label="Kategori lembar hitung" className="h-control w-full sm:w-52">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value={ALL}>Semua kategori</SelectItem>
                        {categories.map((c) => (
                          <SelectItem key={c} value={c}>{c}</SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                    <Button type="button" variant="secondary" onClick={() => setPrintCat(category === ALL ? null : category)}>
                      <Printer strokeWidth={1.75} /> Cetak lembar hitung
                    </Button>
                  </div>
                  <div className="grid gap-2 sm:flex sm:flex-wrap sm:justify-end">
                    <Button type="button" variant="destructive" disabled={busy || !online} onClick={() => setConfirm("cancel")}>
                      <Ban strokeWidth={1.75} /> Batalkan opname
                    </Button>
                    <Button type="button" disabled={busy || !online || sum.count === 0} onClick={() => setConfirm("complete")}>
                      <ClipboardCheck strokeWidth={1.75} /> Selesaikan opname
                    </Button>
                  </div>
                </div>
              )}
            </div>
          )}
        </SheetContent>
      </Sheet>

      <ConfirmDialog
        open={confirm === "complete"}
        title="Selesaikan opname?"
        description={`${sum.count} produk dihitung: ${sum.short} kurang, ${sum.over} lebih, ${sum.same} sesuai (selisih ${signed(sum.diffQty)} unit, ${formatRupiah(sum.diffValue)}). Stok sistem akan disesuaikan dan tidak bisa dibatalkan.${unsaved > 0 ? ` ${unsaved} produk yang jumlahnya belum diisi akan diabaikan.` : ""}`}
        confirmLabel="Selesaikan opname"
        icon={<ClipboardCheck strokeWidth={1.75} />}
        busy={busy}
        onConfirm={() => void run("complete")}
        onCancel={() => setConfirm(null)}
      />
      <ConfirmDialog
        open={confirm === "cancel"}
        title="Batalkan opname?"
        description={`${op?.number ?? "Opname ini"} dibuang dan stok sistem tidak diubah. Hitungan yang sudah dimasukkan hilang.`}
        confirmLabel="Batalkan opname"
        icon={<Ban strokeWidth={1.75} />}
        busy={busy}
        onConfirm={() => void run("cancel")}
        onCancel={() => setConfirm(null)}
      />

      {printCat !== undefined &&
        createPortal(
          <div className="report-print" data-testid="report-print">
            <h1>{store?.name ?? "Kasirgesit"}</h1>
            {store?.address && <p>{store.address}</p>}
            <h2>Lembar hitung stok{op ? ` ${op.number}` : ""}</h2>
            <p>Tanggal: {new Intl.DateTimeFormat("id-ID", { dateStyle: "long" }).format(new Date())}{printCat ? `. Kategori: ${printCat}` : ""}</p>
            <p>Tulis jumlah fisik di kolom kanan, lalu masukkan ke aplikasi.</p>
            <table>
              <thead>
                <tr><th>No</th><th>Barcode</th><th>Produk</th><th>Satuan</th><th className="r">Jumlah fisik</th></tr>
              </thead>
              <tbody>
                {printProducts.map((p, n) => (
                  <tr key={p.id}>
                    <td>{n + 1}</td>
                    <td>{p.barcode}</td>
                    <td>{p.name}</td>
                    <td>{p.unit}</td>
                    <td className="r">&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;&nbsp;</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>,
          document.body,
        )}
    </>
  )
}
