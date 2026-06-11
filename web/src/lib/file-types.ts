// Client-side upload validation and file categorisation.
//
// The backend (internal/service/asset.go `allowedMIMETypes`) is the source of
// truth; this mirrors it for fast UX feedback. Files that pass here but are
// rejected server-side still surface a per-file error in the upload panel.

export type FileCategory =
  | "image"
  | "video"
  | "audio"
  | "document"
  | "design"
  | "other";

// Extension → the content_type we send to POST /assets/upload-url. Chosen to
// match the backend's accepted MIME set where possible.
const EXT_MIME: Record<string, string> = {
  // images
  jpg: "image/jpeg",
  jpeg: "image/jpeg",
  png: "image/png",
  gif: "image/gif",
  webp: "image/webp",
  svg: "image/svg+xml",
  tif: "image/tiff",
  tiff: "image/tiff",
  bmp: "image/bmp",
  heic: "image/heic",
  // video
  mp4: "video/mp4",
  mov: "video/quicktime",
  avi: "video/x-msvideo",
  webm: "video/webm",
  mkv: "video/x-matroska",
  // audio
  mp3: "audio/mpeg",
  wav: "audio/wav",
  aac: "audio/aac",
  ogg: "audio/ogg",
  flac: "audio/flac",
  m4a: "audio/x-m4a",
  // documents
  pdf: "application/pdf",
  doc: "application/msword",
  docx: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
  xls: "application/vnd.ms-excel",
  xlsx: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  ppt: "application/vnd.ms-powerpoint",
  pptx: "application/vnd.openxmlformats-officedocument.presentationml.presentation",
  txt: "text/plain",
  csv: "text/csv",
  json: "application/json",
  zip: "application/zip",
  // design (store-only; sketch is a zip container, fig has no standard MIME)
  psd: "application/vnd.adobe.photoshop",
  ai: "application/illustrator",
  eps: "application/postscript",
  sketch: "application/zip",
  fig: "application/octet-stream",
};

const EXT_CATEGORY: Record<string, FileCategory> = {
  jpg: "image", jpeg: "image", png: "image", gif: "image", webp: "image",
  svg: "image", tif: "image", tiff: "image", bmp: "image", heic: "image",
  mp4: "video", mov: "video", avi: "video", webm: "video", mkv: "video",
  mp3: "audio", wav: "audio", aac: "audio", ogg: "audio", flac: "audio", m4a: "audio",
  pdf: "document", doc: "document", docx: "document", xls: "document",
  xlsx: "document", ppt: "document", pptx: "document", txt: "document",
  csv: "document", json: "document", zip: "document",
  psd: "design", ai: "design", eps: "design", sketch: "design", fig: "design",
};

// No tenant/plan endpoint yet — use a generous client cap. The backend enforces
// the real per-tenant quota and returns QUOTA_EXCEEDED if a file is too large.
export const MAX_FILE_SIZE = 2 * 1024 * 1024 * 1024; // 2 GB

export function fileExtension(name: string): string {
  const i = name.lastIndexOf(".");
  return i >= 0 ? name.slice(i + 1).toLowerCase() : "";
}

export function categorize(mimeOrName: string): FileCategory {
  if (mimeOrName.startsWith("image/")) return "image";
  if (mimeOrName.startsWith("video/")) return "video";
  if (mimeOrName.startsWith("audio/")) return "audio";
  const ext = fileExtension(mimeOrName);
  return EXT_CATEGORY[ext] ?? (mimeOrName.includes("/") ? "document" : "other");
}

export function contentTypeFor(file: File): string {
  const ext = fileExtension(file.name);
  return EXT_MIME[ext] ?? (file.type || "application/octet-stream");
}

export interface ValidationResult {
  ok: boolean;
  error?: string;
}

export function validateFile(file: File): ValidationResult {
  const ext = fileExtension(file.name);
  if (!ext || !(ext in EXT_MIME)) {
    return { ok: false, error: `Unsupported file type (.${ext || "?"})` };
  }
  if (file.size > MAX_FILE_SIZE) {
    return { ok: false, error: "File exceeds the maximum size" };
  }
  if (file.size === 0) {
    return { ok: false, error: "File is empty" };
  }
  return { ok: true };
}
