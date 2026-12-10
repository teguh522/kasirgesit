export type Paper = "58" | "80"
const PAPER_KEY = "kg.paper"

export function getPaper(): Paper {
  return localStorage.getItem(PAPER_KEY) === "80" ? "80" : "58"
}

export function setPaper(p: Paper) {
  localStorage.setItem(PAPER_KEY, p)
}
