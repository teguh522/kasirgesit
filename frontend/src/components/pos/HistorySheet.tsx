import { useState } from "react"
import { useLiveQuery } from "dexie-react-hooks"
import { CircleAlert, CircleCheck, Clock, Printer, Search } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { db, type Sale } from "@/db/db"
import { formatRupiah } from "@/lib/format"
import { HISTORY_LIMIT, historyMatcher } from "@/lib/history"
import { cn } from "@/lib/utils"

const METHOD: Record<string, string> = { cash: "Tunai", qris: "QRIS", transfer: "Transfer" }

function SyncBadge({ status }: { status: Sale["sync_status"] }) {
  if (status === "synced")
    return (
      <Badge variant="success">
        <CircleCheck /> Terkirim
      </Badge>
    )
  if (status === "failed")
    return (
      <Badge variant="danger">
        <CircleAlert /> Gagal dikirim
      </Badge>
    )
  return (
    <Badge variant="info">
      <Clock /> Belum terkirim
    </Badge>
  )
}

interface Props {
  open: boolean
  onClose: () => void
  onReprint: (sale: Sale) => void
}

/** Riwayat transaksi di perangkat ini + cetak ulang struk. Lihat frontend.md. */
export function HistorySheet({ open, onClose, onReprint }: Props) {
  const [query, setQuery] = useState("")
  const [todayOnly, setTodayOnly] = useState(true)

  const sales = useLiveQuery(
    () => {
      if (!open) return Promise.resolve([] as Sale[])
      const match = historyMatcher({ query, todayOnly, now: new Date() })
      return db.sales.orderBy("sold_at").reverse().filter(match).limit(HISTORY_LIMIT).toArray()
    },
    [open, query, todayOnly],
    undefined,
  )

  return (
    <Sheet open={open} onOpenChange={(o) => !o && onClose()}>
      <SheetContent side="right" className="w-full gap-0 p-4 sm:max-w-md">
        <SheetHeader className="p-0 pb-3">
          <SheetTitle className="text-lg font-bold">Riwayat transaksi</SheetTitle>
          <SheetDescription>Transaksi di perangkat ini. Cetak ulang menandai struk sebagai salinan.</SheetDescription>
        </SheetHeader>

        <div className="relative mb-3">
          <Search className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
          <Input aria-label="Cari nomor struk" placeholder="Cari nomor struk" value={query} onChange={(e) => setQuery(e.target.value)} className="pl-9" />
        </div>
        <div className="mb-3 flex gap-2" role="group" aria-label="Rentang waktu">
          {[
            { id: true, label: "Hari ini" },
            { id: false, label: "Semua" },
          ].map((o) => (
            <button
              key={o.label}
              type="button"
              aria-pressed={todayOnly === o.id}
              onClick={() => setTodayOnly(o.id)}
              className={cn(
                "h-10 rounded-full border px-4 text-sm font-semibold transition-colors duration-150",
                todayOnly === o.id ? "border-primary-text bg-accent text-accent-foreground" : "border-input bg-card hover:bg-muted",
              )}
            >
              {o.label}
            </button>
          ))}
        </div>

        {sales === undefined ? null : sales.length === 0 ? (
          <p className="py-10 text-center text-muted-foreground">{query || !todayOnly ? "Transaksi tidak ditemukan." : "Belum ada transaksi hari ini."}</p>
        ) : (
          <ul className="grid gap-2 overflow-y-auto" aria-label="Daftar transaksi">
            {sales.map((s) => (
              <li key={s.id} className="grid gap-2 rounded-lg border bg-card p-3 shadow-card">
                <div className="flex items-baseline justify-between gap-2">
                  <span className="num text-sm font-semibold">{s.receipt_no}</span>
                  <span className="font-bold num">{formatRupiah(s.total)}</span>
                </div>
                <div className="text-xs font-medium text-muted-foreground">
                  {new Date(s.sold_at).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" })} · {s.cashier_name} ·{" "}
                  {METHOD[s.payments[0]?.method ?? "cash"]}
                </div>
                <div className="line-clamp-2 text-sm">{s.items.map((i) => `${i.qty}× ${i.name}`).join(", ")}</div>
                <div className="flex items-center justify-between gap-2">
                  <SyncBadge status={s.sync_status} />
                  <Button size="sm" variant="secondary" onClick={() => onReprint(s)} aria-label={`Cetak ulang ${s.receipt_no}`}>
                    <Printer className="size-4" strokeWidth={1.75} /> Cetak ulang
                  </Button>
                </div>
              </li>
            ))}
          </ul>
        )}
        {sales && sales.length === HISTORY_LIMIT && (
          <p className="pt-3 text-center text-xs text-muted-foreground">Menampilkan {HISTORY_LIMIT} transaksi terbaru. Cari nomor struk untuk yang lebih lama.</p>
        )}
      </SheetContent>
    </Sheet>
  )
}
