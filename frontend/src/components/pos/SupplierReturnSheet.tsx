import { useCallback, useEffect, useState } from "react"
import { createPortal } from "react-dom"
import { useLiveQuery } from "dexie-react-hooks"
import { CircleAlert, Printer } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { Skeleton } from "@/components/ui/skeleton"
import { api } from "@/lib/api"
import { formatDateTime, formatRupiah } from "@/lib/format"
import { REASON_LABEL, RESOLUTION_LABEL, resolutionSentence, type SupplierReturnDetail } from "@/lib/supplierReturn"
import { readStoreProfile } from "@/sync/SyncProvider"

const th = "py-2 pr-3 text-left text-xs font-semibold text-muted-foreground"

/** Detail retur ke supplier (baca-saja) dan cetak. Kontrak: api.md (GET /supplier-returns/{id}). */
export function SupplierReturnSheet({ id, initial, onClose }: { id: string; initial?: SupplierReturnDetail; onClose: () => void }) {
  const store = useLiveQuery(readStoreProfile, [], undefined)
  const [ret, setRet] = useState<SupplierReturnDetail | null>(initial ?? null)
  const [error, setError] = useState<string | null>(null)

  const load = useCallback(async () => {
    try {
      setRet(await api<SupplierReturnDetail>(`/supplier-returns/${id}`))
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
            <SheetTitle className="text-lg font-bold">{ret ? ret.number : "Retur ke supplier"}</SheetTitle>
            <SheetDescription>{ret ? `Supplier ${ret.supplier_name || "tidak dikenal"}` : "Memuat..."}</SheetDescription>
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
                <div><dt className="text-xs font-semibold text-muted-foreground">Penyelesaian</dt><dd>{RESOLUTION_LABEL[ret.resolution]}</dd></div>
                <div><dt className="text-xs font-semibold text-muted-foreground">Referensi</dt><dd>{ret.reference || "-"}</dd></div>
                {ret.note && <div className="col-span-2"><dt className="text-xs font-semibold text-muted-foreground">Catatan</dt><dd>{ret.note}</dd></div>}
              </dl>
              <div className="overflow-x-auto">
                <table className="w-full text-[15px]">
                  <thead>
                    <tr>
                      <th className={th}>Barang</th>
                      <th className={`${th} pl-3 text-right`}>Jumlah</th>
                      <th className={`${th} pl-3`}>Alasan</th>
                      <th className={`${th} pl-3 text-right`}>Nilai</th>
                    </tr>
                  </thead>
                  <tbody>
                    {ret.items.map((i) => (
                      <tr key={i.id} className="border-t align-top">
                        <td className="min-w-32 py-2 pr-3">{i.name}<span className="block text-xs text-muted-foreground">{i.barcode}</span></td>
                        <td className="num whitespace-nowrap py-2 pl-3 text-right">{i.qty} {i.unit}</td>
                        <td className="py-2 pl-3">{REASON_LABEL[i.reason]}</td>
                        <td className="num whitespace-nowrap py-2 pl-3 text-right">{formatRupiah(i.line_total)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <div className="grid gap-1 border-t pt-3">
                <div className="flex items-center justify-between">
                  <span className="font-semibold">Total nilai retur</span>
                  <span className="num text-xl font-extrabold">{formatRupiah(ret.total)}</span>
                </div>
                <p className="text-sm text-muted-foreground">{resolutionSentence(ret.resolution, ret.total, formatRupiah)}.</p>
              </div>
              <div className="grid gap-2 sm:flex sm:justify-end">
                <Button variant="secondary" onClick={() => window.print()}><Printer strokeWidth={1.75} /> Cetak retur</Button>
              </div>
            </div>
          )}
        </SheetContent>
      </Sheet>
      {ret && createPortal(<SupplierReturnPrint ret={ret} storeName={store?.name ?? "Kasirgesit"} address={store?.address ?? ""} />, document.body)}
    </>
  )
}

/** Dokumen retur (A4) untuk supplier. Tersembunyi di layar. */
function SupplierReturnPrint({ ret, storeName, address }: { ret: SupplierReturnDetail; storeName: string; address: string }) {
  return (
    <div className="report-print" data-testid="report-print">
      <h1>{storeName}</h1>
      {address && <p>{address}</p>}
      <h2>Retur barang {ret.number}</h2>
      <p>Tanggal: {formatDateTime(ret.created_at)}</p>
      <p>Kepada supplier: {ret.supplier_name || "-"}</p>
      {ret.reference && <p>Referensi: {ret.reference}</p>}
      <p>Penyelesaian: {RESOLUTION_LABEL[ret.resolution]}</p>
      {ret.note && <p>Catatan: {ret.note}</p>}
      <h3>Barang diretur</h3>
      <table>
        <thead>
          <tr><th>No</th><th>Produk</th><th className="r">Jumlah</th><th>Alasan</th><th className="r">Harga modal</th><th className="r">Nilai</th></tr>
        </thead>
        <tbody>
          {ret.items.map((i, n) => (
            <tr key={i.id}>
              <td>{n + 1}</td>
              <td>{i.name} <small>{i.barcode}</small></td>
              <td className="r">{i.qty} {i.unit}</td>
              <td>{REASON_LABEL[i.reason]}</td>
              <td className="r">{formatRupiah(i.unit_cost)}</td>
              <td className="r">{formatRupiah(i.line_total)}</td>
            </tr>
          ))}
          <tr><td colSpan={5}><b>Total nilai retur</b></td><td className="r"><b>{formatRupiah(ret.total)}</b></td></tr>
        </tbody>
      </table>
      <p>{resolutionSentence(ret.resolution, ret.total, formatRupiah)}.</p>
    </div>
  )
}
