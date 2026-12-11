import { useCallback, useEffect, useState } from "react"
import { createPortal } from "react-dom"
import { useLiveQuery } from "dexie-react-hooks"
import { Ban, CircleAlert, CircleCheck, CircleSlash, Clock, FileText, PackageCheck, Pencil, Printer, Send, Truck } from "lucide-react"
import { toast } from "sonner"

import { ConfirmDialog } from "@/components/pos/ConfirmDialog"
import { ReceiveDialog } from "@/components/pos/ReceiveDialog"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Sheet, SheetContent, SheetDescription, SheetHeader, SheetTitle } from "@/components/ui/sheet"
import { Skeleton } from "@/components/ui/skeleton"
import { api } from "@/lib/api"
import { formatDateTime, formatRupiah } from "@/lib/format"
import { actionsFor, PO_STATUS_LABEL, type PODetail, type POStatus, type Supplier } from "@/lib/purchasing"
import { readStoreProfile, useSync } from "@/sync/SyncProvider"

export function POStatusBadge({ status }: { status: POStatus }) {
  const label = PO_STATUS_LABEL[status]
  switch (status) {
    case "draft":
      return <Badge variant="info"><FileText /> {label}</Badge>
    case "ordered":
      return <Badge variant="info"><Send /> {label}</Badge>
    case "partial":
      return <Badge variant="warning"><Clock /> {label}</Badge>
    case "received":
      return <Badge variant="success"><CircleCheck /> {label}</Badge>
    default:
      return <Badge variant="danger"><CircleSlash /> {label}</Badge>
  }
}

const longDate = (v: string) => new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric" }).format(new Date(`${v}T00:00:00`))

type Confirm = "cancel" | "close" | "order" | null

