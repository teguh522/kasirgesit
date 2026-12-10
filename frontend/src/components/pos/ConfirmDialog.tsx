import type { ReactNode } from "react"

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"

interface Props {
  open: boolean
  title: string
  description: string
  /** Kata kerja pada tombol, mis. "Kosongkan pesanan". */
  confirmLabel: string
  icon?: ReactNode
  busy?: boolean
  onConfirm: () => void
  onCancel: () => void
}

/** Konfirmasi aksi merusak: tombol destructive (bergaris) + ikon + kata kerja. */
export function ConfirmDialog({ open, title, description, confirmLabel, icon, busy, onConfirm, onCancel }: Props) {
  return (
    <AlertDialog open={open} onOpenChange={(o) => !o && !busy && onCancel()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{description}</AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
          <Button variant="destructive" onClick={onConfirm} disabled={busy}>
            {icon} {confirmLabel}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
