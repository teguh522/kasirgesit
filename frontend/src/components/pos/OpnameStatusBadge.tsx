import { CircleCheck, CircleSlash, FileText } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { OPNAME_STATUS_LABEL, type OpnameStatus } from "@/lib/opname"

export function OpnameStatusBadge({ status }: { status: OpnameStatus }) {
  const label = OPNAME_STATUS_LABEL[status]
  if (status === "draft") return <Badge variant="info"><FileText /> {label}</Badge>
  if (status === "completed") return <Badge variant="success"><CircleCheck /> {label}</Badge>
  return <Badge variant="danger"><CircleSlash /> {label}</Badge>
}
