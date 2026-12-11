import { useState, type FormEvent } from "react"
import { CircleAlert, KeyRound, LogOut } from "lucide-react"
import { toast } from "sonner"

import { ConfirmDialog } from "@/components/pos/ConfirmDialog"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { api, tokenStore } from "@/lib/api"
import { useAuth } from "@/lib/auth"
import { saveCredential } from "@/lib/localAuth"
import { validatePasswordChange } from "@/lib/password"

/** Ganti sandi/PIN sendiri (online). Kontrak: api.md, POST /api/auth/change-password; offline: offline-sync.md. */
export function ChangePasswordCard({ online }: { online: boolean }) {
  const { user, session } = useAuth()
  const cashier = user?.role === "cashier"
  const word = cashier ? "PIN" : "sandi"
  const [form, setForm] = useState({ current: "", next: "", repeat: "" })
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [confirmAll, setConfirmAll] = useState(false)
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) => setForm({ ...form, [k]: e.target.value })

  async function submit(e: FormEvent) {
    e.preventDefault()
    if (!user || !session) return
    const problem = validatePasswordChange(user.role, form.current, form.next, form.repeat)
    if (problem) return setError(problem)
    setBusy(true)
    setError(null)
    try {
      const res = await api<{ token: string }>("/auth/change-password", {
        method: "POST",
        json: { current_password: form.current, new_password: form.next },
      })
      tokenStore.set(res.token) // token lama dicabut server; token baru menjaga perangkat ini tetap masuk
    } catch (err) {
      setError(err instanceof Error ? err.message : `Gagal mengganti ${word}. Coba lagi.`)
      setBusy(false)
      return
    }
    // Perbarui hash login offline di perangkat ini; kegagalan di sini tidak membatalkan penggantian di server.
    try {
      await saveCredential(session.tenant.code, user.username, form.next, user, session)
    } catch {
      toast.warning("Sandi diganti, tetapi login tanpa internet di perangkat ini baru memakai sandi baru setelah Anda masuk lagi.")
    }
    setForm({ current: "", next: "", repeat: "" })
    setBusy(false)
    toast.success(`${cashier ? "PIN" : "Sandi"} diperbarui. Perangkat lain harus masuk lagi.`)
  }

  async function logoutAll() {
    setBusy(true)
    try {
      const res = await api<{ token: string }>("/auth/logout-all", { method: "POST" })
      tokenStore.set(res.token)
      toast.success("Semua perangkat lain sudah dikeluarkan.")
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Gagal mengeluarkan perangkat lain. Coba lagi.")
    }
    setConfirmAll(false)
    setBusy(false)
  }

  const off = !online || busy
  return (
    <Card className="shadow-card">
      <CardHeader>
        <CardTitle className="text-lg font-bold">{cashier ? "Ganti PIN" : "Ganti sandi"}</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={submit} className="grid gap-4" noValidate>
          {!online && (
            <p role="status" className="rounded-md bg-warning-soft p-3 text-sm font-medium text-warning">
              Anda sedang offline. Ganti {word} butuh internet; sambungkan lalu coba lagi.
            </p>
          )}
          <div className="grid gap-1.5">
            <Label htmlFor="pw-current">{cashier ? "PIN" : "Sandi"} saat ini</Label>
            <Input id="pw-current" type="password" autoComplete="current-password" value={form.current} onChange={set("current")} disabled={off} />
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="pw-next">{cashier ? "PIN" : "Sandi"} baru</Label>
            <Input id="pw-next" type="password" autoComplete="new-password" value={form.next} onChange={set("next")} disabled={off} />
            <p className="text-xs text-muted-foreground">Minimal {cashier ? "4 karakter" : "8 karakter"}.</p>
          </div>
          <div className="grid gap-1.5">
            <Label htmlFor="pw-repeat">Ulangi {word} baru</Label>
            <Input id="pw-repeat" type="password" autoComplete="new-password" value={form.repeat} onChange={set("repeat")} disabled={off} />
          </div>
          {error && (
            <div role="alert" className="flex gap-2 rounded-md bg-accent p-3 text-sm font-medium text-destructive">
              <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
              <span>{error}</span>
            </div>
          )}
          <div>
            <Button type="submit" disabled={off}>
              <KeyRound aria-hidden />
              {busy ? "Menyimpan..." : `Simpan ${word} baru`}
            </Button>
          </div>
        </form>
        <div className="mt-5 grid gap-2 border-t pt-4">
          <p className="text-sm text-muted-foreground">
            Akun ini dipakai di perangkat lain atau perangkat hilang? Keluarkan semua perangkat lain; perangkat ini tetap masuk.
          </p>
          <div>
            <Button variant="secondary" disabled={off} onClick={() => setConfirmAll(true)}>
              <LogOut aria-hidden />
              Keluar dari semua perangkat lain
            </Button>
          </div>
        </div>
        <ConfirmDialog
          open={confirmAll}
          title="Keluar dari semua perangkat lain?"
          description="Semua perangkat lain yang sedang masuk dengan akun ini akan keluar dan harus memasukkan sandi lagi. Perangkat ini tetap masuk."
          confirmLabel="Keluarkan perangkat lain"
          icon={<LogOut aria-hidden />}
          busy={busy}
          onConfirm={() => void logoutAll()}
          onCancel={() => setConfirmAll(false)}
        />
      </CardContent>
    </Card>
  )
}
