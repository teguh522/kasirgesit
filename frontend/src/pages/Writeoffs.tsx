import { useCallback, useEffect, useState } from "react"
import { CircleAlert, CircleCheck, CircleSlash, Clock, CloudOff, PackageX, Plus, Search } from "lucide-react"
import { toast } from "sonner"

import { Chips } from "@/components/pos/Chips"
import { ConfirmDialog } from "@/components/pos/ConfirmDialog"
import { WriteoffReportForm } from "@/components/pos/WriteoffReportForm"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { Skeleton } from "@/components/ui/skeleton"
import { api } from "@/lib/api"
import { formatDateTime, formatRupiah } from "@/lib/format"
import { effectiveQty, MAX_NOTE, REASON_LABEL, STATUS_LABEL, type Writeoff, type WriteoffList, type WriteoffStatus } from "@/lib/writeoff"
import { useSync } from "@/sync/SyncProvider"

type Filter = WriteoffStatus | "all"
const th = "py-2 pr-4 text-left text-xs font-semibold text-muted-foreground"

export function WriteoffStatusBadge({ status }: { status: WriteoffStatus }) {
  const label = STATUS_LABEL[status]
  if (status === "approved") return <Badge variant="success"><CircleCheck /> {label}</Badge>
  if (status === "rejected") return <Badge variant="danger"><CircleSlash /> {label}</Badge>
  return <Badge variant="warning"><Clock /> {label}</Badge>
}

