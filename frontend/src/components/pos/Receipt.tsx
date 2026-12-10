import { createPortal } from "react-dom"

import type { Sale } from "@/db/db"
import { formatRupiah } from "@/lib/format"
import type { Paper } from "@/lib/settings"
import type { StoreProfile } from "@/sync/SyncProvider"

const METHOD: Record<string, string> = { cash: "Tunai", qris: "QRIS", transfer: "Transfer" }

function Row({ left, right, bold }: { left: string; right: string; bold?: boolean }) {
  return (
    <div className={bold ? "receipt-row receipt-bold" : "receipt-row"}>
      <span>{left}</span>
      <span>{right}</span>
    </div>
  )
}

/**
 * Struk untuk window.print(). Disisipkan langsung di <body> (portal) agar CSS cetak
 * bisa menyembunyikan seluruh aplikasi dan hanya mencetak struk. Lihat index.css (.receipt-print).
 */
export function Receipt({
  sale,
  store,
  paper,
  copy,
}: {
  sale: Sale
  store: StoreProfile | null | undefined
  paper: Paper
  /** Cetak ulang: diberi penanda agar salinan tidak dikira struk asli. */
  copy?: boolean
}) {
  const sold = new Date(sale.sold_at).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" })
  const method = sale.payments[0]?.method ?? "cash"

  return createPortal(
    <div className="receipt-print" style={{ width: paper === "80" ? "72mm" : "48mm" }} data-testid="receipt">
      {copy && <div className="receipt-center receipt-bold">*** CETAK ULANG ***</div>}
      <div className="receipt-center receipt-bold">{store?.name ?? "Kasirgesit"}</div>
      {store?.address && <div className="receipt-center">{store.address}</div>}
      <hr />
      <div>No: {sale.receipt_no}</div>
      <div>{sold}</div>
      <div>Kasir: {sale.cashier_name}</div>
      <hr />
      {sale.items.map((it) => (
        <div key={it.product_id} className="receipt-item">
          <div>{it.name}</div>
          <Row left={`${it.qty} x ${formatRupiah(it.unit_price)}`} right={formatRupiah(it.line_total)} />
        </div>
      ))}
      <hr />
      <Row left="Subtotal" right={formatRupiah(sale.subtotal)} />
      {sale.discount > 0 && <Row left="Diskon" right={`-${formatRupiah(sale.discount)}`} />}
      <Row left="Total" right={formatRupiah(sale.total)} bold />
      <Row left={METHOD[method] ?? method} right={formatRupiah(sale.paid)} />
      {sale.change > 0 && <Row left="Kembalian" right={formatRupiah(sale.change)} />}
      <hr />
      <div className="receipt-center">{store?.footer || "Terima kasih"}</div>
      {copy && (
        <div className="receipt-center">
          Dicetak ulang: {new Date().toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" })}
        </div>
      )}
    </div>,
    document.body,
  )
}
