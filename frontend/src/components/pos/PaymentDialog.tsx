import { useEffect, useRef, useState } from "react"
import { Banknote, CircleAlert, CircleCheck, Landmark, Printer, QrCode } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Switch } from "@/components/ui/switch"
import { Label } from "@/components/ui/label"
import { RupiahInput } from "@/components/pos/RupiahInput"
import type { PaymentMethod, Sale } from "@/db/db"
import { cashSuggestions } from "@/lib/cart"
import { formatRupiah } from "@/lib/format"
import { cn } from "@/lib/utils"

interface Props {
  total: number
  onClose: () => void
  onPay: (method: PaymentMethod, paid: number) => Promise<Sale>
  onPrint: (sale: Sale) => void
  /** Dipanggil saat dialog ditutup setelah transaksi tersimpan (mulai transaksi baru). */
  onFinish: () => void
}

const METHODS: { id: PaymentMethod; label: string; icon: typeof Banknote }[] = [
  { id: "cash", label: "Tunai", icon: Banknote },
  { id: "qris", label: "QRIS", icon: QrCode },
  { id: "transfer", label: "Transfer", icon: Landmark },
]

const AUTOPRINT_KEY = "kg.autoprint"

export function PaymentDialog({ total, onClose, onPay, onPrint, onFinish }: Props) {
  const [method, setMethod] = useState<PaymentMethod>("cash")
  const [paid, setPaid] = useState(0)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [sale, setSale] = useState<Sale | null>(null)

  const [autoPrint, setAutoPrint] = useState(() => localStorage.getItem(AUTOPRINT_KEY) === "1")

  const short = method === "cash" && paid < total
  const shortBy = total - paid

  async function confirm(printNow = autoPrint) {
    if (busy || short) return
    setError(null)
    setBusy(true)
    try {
      const saved = await onPay(method, paid)
      setSale(saved)
      if (printNow) onPrint(saved)
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal menyimpan transaksi. Coba lagi.")
    } finally {
      setBusy(false)
    }
  }

  // Pintasan dialog dipasang di window agar jalan walau fokus belum di dalam dialog.
  const latest = useRef({ confirm, sale, onPrint })
  useEffect(() => {
    latest.current = { confirm, sale, onPrint }
  })
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.repeat || e.ctrlKey || e.metaKey || e.altKey) return
      const { confirm, sale, onPrint } = latest.current
      const tag = (e.target as HTMLElement | null)?.tagName
      if (sale) {
        if (e.key === "F8" || ((e.key === "p" || e.key === "P") && tag !== "INPUT")) {
          e.preventDefault()
          onPrint(sale)
        }
        return
      }
      if (e.key === "F9" || (e.key === "Enter" && tag !== "BUTTON")) {
        e.preventDefault()
        void confirm()
      } else if (e.key === "F10") {
        e.preventDefault()
        void confirm(true)
      }
    }
    window.addEventListener("keydown", onKey)
    return () => window.removeEventListener("keydown", onKey)
  }, [])

  if (sale) {
    return (
      <Dialog open onOpenChange={(o) => !o && onFinish()}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              Pembayaran selesai
              <Badge variant="success">
                <CircleCheck /> Lunas
              </Badge>
            </DialogTitle>
            <DialogDescription>No. struk {sale.receipt_no}</DialogDescription>
          </DialogHeader>
          <dl className="grid gap-3">
            <div className="flex items-baseline justify-between">
              <dt className="text-muted-foreground">Total</dt>
              <dd className="font-bold num">{formatRupiah(sale.total)}</dd>
            </div>
            {sale.payments[0]?.method === "cash" && (
              <>
                <div className="flex items-baseline justify-between">
                  <dt className="text-muted-foreground">Uang diterima</dt>
                  <dd className="font-semibold num">{formatRupiah(sale.paid)}</dd>
                </div>
                <div className="flex items-baseline justify-between rounded-md bg-muted p-3">
                  <dt className="font-bold">Kembalian</dt>
                  <dd className="text-[32px] font-extrabold leading-10 num" data-testid="change">
                    {formatRupiah(sale.change)}
                  </dd>
                </div>
              </>
            )}
          </dl>
          <DialogFooter>
            <Button variant="secondary" size="lg" onClick={() => onPrint(sale)}>
              <Printer strokeWidth={1.75} /> Cetak struk (P)
            </Button>
            <Button size="lg" autoFocus onClick={onFinish}>
              Transaksi baru (Enter)
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    )
  }

  return (
    <Dialog open onOpenChange={(o) => !o && !busy && onClose()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Bayar</DialogTitle>
          <DialogDescription>Pilih metode pembayaran.</DialogDescription>
        </DialogHeader>

        <div className="flex items-baseline justify-between rounded-md bg-muted p-3">
          <span className="font-bold">Total bayar</span>
          <span className="text-[32px] font-extrabold leading-10 num">{formatRupiah(total)}</span>
        </div>

        <div role="group" aria-label="Metode pembayaran" className="grid grid-cols-3 gap-2">
          {METHODS.map((m) => (
            <button
              key={m.id}
              type="button"
              aria-pressed={method === m.id}
              onClick={() => {
                setMethod(m.id)
                setError(null)
              }}
              className={cn(
                "flex min-h-touch flex-col items-center justify-center gap-1 rounded-md border text-sm font-semibold transition-colors duration-150",
                method === m.id ? "border-primary-text bg-accent text-accent-foreground" : "border-input bg-card hover:bg-muted",
              )}
            >
              <m.icon className="size-5" strokeWidth={1.75} aria-hidden />
              {m.label}
            </button>
          ))}
        </div>

        {method === "cash" ? (
          <div className="grid gap-3">
            <div className="grid gap-1.5">
              <Label htmlFor="paid">Uang diterima</Label>
              <RupiahInput id="paid" value={paid} onChange={setPaid} autoFocus className="h-touch text-lg" />
            </div>
            <div className="flex flex-wrap gap-2">
              {cashSuggestions(total).map((n) => (
                <Button key={n} variant="secondary" onClick={() => setPaid(n)}>
                  {n === total ? "Uang pas" : formatRupiah(n)}
                </Button>
              ))}
            </div>
            {paid > 0 && !short && (
              <div className="flex items-baseline justify-between">
                <span className="text-muted-foreground">Kembalian</span>
                <span className="font-bold num">{formatRupiah(paid - total)}</span>
              </div>
            )}
            {paid > 0 && short && (
              <p role="status" className="text-sm font-medium text-destructive">
                Uang diterima kurang {formatRupiah(shortBy)}.
              </p>
            )}
          </div>
        ) : (
          <p className="text-muted-foreground">
            Pastikan pembayaran {formatRupiah(total)} sudah masuk, lalu tandai lunas.
          </p>
        )}

        {error && (
          <div role="alert" className="flex gap-2 rounded-md bg-accent p-3 text-sm font-medium text-destructive">
            <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
            <span>{error}</span>
          </div>
        )}

        <div className="flex items-center justify-between gap-3">
          <Label htmlFor="autoprint" className="font-medium">
            Cetak struk otomatis
          </Label>
          <Switch
            id="autoprint"
            checked={autoPrint}
            onCheckedChange={(c) => {
              setAutoPrint(c)
              localStorage.setItem(AUTOPRINT_KEY, c ? "1" : "0")
            }}
          />
        </div>

        <p className="hidden text-xs text-muted-foreground md:block">Enter atau F9 menyelesaikan pembayaran. F10 menyelesaikan dan mencetak struk.</p>

        <DialogFooter>
          <Button variant="secondary" size="lg" onClick={onClose} disabled={busy}>
            Batal
          </Button>
          <Button size="lg" onClick={() => void confirm()} disabled={busy || short}>
            {busy ? "Menyimpan..." : method === "cash" ? "Selesaikan pembayaran (F9)" : "Tandai lunas (F9)"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
