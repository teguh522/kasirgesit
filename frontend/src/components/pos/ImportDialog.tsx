import { useMemo, useRef, useState } from "react"
import { CircleAlert, CircleCheck, Download, Upload } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import type { Product } from "@/db/db"
import { api, ApiError } from "@/lib/api"
import { CSV_TEMPLATE, parseProductCsv, type ParsedCsv, type RowError } from "@/lib/csv"

type Step = { kind: "pick" } | { kind: "preview"; fileName: string; parsed: ParsedCsv } | { kind: "done"; created: number; updated: number }

function downloadTemplate() {
  const url = URL.createObjectURL(new Blob(["﻿" + CSV_TEMPLATE], { type: "text/csv;charset=utf-8" }))
  const a = document.createElement("a")
  a.href = url
  a.download = "contoh-produk.csv"
  a.click()
  URL.revokeObjectURL(url)
}

const SHOW_ERRORS = 20

/** Impor produk dari CSV (admin, online): pilih berkas -> pratinjau -> impor. Lihat frontend.md dan api.md. */
export function ImportDialog({ products, onClose, onImported }: { products: Product[]; onClose: () => void; onImported: () => void }) {
  const [step, setStep] = useState<Step>({ kind: "pick" })
  const [busy, setBusy] = useState(false)
  const [serverErrors, setServerErrors] = useState<RowError[] | null>(null)
  const [message, setMessage] = useState<string | null>(null)
  const input = useRef<HTMLInputElement>(null)

  const existing = useMemo(() => new Set(products.map((p) => p.barcode)), [products])

  async function pick(file: File | undefined) {
    if (!file) return
    setMessage(null)
    setServerErrors(null)
    const parsed = parseProductCsv(await file.text())
    if (parsed.fatal) return setMessage(parsed.fatal)
    setStep({ kind: "preview", fileName: file.name, parsed })
  }

  async function run(parsed: ParsedCsv) {
    setBusy(true)
    setMessage(null)
    setServerErrors(null)
    try {
      const res = await api<{ created: number; updated: number }>("/products/import", { method: "POST", json: { rows: parsed.rows } })
      setStep({ kind: "done", ...res })
      onImported()
    } catch (e) {
      if (e instanceof ApiError && e.rows) setServerErrors(e.rows as RowError[])
      setMessage(e instanceof Error ? e.message : "Gagal mengimpor produk. Coba lagi.")
    } finally {
      setBusy(false)
    }
  }

  const errors = step.kind === "preview" ? [...step.parsed.errors, ...(serverErrors ?? [])] : []
  const created = step.kind === "preview" ? step.parsed.rows.filter((r) => !existing.has(r.barcode)).length : 0
  const updated = step.kind === "preview" ? step.parsed.rows.length - created : 0

  return (
    <Dialog open onOpenChange={(o) => !o && !busy && onClose()}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Impor produk dari CSV</DialogTitle>
          <DialogDescription>
            Barcode yang sudah ada diperbarui (nama, kategori, satuan, harga). Stoknya tidak diubah; gunakan Barang masuk untuk stok.
          </DialogDescription>
        </DialogHeader>

        {step.kind === "pick" && (
          <div className="grid gap-3">
            <input ref={input} type="file" accept=".csv,text/csv" className="sr-only" aria-label="Pilih berkas CSV" onChange={(e) => void pick(e.target.files?.[0])} />
            <Button variant="secondary" onClick={() => input.current?.click()}>
              <Upload strokeWidth={1.75} /> Pilih berkas CSV
            </Button>
            <Button variant="ghost" onClick={downloadTemplate}>
              <Download strokeWidth={1.75} /> Unduh contoh CSV
            </Button>
            <p className="text-xs text-muted-foreground">
              Dari Excel: Simpan sebagai CSV. Kolom wajib: barcode, nama, harga_jual. Kolom lain: kategori, satuan, harga_beli, stok, stok_minimum.
            </p>
          </div>
        )}

        {step.kind === "preview" && (
          <div className="grid gap-3">
            <p className="text-sm text-muted-foreground">
              Berkas: <span className="font-semibold text-foreground">{step.fileName}</span>
            </p>
            {errors.length === 0 ? (
              <p className="flex items-center gap-2 text-[15px] font-semibold" data-testid="import-summary">
                <CircleCheck className="size-5 text-success" aria-hidden /> {created} produk baru, {updated} diperbarui.
              </p>
            ) : (
              <div role="alert" className="grid gap-2">
                <p className="flex items-center gap-2 text-[15px] font-semibold text-destructive">
                  <CircleAlert className="size-5" aria-hidden /> Ada baris yang perlu diperbaiki. Tidak ada produk yang diimpor.
                </p>
                <ul className="max-h-56 overflow-y-auto rounded-md border bg-accent p-3 text-sm" aria-label="Galat per baris">
                  {errors.slice(0, SHOW_ERRORS).map((e, i) => (
                    <li key={i}>
                      <span className="num font-semibold">Baris {e.row}:</span> {e.error}
                    </li>
                  ))}
                  {errors.length > SHOW_ERRORS && <li className="text-muted-foreground">dan {errors.length - SHOW_ERRORS} lainnya.</li>}
                </ul>
                <p className="text-xs text-muted-foreground">Perbaiki berkas, lalu pilih ulang. Nomor baris dihitung dari baris data pertama (setelah judul kolom).</p>
              </div>
            )}
          </div>
        )}

        {step.kind === "done" && (
          <p className="flex items-center gap-2 text-[15px] font-semibold" data-testid="import-done">
            <CircleCheck className="size-5 text-success" aria-hidden /> {step.created} produk ditambahkan, {step.updated} diperbarui.
          </p>
        )}

        {message && step.kind !== "preview" && (
          <p role="alert" className="flex items-center gap-2 text-sm font-medium text-destructive">
            <CircleAlert className="size-4 shrink-0" aria-hidden /> {message}
          </p>
        )}
        {message && step.kind === "preview" && serverErrors === null && (
          <p role="alert" className="flex items-center gap-2 text-sm font-medium text-destructive">
            <CircleAlert className="size-4 shrink-0" aria-hidden /> {message}
          </p>
        )}

        <DialogFooter>
          {step.kind === "preview" && (
            <>
              <Button variant="secondary" onClick={() => { setStep({ kind: "pick" }); setServerErrors(null); setMessage(null) }} disabled={busy}>
                Pilih ulang
              </Button>
              <Button onClick={() => void run(step.parsed)} disabled={busy || errors.length > 0 || step.parsed.rows.length === 0}>
                <Upload strokeWidth={1.75} /> {busy ? "Mengimpor..." : `Impor ${step.parsed.rows.length} produk`}
              </Button>
            </>
          )}
          {step.kind !== "preview" && (
            <Button variant="secondary" onClick={onClose}>
              {step.kind === "done" ? "Selesai" : "Batal"}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
