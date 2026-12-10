import iconUrl from "@/assets/logo/ikon-warna.svg"
import wordmarkLight from "@/assets/logo/logo-horizontal-warna.svg"
import wordmarkDark from "@/assets/logo/logo-horizontal-latar-gelap.svg"
import { cn } from "@/lib/utils"

/** Ikon "Struk Kilat" (dekoratif; beri teks di sebelahnya bila perlu). */
export function LogoMark({ className }: { className?: string }) {
  return <img src={iconUrl} alt="" className={cn("block", className)} draggable={false} />
}

/** Logo horizontal; varian terang/gelap mengikuti tema lewat kelas `dark:`. */
export function LogoWordmark({ className }: { className?: string }) {
  return (
    <>
      <img src={wordmarkLight} alt="KasirGesit" className={cn("block dark:hidden", className)} draggable={false} />
      <img src={wordmarkDark} alt="KasirGesit" className={cn("hidden dark:block", className)} draggable={false} />
    </>
  )
}
