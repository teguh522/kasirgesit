import { useState, type FormEvent } from "react"
import { CircleAlert, WifiOff } from "lucide-react"

import { LogoWordmark } from "@/components/pos/Logo"
import { SLOGAN } from "@/lib/brand"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { useAuth } from "@/lib/auth"
import { useOnline } from "@/hooks/useOnline"

export function Login() {
  const { login } = useAuth()
  const online = useOnline()
  const [username, setUsername] = useState("")
  const [secret, setSecret] = useState("")
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  async function submit(e: FormEvent) {
    e.preventDefault()
    setError(null)
    setBusy(true)
    try {
      await login(username, secret)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal masuk. Coba lagi.")
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="grid min-h-dvh place-items-center bg-background p-4">
      <div className="w-full max-w-sm">
        <div className="mb-6 text-center">
          <h1 className="flex justify-center">
            <LogoWordmark className="h-10" />
          </h1>
          <p className="mt-2 text-lg font-bold">{SLOGAN}</p>
          <p className="mt-1 text-muted-foreground">Masuk untuk mulai berjualan.</p>
        </div>
        <Card className="shadow-card">
          <CardContent>
            <form onSubmit={submit} className="grid gap-4" noValidate>
              {!online && (
                <div role="status" className="flex gap-2 rounded-md bg-warning-soft p-3 text-sm font-medium text-warning">
                  <WifiOff className="mt-0.5 size-4 shrink-0" aria-hidden />
                  <span>Tidak ada internet. Anda tetap bisa masuk bila sudah pernah masuk di perangkat ini.</span>
                </div>
              )}
              <div className="grid gap-1.5">
                <Label htmlFor="username">Nama pengguna</Label>
                <Input
                  id="username"
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                  autoComplete="username"
                  autoCapitalize="none"
                  autoFocus
                  required
                  className="h-touch"
                />
              </div>
              <div className="grid gap-1.5">
                <Label htmlFor="secret">Kata sandi atau PIN</Label>
                <Input
                  id="secret"
                  type="password"
                  value={secret}
                  onChange={(e) => setSecret(e.target.value)}
                  autoComplete="current-password"
                  required
                  className="h-touch"
                />
              </div>
              {error && (
                <div role="alert" className="flex gap-2 rounded-md bg-accent p-3 text-sm font-medium text-destructive">
                  <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
                  <span>{error}</span>
                </div>
              )}
              <Button type="submit" size="lg" disabled={busy || !username.trim() || !secret}>
                {busy ? "Memeriksa..." : "Masuk"}
              </Button>
            </form>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
