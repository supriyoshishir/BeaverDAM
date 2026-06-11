import {
  FileText,
  Image as ImageIcon,
  Music,
  PenTool,
  Video,
  File as FileIcon,
  type LucideProps,
} from "lucide-react";

import { categorize, type FileCategory } from "@/lib/file-types";

const ICONS: Record<FileCategory, React.ComponentType<LucideProps>> = {
  image: ImageIcon,
  video: Video,
  audio: Music,
  document: FileText,
  design: PenTool,
  other: FileIcon,
};

export function FileTypeIcon({
  mimeType,
  ...props
}: { mimeType: string } & LucideProps) {
  const Icon = ICONS[categorize(mimeType)];
  return <Icon {...props} />;
}

export function categoryLabel(mimeType: string): string {
  const c = categorize(mimeType);
  return c.charAt(0).toUpperCase() + c.slice(1);
}
