import {
  AlertTriangle,
  Archive,
  Check,
  Loader2,
  ShieldCheck,
  Upload,
} from "lucide-react";

import { Badge } from "@/components/ui/badge";
import type { AssetStatus } from "@/types";

export function AssetStatusBadge({ status }: { status: AssetStatus }) {
  switch (status) {
    case "processing":
      return (
        <Badge variant="warning">
          <Loader2 className="size-3 animate-spin" />
          Processing
        </Badge>
      );
    case "scanning":
      return (
        <Badge variant="warning">
          <ShieldCheck className="size-3" />
          Scanning
        </Badge>
      );
    case "clean":
      return (
        <Badge variant="success">
          <Check className="size-3" />
          Ready
        </Badge>
      );
    case "quarantined":
      return (
        <Badge variant="destructive">
          <AlertTriangle className="size-3" />
          Quarantined
        </Badge>
      );
    case "pending_upload":
      return (
        <Badge variant="secondary">
          <Upload className="size-3" />
          Pending
        </Badge>
      );
    case "archived":
      return (
        <Badge variant="secondary">
          <Archive className="size-3" />
          Archived
        </Badge>
      );
    default:
      return <Badge variant="secondary">{status}</Badge>;
  }
}
