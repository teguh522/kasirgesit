import { useEffect, useState, type FormEvent } from "react"
import { CircleAlert, CircleCheck, DoorClosed, DoorOpen, History } from "lucide-react"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { RupiahInput } from "@/components/pos/RupiahInput"
import type { Shift } from "@/db/db"
import { closeShift, openShift, shiftRecap, type ShiftRecap } from "@/db/shifts"
import { formatRupiah } from "@/lib/format"
import { differenceLabel } from "@/lib/shift"

/** Pengganti katalog saat belum ada shift terbuka: penjualan wajib berada dalam shift. */
export function OpenShiftCard({ cashier, onOpened }: { cashier: { id: string; name: string }; onOpened: () => void }) {
  const [cash, setCash] = useState(0)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await openShift(cashier, cash)
      toast.success("Shift dibuka. Selamat berjualan.")
      onOpened()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal membuka shift. Coba lagi.")
    } finally {
      setBusy(false)
    }
  }

  return (
    <Card className="mx-auto mt-6 max-w-md shadow-card">
      <CardHeader>
        <CardTitle className="text-lg font-bold">Buka shift</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={submit} className="grid gap-4">
          <p className="text-[15px] text-muted-foreground">Buka shift dulu sebelum berjualan. Isi uang modal yang ada di laci kasir.</p>
          <div className="grid gap-2">
            <Label htmlFor="opening-cash">Modal awal</Label>
            <RupiahInput id="opening-cash" className="h-touch text-base" value={cash} onChange={setCash} autoFocus />
          </div>
          {error && (
            <p role="alert" className="flex items-center gap-2 text-sm font-medium text-destructive">
              <CircleAlert className="size-4" aria-hidden /> {error}
            </p>
          )}
          <Button type="submit" size="lg" disabled={busy}>
            <DoorOpen strokeWidth={1.75} /> Buka shift
          </Button>
        </form>
      </CardContent>
    </Card>
  )
}

export function ShiftBar({ shift, onClose, onHistory }: { shift: Shift; onClose: () => void; onHistory: () => void }) {
  const t = new Date(shift.opened_at).toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit" })
  return (
    <div className="mb-4 flex flex-wrap items-center gap-3 rounded-lg border bg-card px-4 py-2 shadow-card">
      <Badge variant="success">
        <CircleCheck /> Shift terbuka
      </Badge>
      <p className="min-w-0 flex-1 truncate text-sm text-muted-foreground">
        Dibuka {t} oleh {shift.cashier_name}
      </p>
      <div className="grid w-full grid-cols-2 gap-3 sm:flex sm:w-auto">
        <Button variant="secondary" onClick={onHistory}>
          <History strokeWidth={1.75} /> Riwayat
        </Button>
        <Button variant="secondary" onClick={onClose}>
          <DoorClosed strokeWidth={1.75} /> Tutup shift
        </Button>
      </div>
    </div>
  )
}

export function CloseShiftDialog({ shift, onClose, onClosed }: { shift: Shift; onClose: () => void; onClosed: () => void }) {
  const [recap, setRecap] = useState<ShiftRecap | null>(null)
  const [counted, setCounted] = useState(0)
  const [entered, setEntered] = useState(false)
  const [note, setNote] = useState("")
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    void shiftRecap(shift).then(setRecap)
  }, [shift])

  const diff = recap ? counted - recap.expected : 0

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!entered) return setError("Isi uang fisik di laci. Isi 0 bila laci kosong.")
    setBusy(true)
    setError(null)
    try {
      await closeShift(shift.id, counted, note)
      toast.success(`Shift ditutup. Selisih kas: ${differenceLabel(diff)}.`)
      onClosed()
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal menutup shift. Coba lagi.")
      setBusy(false)
    }
  }

  return (
    <Dialog open onOpenChange={(o) => !o && !busy && onClose()}>
      <DialogContent className="sm:max-w-md">
        <form onSubmit={submit} className="grid gap-4">
          <DialogHeader>
            <DialogTitle>Tutup shift</DialogTitle>
            <DialogDescription>Hitung uang di laci, lalu isi jumlahnya. Selisih dengan catatan sistem langsung terlihat.</DialogDescription>
          </DialogHeader>

          {recap && (
            <dl className="grid grid-cols-[1fr_auto] gap-x-4 gap-y-1 text-[15px]">
              <dt className="text-muted-foreground">Transaksi</dt>
              <dd className="num text-right font-semibold">{recap.salesCount}</dd>
              <dt className="text-muted-foreground">Total penjualan</dt>
              <dd className="num text-right font-semibold">{formatRupiah(recap.total)}</dd>
              <dt className="text-muted-foreground">Modal awal</dt>
              <dd className="num text-right font-semibold">{formatRupiah(shift.opening_cash)}</dd>
              <dt className="font-semibold">Kas seharusnya</dt>
              <dd className="num text-right font-extrabold" data-testid="expected-cash">
                {formatRupiah(recap.expected)}
              </dd>
            </dl>
          )}

          <div className="grid gap-2">
            <Label htmlFor="counted-cash">Uang fisik di laci</Label>
            <RupiahInput
              id="counted-cash"
              className="h-touch text-base"
              value={counted}
              onChange={(n) => {
                setCounted(n)
                setEntered(true)
              }}
              autoFocus
            />
          </div>
          {entered && recap && (
            <p data-testid="cash-diff" className="flex items-center gap-2 text-[15px] font-semibold">
              {diff === 0 ? <CircleCheck className="size-5 text-success" aria-hidden /> : <CircleAlert className="size-5 text-warning" aria-hidden />}
              Selisih: {differenceLabel(diff)}
            </p>
          )}
          <div className="grid gap-2">
            <Label htmlFor="shift-note">Catatan (opsional)</Label>
            <Input id="shift-note" className="h-touch" maxLength={200} value={note} onChange={(e) => setNote(e.target.value)} />
          </div>

          {error && (
            <p role="alert" className="flex items-center gap-2 text-sm font-medium text-destructive">
              <CircleAlert className="size-4" aria-hidden /> {error}
            </p>
          )}
          <DialogFooter>
            <Button type="button" variant="secondary" size="lg" onClick={onClose} disabled={busy}>
              Batal
            </Button>
            <Button type="submit" size="lg" disabled={busy || !recap}>
              <DoorClosed strokeWidth={1.75} /> Tutup shift
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
