import { useCallback, useEffect, useState } from "react"
import { createPortal } from "react-dom"
import { useLiveQuery } from "dexie-react-hooks"
import { CircleAlert, CircleCheck, PackageX, Printer } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { Skeleton } from "@/components/ui/skeleton"
import { api } from "@/lib/api"
import { formatDateTime, formatRupiah } from "@/lib/format"
import { METHOD_LABEL } from "@/lib/reportCsv"
import { refundSentence, type ReturnDetail } from "@/lib/returns"
import { readStoreProfile } from "@/sync/SyncProvider"

export function StockBadge({ restock }: { restock: boolean }) {
  return restock ? <Badge variant="success"><CircleCheck /> Masuk stok</Badge> : <Badge variant="warning"><PackageX /> Rusak</Badge>
}

/** Detail retur (baca-saja) dan cetak bukti retur. Kontrak: api.md (GET /returns/{id}). */
export function ReturnSheet({ id, initial, onClose }: { id: string; initial?: ReturnDetail; onClose: () => void }) {
  const store = useLiveQuery(readStoreProfile, [], undefined)
  const [ret, setRet] = useState<ReturnDetail | null>(initial ?? null)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    try {
      setRet(await api<ReturnDetail>(`/returns/${id}`))
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat retur. Coba lagi.")
    }
  }, [id])
  useEffect(() => {
    if (!initial) void load()
  }, [initial, load])

  return (
    <>
      <Sheet open onOpenChange={(o) => !o && onClose()}>
        <SheetContent side="right" className="gap-0 overflow-y-auto p-4 data-[side=right]:w-full data-[side=right]:sm:max-w-xl">
          <SheetHeader className="p-0 pb-3">
            <SheetTitle className="text-lg font-bold">{ret ? ret.number : "Retur"}</SheetTitle>
            <SheetDescription>{ret ? `Struk asal ${ret.receipt_no}` : "Memuat..."}</SheetDescription>
          </SheetHeader>
          {error && (
            <p role="alert" className="mb-3 flex items-start gap-2 rounded-md bg-accent px-3 py-2 text-sm font-medium text-destructive">
              <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {error}
            </p>
          )}
          {!ret ? (
            !error && <Skeleton className="h-40" />
          ) : (
            <div className="grid gap-4">
              <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
                <div><dt className="text-xs font-semibold text-muted-foreground">Tanggal retur</dt><dd>{formatDateTime(ret.created_at)}</dd></div>
                <div><dt className="text-xs font-semibold text-muted-foreground">Diproses oleh</dt><dd>{ret.created_by || "-"}</dd></div>
                <div><dt className="text-xs font-semibold text-muted-foreground">Metode pengembalian</dt><dd>{METHOD_LABEL[ret.method] ?? ret.method}</dd></div>
                {ret.reason && <div className="col-span-2"><dt className="text-xs font-semibold text-muted-foreground">Alasan</dt><dd>{ret.reason}</dd></div>}
              </dl>
              <div className="overflow-x-auto">
                <table className="w-full text-[15px]">
                  <thead>
                    <tr>
                      <th className="py-2 pr-3 text-left text-xs font-semibold text-muted-foreground">Barang</th>
                      <th className="py-2 pl-3 text-right text-xs font-semibold text-muted-foreground">Jumlah</th>
                      <th className="py-2 pl-3 text-left text-xs font-semibold text-muted-foreground">Kondisi</th>
                      <th className="py-2 pl-3 text-right text-xs font-semibold text-muted-foreground">Nilai</th>
                    </tr>
                  </thead>
                  <tbody>
                    {ret.items.map((i) => (
                      <tr key={i.sale_item_id} className="border-t align-top">
                        <td className="min-w-32 py-2 pr-3">{i.name}<span className="block text-xs text-muted-foreground">{i.barcode}</span></td>
                        <td className="num whitespace-nowrap py-2 pl-3 text-right">{i.qty}</td>
                        <td className="py-2 pl-3"><StockBadge restock={i.restock} /></td>
                        <td className="num whitespace-nowrap py-2 pl-3 text-right">{formatRupiah(i.amount)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <div className="grid gap-1 border-t pt-3">
                <div className="flex items-center justify-between">
                  <span className="font-semibold">Total dikembalikan</span>
                  <span className="num text-xl font-extrabold">{formatRupiah(ret.total)}</span>
                </div>
                <p className="text-sm text-muted-foreground">{refundSentence(ret.total, ret.method, formatRupiah)}.</p>
              </div>
              <div className="grid gap-2 sm:flex sm:justify-end">
                <Button variant="secondary" onClick={() => window.print()}><Printer strokeWidth={1.75} /> Cetak bukti retur</Button>
              </div>
            </div>
          )}
        </SheetContent>
      </Sheet>
      {ret && createPortal(<ReturnPrint ret={ret} storeName={store?.name ?? "Kasirgesit"} address={store?.address ?? ""} />, document.body)}
    </>
  )
}

/** Bukti retur (A4) untuk pelanggan. Tersembunyi di layar. */
function ReturnPrint({ ret, storeName, address }: { ret: ReturnDetail; storeName: string; address: string }) {
  return (
    <div className="report-print" data-testid="report-print">
      <h1>{storeName}</h1>
      {address && <p>{address}</p>}
      <h2>Bukti retur {ret.number}</h2>
      <p>Tanggal: {formatDateTime(ret.created_at)}</p>
      <p>Struk asal: {ret.receipt_no}</p>
      {ret.reason && <p>Alasan: {ret.reason}</p>}
      <h3>Barang dikembalikan</h3>
      <table>
        <thead>
          <tr><th>No</th><th>Produk</th><th className="r">Jumlah</th><th>Kondisi</th><th className="r">Nilai</th></tr>
        </thead>
        <tbody>
          {ret.items.map((i, n) => (
            <tr key={i.sale_item_id}>
              <td>{n + 1}</td>
              <td>{i.name} <small>{i.barcode}</small></td>
              <td className="r">{i.qty}</td>
              <td>{i.restock ? "Masuk stok" : "Rusak"}</td>
              <td className="r">{formatRupiah(i.amount)}</td>
            </tr>
          ))}
          <tr><td colSpan={4}><b>Total dikembalikan</b></td><td className="r"><b>{formatRupiah(ret.total)}</b></td></tr>
        </tbody>
      </table>
      <p>{refundSentence(ret.total, ret.method, formatRupiah)}.</p>
    </div>
  )
}