/** Barang rusak/kedaluwarsa untuk admin: setujui atau tolak laporan kasir, atau catat langsung. Lihat frontend.md (tahap 22). */
export function Writeoffs() {
  const { online, syncNow } = useSync()
  const [filter, setFilter] = useState<Filter>("pending")
  const [query, setQuery] = useState("")
  const [list, setList] = useState<WriteoffList | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [open, setOpen] = useState<Writeoff | null>(null)
  const [direct, setDirect] = useState(false)

  const load = useCallback(async () => {
    try {
      const qs = new URLSearchParams()
      if (filter !== "all") qs.set("status", filter)
      if (query.trim()) qs.set("q", query.trim())
      setList(await api<WriteoffList>(`/writeoffs?${qs}`))
      setError(null)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat laporan. Coba lagi.")
    }
  }, [filter, query])

  useEffect(() => {
    if (!online) return
    const t = setTimeout(() => void load(), query ? 300 : 0)
    return () => clearTimeout(t)
  }, [online, load, query])

  if (!online) {
    return (
      <div className="mx-auto max-w-md py-16 text-center">
        <CloudOff className="mx-auto mb-3 size-8 text-muted-foreground" aria-hidden />
        <h2 className="text-xl font-bold">Barang rusak butuh internet</h2>
        <p className="mt-2 text-muted-foreground">Sambungkan internet, lalu muat ulang halaman ini.</p>
      </div>
    )
  }

  const pending = list?.pending_count ?? 0
  return (
    <div className="mx-auto grid max-w-5xl gap-5">
      <h2 className="sr-only">Barang rusak dan kedaluwarsa</h2>
      <div className="flex flex-wrap items-center gap-3">
        <div className="max-sm:w-full sm:mr-auto">
          <Chips<Filter>
            label="Filter status laporan"
            value={filter}
            onChange={setFilter}
            options={[{ id: "pending", label: `Menunggu (${pending})` }, { id: "approved", label: "Disetujui" }, { id: "rejected", label: "Ditolak" }, { id: "all", label: "Semua" }]}
          />
        </div>
        <Button className="max-sm:w-full" onClick={() => setDirect(true)}>
          <Plus strokeWidth={1.75} /> Catat barang rusak
        </Button>
      </div>
      <div className="relative w-full sm:max-w-xs">
        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
        <Input aria-label="Cari nomor atau produk" placeholder="Cari nomor atau produk" className="h-control pl-9" value={query} onChange={(e) => setQuery(e.target.value)} />
      </div>

      {error && (
        <p role="alert" className="flex items-center gap-2 rounded-md bg-accent px-3 py-2 text-sm font-medium text-destructive">
          <CircleAlert className="size-4 shrink-0" aria-hidden /> {error}
        </p>
      )}

      {list === null ? (
        !error && <Skeleton className="h-40" />
      ) : list.items.length === 0 ? (
        <Card className="shadow-card">
          <CardContent className="py-8 text-center text-muted-foreground">
            {filter === "pending" && !query.trim() ? "Tidak ada laporan yang menunggu. Laporan dari kasir muncul di sini setelah perangkat mereka tersinkron." : "Tidak ada laporan yang cocok. Ubah filter atau kata kunci Anda."}
          </CardContent>
        </Card>
      ) : (
        <Card className="shadow-card">
          <CardContent className="overflow-x-auto pt-4">
            <table className="w-full text-[15px]">
              <thead>
                <tr>
                  <th className={th}>No.</th>
                  <th className={th}>Produk</th>
                  <th className={`${th} text-right`}>Jumlah</th>
                  <th className={th}>Alasan</th>
                  <th className={th}>Pelapor</th>
                  <th className={th}>Status</th>
                  <th className={`${th} text-right`}>Kerugian</th>
                </tr>
              </thead>
              <tbody>
                {list.items.map((w) => (
                  <tr key={w.id} className="cursor-pointer border-t hover:bg-muted/50" onClick={() => setOpen(w)}>
                    <td className="whitespace-nowrap py-2 pr-4">
                      <button type="button" className="font-semibold underline-offset-2 hover:underline" onClick={(e) => { e.stopPropagation(); setOpen(w) }}>{w.number}</button>
                    </td>
                    <td className="min-w-32 py-2 pr-4">{w.name}<span className="block text-xs text-muted-foreground">{w.barcode}</span></td>
                    <td className="num whitespace-nowrap py-2 pr-4 text-right">{effectiveQty(w)} {w.unit}</td>
                    <td className="whitespace-nowrap py-2 pr-4">{REASON_LABEL[w.reason]}</td>
                    <td className="whitespace-nowrap py-2 pr-4">{w.reported_by || "-"}</td>
                    <td className="py-2 pr-4"><WriteoffStatusBadge status={w.status} /></td>
                    <td className="num whitespace-nowrap py-2 pl-4 text-right">{w.status === "approved" ? formatRupiah(w.loss) : "-"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>
      )}

      {open && (
        <WriteoffDecision
          key={open.id}
          w={open}
          onClose={() => setOpen(null)}
          onChanged={() => {
            setOpen(null)
            void load()
            void syncNow() // stok lokal ikut turun setelah disetujui
          }}
        />
      )}
      {direct && (
        <WriteoffReportForm
          mode="direct"
          onClose={() => setDirect(false)}
          onDone={() => {
            setDirect(false)
            void load()
          }}
        />
      )}
    </div>
  )
}

/** Detail laporan. Laporan menunggu bisa disetujui (jumlah boleh dikurangi) atau ditolak (catatan wajib). */
function WriteoffDecision({ w, onClose, onChanged }: { w: Writeoff; onClose: () => void; onChanged: () => void }) {
  const [qty, setQty] = useState(w.qty)
  const [note, setNote] = useState("")
  const [confirm, setConfirm] = useState<"approve" | "reject" | null>(null)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const pending = w.status === "pending"
  const preview = qty * (w.unit_cost || 0)

  async function decide(action: "approve" | "reject") {
    setBusy(true)
    setError(null)
    try {
      await api<Writeoff>(`/writeoffs/${w.id}/${action}`, { method: "POST", json: action === "approve" ? { qty, note: note.trim() } : { note: note.trim() } })
      toast.success(action === "approve" ? `${w.number} disetujui. Stok berkurang.` : `${w.number} ditolak.`)
      onChanged()
    } catch (e) {
      setConfirm(null)
      setError(e instanceof Error ? e.message : "Gagal menyimpan keputusan. Coba lagi.")
      setBusy(false)
    }
  }

  function ask(action: "approve" | "reject") {
    if (action === "approve" && (!Number.isInteger(qty) || qty < 1 || qty > w.qty)) return setError(`Jumlah disetujui harus 1 sampai ${w.qty}.`)
    if (action === "reject" && !note.trim()) return setError("Tulis alasan penolakan agar pelapor tahu.")
    setError(null)
    setConfirm(action)
  }

  return (
    <>
      <Sheet open onOpenChange={(o) => !o && !busy && onClose()}>
        <SheetContent side="right" className="gap-0 overflow-y-auto p-4 data-[side=right]:w-full data-[side=right]:sm:max-w-md">
          <SheetHeader className="p-0 pb-3">
            <SheetTitle className="flex flex-wrap items-center gap-2 text-lg font-bold">{w.number} <WriteoffStatusBadge status={w.status} /></SheetTitle>
            <SheetDescription>{w.name}</SheetDescription>
          </SheetHeader>
          <div className="grid gap-4">
            <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
              <div><dt className="text-xs font-semibold text-muted-foreground">Dilaporkan</dt><dd>{formatDateTime(w.reported_at)}</dd></div>
              <div><dt className="text-xs font-semibold text-muted-foreground">Pelapor</dt><dd>{w.reported_by || "-"}</dd></div>
              <div><dt className="text-xs font-semibold text-muted-foreground">Jumlah dilaporkan</dt><dd>{w.qty} {w.unit}</dd></div>
              <div><dt className="text-xs font-semibold text-muted-foreground">Alasan</dt><dd>{REASON_LABEL[w.reason]}</dd></div>
              {w.note && <div className="col-span-2"><dt className="text-xs font-semibold text-muted-foreground">Catatan pelapor</dt><dd>{w.note}</dd></div>}
              {!pending && (
                <>
                  <div><dt className="text-xs font-semibold text-muted-foreground">Diputuskan oleh</dt><dd>{w.decided_by || "-"}</dd></div>
                  <div><dt className="text-xs font-semibold text-muted-foreground">Waktu</dt><dd>{w.decided_at ? formatDateTime(w.decided_at) : "-"}</dd></div>
                  {w.status === "approved" && (
                    <>
                      <div><dt className="text-xs font-semibold text-muted-foreground">Jumlah disetujui</dt><dd>{w.approved_qty} {w.unit}</dd></div>
                      <div><dt className="text-xs font-semibold text-muted-foreground">Kerugian ({formatRupiah(w.unit_cost)} per {w.unit})</dt><dd className="num font-semibold">{formatRupiah(w.loss)}</dd></div>
                    </>
                  )}
                  {w.decision_note && <div className="col-span-2"><dt className="text-xs font-semibold text-muted-foreground">Catatan keputusan</dt><dd>{w.decision_note}</dd></div>}
                </>
              )}
            </dl>

            {pending && (
              <div className="grid gap-4 border-t pt-4">
                <div className="grid gap-1.5">
                  <Label htmlFor="wd-qty">Jumlah yang disetujui (maks. {w.qty})</Label>
                  <Input id="wd-qty" inputMode="numeric" className="num h-control" value={qty ? String(qty) : ""} onChange={(e) => setQty(Number(e.target.value.replace(/\D/g, "")))} />
                </div>
                <div className="grid gap-1.5">
                  <Label htmlFor="wd-note">Catatan (wajib bila menolak)</Label>
                  <Input id="wd-note" maxLength={MAX_NOTE} value={note} onChange={(e) => setNote(e.target.value)} />
                </div>
                {error && (
                  <p role="alert" className="flex items-start gap-2 text-sm font-medium text-destructive">
                    <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {error}
                  </p>
                )}
                <div className="flex gap-2 max-sm:flex-col sm:justify-end">
                  <Button type="button" variant="destructive" onClick={() => ask("reject")} disabled={busy}>
                    <CircleSlash strokeWidth={1.75} /> Tolak laporan
                  </Button>
                  <Button type="button" onClick={() => ask("approve")} disabled={busy}>
                    <PackageX strokeWidth={1.75} /> Setujui dan kurangi stok
                  </Button>
                </div>
              </div>
            )}
          </div>
        </SheetContent>
      </Sheet>
      <ConfirmDialog
        open={confirm !== null}
        title={confirm === "approve" ? "Setujui dan kurangi stok?" : "Tolak laporan ini?"}
        description={
          confirm === "approve"
            ? `Stok ${w.name} berkurang ${qty} ${w.unit}. Nilai kerugian dihitung dari harga beli saat ini (perkiraan ${preview > 0 ? formatRupiah(preview) : "dihitung server"}). Keputusan tidak bisa dibatalkan.`
            : `Laporan ${w.number} ditolak dan stok tidak berubah. Alasan: ${note.trim()}.`
        }
        confirmLabel={confirm === "approve" ? "Setujui dan kurangi stok" : "Tolak laporan"}
        icon={confirm === "approve" ? <PackageX strokeWidth={1.75} /> : <CircleSlash strokeWidth={1.75} />}
        busy={busy}
        onConfirm={() => confirm && void decide(confirm)}
        onCancel={() => setConfirm(null)}
      />
    </>
  )
}
