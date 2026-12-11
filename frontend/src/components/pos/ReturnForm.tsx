import { useEffect, useMemo, useRef, useState } from "react"
import { ArrowLeft, CircleAlert, CircleCheck, Minus, Plus, Search, Undo2 } from "lucide-react"
import { toast } from "sonner"

import { ConfirmDialog } from "@/components/pos/ConfirmDialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { api } from "@/lib/api"
import { formatDateTime, formatRupiah } from "@/lib/format"
import { METHOD_LABEL } from "@/lib/reportCsv"
import {
  draftPayload, draftSummary, draftTotal, lineRefund, refundSentence, validateDraft,
  type Draft, type OpenShift, type ReturnDetail, type SaleDetail, type SaleRow,
} from "@/lib/returns"
import { useSync } from "@/sync/SyncProvider"

const NO_SHIFT = "__none__"

/** Buat retur dua langkah: cari struk, lalu pilih barang. Kontrak: api.md (POST /sales/{id}/returns). */
export function ReturnForm({ onClose, onDone }: { onClose: () => void; onDone: (r: ReturnDetail) => void }) {
  const { syncNow } = useSync()
  const [query, setQuery] = useState("")
  const [rows, setRows] = useState<SaleRow[] | null>(null)
  const [sale, setSale] = useState<SaleDetail | null>(null)
  const [draft, setDraft] = useState<Draft>({})
  const [reason, setReason] = useState("")
  const [shifts, setShifts] = useState<OpenShift[]>([])
  const [shiftId, setShiftId] = useState(NO_SHIFT)
  const [busy, setBusy] = useState(false)
  const [confirm, setConfirm] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const returnId = useRef<string>("")

  // Daftar struk: terbaru dulu, atau menurut potongan nomor struk.
  useEffect(() => {
    if (sale) return
    let cancelled = false
    const t = setTimeout(async () => {
      try {
        const qs = new URLSearchParams()
        if (query.trim()) qs.set("q", query.trim())
        const list = await api<SaleRow[]>(`/sales?${qs}`)
        if (!cancelled) {
          setRows(list)
          setError(null)
        }
      } catch (e) {
        if (!cancelled) setError(e instanceof Error ? e.message : "Gagal memuat struk. Coba lagi.")
      }
    }, query ? 300 : 0)
    return () => {
      cancelled = true
      clearTimeout(t)
    }
  }, [query, sale])

  async function choose(row: SaleRow) {
    setError(null)
    try {
      const detail = await api<SaleDetail>(`/sales/${row.id}`)
      const init: Draft = {}
      for (const it of detail.items) init[it.id] = { qty: 0, restock: true }
      setDraft(init)
      setSale(detail)
      returnId.current = crypto.randomUUID() // dipakai ulang bila kirim diulang (idempoten)
      if (detail.method === "cash") {
        const open = await api<OpenShift[]>("/shifts/open")
        setShifts(open)
        setShiftId(open[0]?.id ?? NO_SHIFT)
      }
    } catch (e) {
      setSale(null)
      setError(e instanceof Error ? e.message : "Gagal memuat struk. Coba lagi.")
    }
  }

  const items = useMemo(() => sale?.items ?? [], [sale])
  const total = useMemo(() => draftTotal(items, draft), [items, draft])
  const sum = useMemo(() => draftSummary(items, draft), [items, draft])
  const problem = sale ? validateDraft(items, draft) : null

  const setQty = (id: string, qty: number, max: number) => setDraft((d) => ({ ...d, [id]: { ...d[id], qty: Math.max(0, Math.min(max, qty)) } }))

  async function submit() {
    if (!sale) return
    setBusy(true)
    setError(null)
    try {
      const saved = await api<ReturnDetail>(`/sales/${sale.id}/returns`, {
        method: "POST",
        json: {
          id: returnId.current,
          lines: draftPayload(items, draft),
          reason: reason.trim(),
          ...(sale.method === "cash" && shiftId !== NO_SHIFT ? { shift_id: shiftId } : {}),
        },
      })
      toast.success(`Retur disimpan. ${refundSentence(saved.total, saved.method, formatRupiah)}.`)
      void syncNow() // tarik stok baru ke perangkat ini
      onDone(saved)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal menyimpan retur. Coba lagi.")
      setBusy(false)
    } finally {
      setConfirm(false)
    }
  }

  return (
    <>
      <Sheet open onOpenChange={(o) => !o && !busy && onClose()}>
        <SheetContent side="right" className="gap-0 overflow-y-auto p-4 data-[side=right]:w-full data-[side=right]:sm:max-w-2xl">
          <SheetHeader className="p-0 pb-3">
            <SheetTitle className="text-lg font-bold">Buat retur</SheetTitle>
            <SheetDescription>{sale ? `Struk ${sale.receipt_no}` : "Langkah 1 dari 2: pilih struk yang barangnya dikembalikan."}</SheetDescription>
          </SheetHeader>

          {error && (
            <p role="alert" className="mb-3 flex items-start gap-2 rounded-md bg-accent px-3 py-2 text-sm font-medium text-destructive">
              <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {error}
            </p>
          )}

          {!sale ? (
            <div className="grid gap-3">
              <div className="relative">
                <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
                <Input aria-label="Cari nomor struk" placeholder="Cari nomor struk" className="h-control pl-9" value={query} onChange={(e) => setQuery(e.target.value)} />
              </div>
              <p className="text-xs text-muted-foreground">Struk yang masih belum terkirim dari kasir tidak muncul di sini. Kirim dulu dari perangkat kasir.</p>
              {rows === null ? (
                !error && <Skeleton className="h-32" />
              ) : rows.length === 0 ? (
                <p className="rounded-md border border-dashed px-3 py-6 text-center text-sm text-muted-foreground">Struk tidak ditemukan. Periksa nomor struk atau ubah kata kunci.</p>
              ) : (
                <ul aria-label="Hasil pencarian struk" className="grid gap-1 rounded-md border p-1">
                  {rows.map((r) => (
                    <li key={r.id}>
                      <button
                        type="button"
                        disabled={r.fully_returned}
                        className="flex w-full items-center justify-between gap-3 rounded-sm px-3 py-2 text-left hover:bg-muted disabled:cursor-not-allowed disabled:opacity-60 disabled:hover:bg-transparent"
                        onClick={() => void choose(r)}
                      >
                        <span>
                          <span className="font-semibold">{r.receipt_no}</span>
                          <span className="block text-xs text-muted-foreground">{formatDateTime(r.sold_at)} · {r.cashier_name || "Kasir"} · {METHOD_LABEL[r.method] ?? r.method}</span>
                        </span>
                        <span className="grid justify-items-end gap-1">
                          <span className="num font-semibold">{formatRupiah(r.total)}</span>
                          {r.fully_returned ? <Badge variant="info"><CircleCheck /> Sudah diretur semua</Badge> : r.returned_total > 0 ? <Badge variant="warning">Diretur {formatRupiah(r.returned_total)}</Badge> : null}
                        </span>
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          ) : (
            <div className="grid gap-4">
              <div className="flex flex-wrap items-center justify-between gap-2 rounded-md border px-3 py-2 text-sm">
                <span>
                  <span className="font-semibold">{sale.receipt_no}</span>
                  <span className="block text-xs text-muted-foreground">{formatDateTime(sale.sold_at)} · {sale.cashier_name || "Kasir"} · dibayar {METHOD_LABEL[sale.method] ?? sale.method}</span>
                </span>
                <span className="num font-bold">{formatRupiah(sale.total)}</span>
              </div>

              <ul aria-label="Barang pada struk" className="grid gap-2">
                {items.map((it) => {
                  const d = draft[it.id] ?? { qty: 0, restock: true }
                  const done = it.remaining_qty === 0
                  return (
                    <li key={it.id} className="grid gap-2 rounded-md border p-3">
                      <div className="flex items-start justify-between gap-2">
                        <span className="font-medium">
                          {it.name}
                          <span className="block text-xs font-normal text-muted-foreground">
                            {it.barcode} · dibeli {it.qty}, sudah diretur {it.returned_qty}
                          </span>
                        </span>
                        {done && <Badge variant="info"><CircleCheck /> Sudah habis diretur</Badge>}
                      </div>
                      {!done && (
                        <div className="flex flex-wrap items-center justify-between gap-3">
                          <div className="flex items-center gap-1">
                            <Button type="button" variant="secondary" size="icon" aria-label={`Kurangi jumlah retur ${it.name}`} disabled={busy || d.qty <= 0} onClick={() => setQty(it.id, d.qty - 1, it.remaining_qty)}>
                              <Minus strokeWidth={1.75} />
                            </Button>
                            <span className="num w-10 text-center font-semibold" aria-label={`Jumlah retur ${it.name}: ${d.qty}`}>{d.qty}</span>
                            <Button type="button" variant="secondary" size="icon" aria-label={`Tambah jumlah retur ${it.name}`} disabled={busy || d.qty >= it.remaining_qty} onClick={() => setQty(it.id, d.qty + 1, it.remaining_qty)}>
                              <Plus strokeWidth={1.75} />
                            </Button>
                            <span className="ml-1 text-xs text-muted-foreground">dari {it.remaining_qty}</span>
                          </div>
                          <label className="flex items-center gap-2 text-sm">
                            <Switch aria-label={`Masuk stok ${it.name}`} checked={d.restock} disabled={busy} onCheckedChange={(c) => setDraft((x) => ({ ...x, [it.id]: { ...d, restock: c } }))} />
                            {d.restock ? "Masuk stok" : "Rusak, tidak masuk stok"}
                          </label>
                          <span className="num ml-auto text-sm font-semibold">{d.qty > 0 ? formatRupiah(lineRefund(it, d.qty)) : "-"}</span>
                        </div>
                      )}
                    </li>
                  )
                })}
              </ul>

              <div className="grid gap-1.5">
                <Label htmlFor="ret-reason">Alasan (opsional)</Label>
                <Input id="ret-reason" maxLength={200} value={reason} onChange={(e) => setReason(e.target.value)} />
              </div>

              {sale.method === "cash" && (
                <div className="grid gap-1.5">
                  <Label htmlFor="ret-shift">Kas keluar dari shift</Label>
                  <Select value={shiftId} onValueChange={(v) => setShiftId(v ?? NO_SHIFT)} items={[...shifts.map((s) => ({ value: s.id, label: `${s.cashier_name || "Kasir"} (${s.device_id}), buka ${formatDateTime(s.opened_at)}` })), { value: NO_SHIFT, label: "Tidak dibebankan ke shift" }]}>
                    <SelectTrigger id="ret-shift" className="h-control w-full"><SelectValue /></SelectTrigger>
                    <SelectContent>
                      {shifts.map((s) => (
                        <SelectItem key={s.id} value={s.id}>{s.cashier_name || "Kasir"} ({s.device_id}), buka {formatDateTime(s.opened_at)}</SelectItem>
                      ))}
                      <SelectItem value={NO_SHIFT}>Tidak dibebankan ke shift</SelectItem>
                    </SelectContent>
                  </Select>
                  <p className="text-xs text-muted-foreground">Uang tunai yang dikembalikan dikurangkan dari selisih kas shift ini di laporan.</p>
                </div>
              )}

              <div className="grid gap-1 border-t pt-3">
                <div className="flex items-center justify-between">
                  <span className="font-semibold">Total dikembalikan</span>
                  <span className="num text-xl font-extrabold">{formatRupiah(total)}</span>
                </div>
                <p className="text-sm text-muted-foreground">{refundSentence(total, sale.method, formatRupiah)}.</p>
              </div>

              <div className="flex gap-2 max-sm:flex-col-reverse sm:justify-between">
                <Button type="button" variant="secondary" disabled={busy} onClick={() => { setSale(null); setError(null) }}>
                  <ArrowLeft strokeWidth={1.75} /> Pilih struk lain
                </Button>
                <Button type="button" disabled={busy || !!problem} onClick={() => setConfirm(true)}>
                  <Undo2 strokeWidth={1.75} /> {busy ? "Menyimpan..." : "Proses retur"}
                </Button>
              </div>
              {problem && sum.qty > 0 && <p role="alert" className="text-sm font-medium text-destructive">{problem}</p>}
            </div>
          )}
        </SheetContent>
      </Sheet>

      <ConfirmDialog
        open={confirm}
        title="Proses retur?"
        description={`${sum.qty} barang dari ${sum.lines} baris dikembalikan${sum.damaged > 0 ? `, ${sum.damaged} di antaranya rusak (stok tidak bertambah)` : ""}. ${refundSentence(total, sale?.method ?? "cash", formatRupiah)}. Retur tidak bisa dibatalkan.`}
        confirmLabel="Proses retur"
        icon={<Undo2 strokeWidth={1.75} />}
        busy={busy}
        onConfirm={() => void submit()}
        onCancel={() => setConfirm(false)}
      />
    </>
  )
}