/** Detail PO dan aksinya menurut status. Kontrak: api.md (bagian Pesanan pembelian). */
export function PurchaseOrderSheet({
  id, suppliers, onClose, onChanged, onEdit,
}: { id: string; suppliers: Supplier[]; onClose: () => void; onChanged: () => void; onEdit: (po: PODetail) => void }) {
  const { syncNow } = useSync()
  const store = useLiveQuery(readStoreProfile, [], undefined)
  const [po, setPo] = useState<PODetail | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [confirm, setConfirm] = useState<Confirm>(null)
  const [receiving, setReceiving] = useState(false)

  const load = useCallback(async () => {
    try {
      setPo(await api<PODetail>(`/purchase-orders/${id}`))
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat PO. Coba lagi.")
    }
  }, [id])
  useEffect(() => {
    void load()
  }, [load])

  async function run(action: "order" | "close" | "cancel") {
    setBusy(true)
    setError(null)
    try {
      setPo(await api<PODetail>(`/purchase-orders/${id}/${action}`, { method: "POST" }))
      toast.success({ order: "PO dipesan ke supplier.", close: "PO diselesaikan.", cancel: "PO dibatalkan." }[action])
      onChanged()
    } catch (e) {
      setError(e instanceof Error ? e.message : "Aksi gagal. Coba lagi.")
      void load()
    } finally {
      setBusy(false)
      setConfirm(null)
    }
  }

  const a = po ? actionsFor(po.status) : null
  const supplier = po ? suppliers.find((s) => s.id === po.supplier_id) : undefined

  return (
    <>
      <Sheet open onOpenChange={(o) => !o && !busy && onClose()}>
        <SheetContent side="right" className="gap-0 overflow-y-auto p-4 data-[side=right]:w-full data-[side=right]:sm:max-w-xl">
          <SheetHeader className="p-0 pb-3">
            <SheetTitle className="flex flex-wrap items-center gap-2 text-lg font-bold">
              {po ? po.number : "Pesanan pembelian"} {po && <POStatusBadge status={po.status} />}
            </SheetTitle>
            <SheetDescription>{po ? po.supplier_name : "Memuat..."}</SheetDescription>
          </SheetHeader>

          {error && (
            <p role="alert" className="mb-3 flex items-start gap-2 rounded-md bg-accent px-3 py-2 text-sm font-medium text-destructive">
              <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden /> {error}
            </p>
          )}
          {!po ? (
            !error && <Skeleton className="h-40" />
          ) : (
            <div className="grid gap-4">
              <dl className="grid grid-cols-2 gap-x-4 gap-y-2 text-sm">
                <div><dt className="text-xs font-semibold text-muted-foreground">Dibuat</dt><dd>{formatDateTime(po.created_at)}{po.created_by ? ` oleh ${po.created_by}` : ""}</dd></div>
                <div><dt className="text-xs font-semibold text-muted-foreground">Dipesan</dt><dd>{po.ordered_at ? formatDateTime(po.ordered_at) : "Belum"}</dd></div>
                <div><dt className="text-xs font-semibold text-muted-foreground">Perkiraan tiba</dt><dd>{po.expected_date ? longDate(po.expected_date) : "-"}</dd></div>
                <div><dt className="text-xs font-semibold text-muted-foreground">Telepon supplier</dt><dd>{supplier?.phone || "-"}</dd></div>
                {po.note && <div className="col-span-2"><dt className="text-xs font-semibold text-muted-foreground">Catatan</dt><dd>{po.note}</dd></div>}
              </dl>

              <div className="overflow-x-auto">
                <table className="w-full text-[15px]">
                  <thead>
                    <tr>
                      <th className="py-2 pr-3 text-left text-xs font-semibold text-muted-foreground">Barang</th>
                      <th className="py-2 pl-3 text-right text-xs font-semibold text-muted-foreground">Diterima</th>
                      <th className="py-2 pl-3 text-right text-xs font-semibold text-muted-foreground">Harga</th>
                      <th className="py-2 pl-3 text-right text-xs font-semibold text-muted-foreground">Subtotal</th>
                    </tr>
                  </thead>
                  <tbody>
                    {po.items.map((i) => (
                      <tr key={i.id} className="border-t align-top">
                        <td className="min-w-32 py-2 pr-3">{i.name}<span className="block text-xs text-muted-foreground">{i.barcode}</span></td>
                        <td className="num whitespace-nowrap py-2 pl-3 text-right">{i.qty_received}/{i.qty_ordered} {i.unit}</td>
                        <td className="num whitespace-nowrap py-2 pl-3 text-right">{formatRupiah(i.unit_cost)}</td>
                        <td className="num whitespace-nowrap py-2 pl-3 text-right">{formatRupiah(i.line_total)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              <div className="flex items-center justify-between border-t pt-3">
                <span className="font-semibold">Total</span>
                <span className="num text-xl font-extrabold">{formatRupiah(po.total)}</span>
              </div>

              <div className="grid gap-2 sm:flex sm:flex-wrap sm:justify-end">
                {a?.order && <Button disabled={busy} onClick={() => setConfirm("order")}><Send strokeWidth={1.75} /> Pesan ke supplier</Button>}
                {a?.receive && <Button disabled={busy} onClick={() => setReceiving(true)}><PackageCheck strokeWidth={1.75} /> Terima barang</Button>}
                {a?.edit && <Button variant="secondary" disabled={busy} onClick={() => onEdit(po)}><Pencil strokeWidth={1.75} /> Ubah</Button>}
                {a?.print && <Button variant="secondary" disabled={busy} onClick={() => window.print()}><Printer strokeWidth={1.75} /> Cetak PO</Button>}
                {a?.close && <Button variant="destructive" disabled={busy} onClick={() => setConfirm("close")}><Truck strokeWidth={1.75} /> Selesaikan</Button>}
                {a?.cancel && <Button variant="destructive" disabled={busy} onClick={() => setConfirm("cancel")}><Ban strokeWidth={1.75} /> Batalkan PO</Button>}
              </div>
            </div>
          )}
        </SheetContent>
      </Sheet>

      <ConfirmDialog
        open={confirm === "cancel"}
        title="Batalkan PO?"
        description={`${po?.number ?? "PO ini"} dibatalkan dan tidak bisa dipulihkan. Buat PO baru bila Anda masih butuh barangnya.`}
        confirmLabel="Batalkan PO"
        icon={<Ban strokeWidth={1.75} />}
        busy={busy}
        onConfirm={() => void run("cancel")}
        onCancel={() => setConfirm(null)}
      />
      <ConfirmDialog
        open={confirm === "close"}
        title="Selesaikan PO?"
        description="Sisa barang yang belum datang dianggap tidak akan dikirim. Stok yang sudah diterima tetap tercatat, dan PO tidak bisa menerima barang lagi."
        confirmLabel="Selesaikan PO"
        icon={<Truck strokeWidth={1.75} />}
        busy={busy}
        onConfirm={() => void run("close")}
        onCancel={() => setConfirm(null)}
      />
      <ConfirmDialog
        open={confirm === "order"}
        title="Pesan ke supplier?"
        description="Setelah dipesan, isi PO terkunci dan tidak bisa diubah. Cetak PO untuk dikirim ke supplier."
        confirmLabel="Pesan ke supplier"
        icon={<Send strokeWidth={1.75} />}
        busy={busy}
        onConfirm={() => void run("order")}
        onCancel={() => setConfirm(null)}
      />

      {receiving && po && (
        <ReceiveDialog
          po={po}
          onClose={() => setReceiving(false)}
          onDone={(saved) => {
            setPo(saved)
            setReceiving(false)
            onChanged()
            void syncNow() // tarik stok dan harga beli baru ke perangkat ini
          }}
        />
      )}

      {po && createPortal(<POPrint po={po} supplier={supplier} storeName={store?.name ?? "Kasirgesit"} address={store?.address ?? ""} />, document.body)}
    </>
  )
}

/** Tata letak cetak A4 untuk PO (dikirim ke supplier). Tersembunyi di layar. */
function POPrint({ po, supplier, storeName, address }: { po: PODetail; supplier?: Supplier; storeName: string; address: string }) {
  return (
    <div className="report-print" data-testid="report-print">
      <h1>{storeName}</h1>
      {address && <p>{address}</p>}
      <h2>Pesanan pembelian {po.number}</h2>
      <p>Tanggal: {formatDateTime(po.ordered_at ?? po.created_at)}</p>
      {po.expected_date && <p>Perkiraan tiba: {longDate(po.expected_date)}</p>}
      <h3>Supplier</h3>
      <p><b>{po.supplier_name}</b></p>
      {supplier?.address && <p>{supplier.address}</p>}
      {supplier?.phone && <p>Telepon: {supplier.phone}</p>}
      <h3>Barang</h3>
      <table>
        <thead>
          <tr><th>No</th><th>Produk</th><th className="r">Jumlah</th><th>Satuan</th><th className="r">Harga</th><th className="r">Subtotal</th></tr>
        </thead>
        <tbody>
          {po.items.map((i, n) => (
            <tr key={i.id}>
              <td>{n + 1}</td>
              <td>{i.name} <small>{i.barcode}</small></td>
              <td className="r">{i.qty_ordered}</td>
              <td>{i.unit}</td>
              <td className="r">{formatRupiah(i.unit_cost)}</td>
              <td className="r">{formatRupiah(i.line_total)}</td>
            </tr>
          ))}
          <tr><td colSpan={5}><b>Total</b></td><td className="r"><b>{formatRupiah(po.total)}</b></td></tr>
        </tbody>
      </table>
      {po.note && <p>Catatan: {po.note}</p>}
    </div>
  )
}
