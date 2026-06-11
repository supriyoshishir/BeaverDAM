"use client";

import { create } from "zustand";

import { api } from "@/lib/api";
import { mapAsset } from "@/lib/mappers";
import { contentTypeFor, validateFile } from "@/lib/file-types";
import type { Asset } from "@/types";

export type UploadStatus =
  | "queued"
  | "uploading"
  | "processing"
  | "done"
  | "error"
  | "canceled";

export interface UploadItem {
  id: string;
  filename: string;
  size: number;
  progress: number; // 0–100
  status: UploadStatus;
  error?: string;
  assetId?: string;
}

interface UploadURLResponse {
  asset_id: string;
  upload_url: string;
  blob_path: string;
  expires_at: string;
}

interface UploadState {
  items: UploadItem[];
  minimized: boolean;
  onComplete?: (asset: Asset) => void;

  setOnComplete: (fn: (asset: Asset) => void) => void;
  setMinimized: (v: boolean) => void;
  enqueue: (files: File[]) => void;
  cancel: (id: string) => void;
  remove: (id: string) => void;
  clearFinished: () => void;
}

// XHRs kept outside React state (non-serializable, and we don't want re-renders).
const xhrs = new Map<string, XMLHttpRequest>();

let idCounter = 0;
const nextId = () => `up_${Date.now()}_${idCounter++}`;

function isFinished(s: UploadStatus): boolean {
  return s === "done" || s === "error" || s === "canceled";
}

export const useUploadStore = create<UploadState>((set, get) => {
  function patch(id: string, changes: Partial<UploadItem>) {
    set((state) => ({
      items: state.items.map((it) => (it.id === id ? { ...it, ...changes } : it)),
    }));
  }

  async function run(id: string, file: File) {
    try {
      patch(id, { status: "uploading", progress: 0 });

      // 1. Reserve the asset + get a pre-signed upload URL.
      const sas = await api.post<UploadURLResponse>("/api/v1/assets/upload-url", {
        filename: file.name,
        content_type: contentTypeFor(file),
        file_size_bytes: file.size,
      });

      // 2. PUT the bytes directly to blob storage with progress tracking.
      await putToBlob(id, sas.upload_url, file);

      // 3. Confirm — the worker then processes (thumbnails, AI, virus scan).
      patch(id, { status: "processing", progress: 100, assetId: sas.asset_id });
      const result = await api.post<{ asset: Record<string, unknown> }>(
        `/api/v1/assets/${sas.asset_id}/confirm-upload`,
        {},
      );

      patch(id, { status: "done" });
      xhrs.delete(id);
      const asset = mapAsset(result.asset);
      get().onComplete?.(asset);
    } catch (err) {
      xhrs.delete(id);
      // A user-initiated cancel surfaces as an abort; keep that status.
      const current = get().items.find((it) => it.id === id);
      if (current?.status === "canceled") return;
      patch(id, {
        status: "error",
        error: err instanceof Error ? err.message : "Upload failed",
      });
    }
  }

  function putToBlob(id: string, url: string, file: File): Promise<void> {
    return new Promise((resolve, reject) => {
      const xhr = new XMLHttpRequest();
      xhrs.set(id, xhr);
      xhr.open("PUT", url);
      xhr.setRequestHeader("x-ms-blob-type", "BlockBlob");
      xhr.setRequestHeader("Content-Type", contentTypeFor(file));

      xhr.upload.onprogress = (e) => {
        if (e.lengthComputable) {
          // Cap at 99 until confirm completes.
          const pct = Math.min(99, Math.round((e.loaded / e.total) * 100));
          patch(id, { progress: pct });
        }
      };
      xhr.onload = () => {
        if (xhr.status >= 200 && xhr.status < 300) resolve();
        else reject(new Error(`Storage upload failed (${xhr.status})`));
      };
      xhr.onerror = () =>
        reject(new Error("Network error during upload (check storage CORS)"));
      xhr.onabort = () => reject(new Error("canceled"));
      xhr.send(file);
    });
  }

  return {
    items: [],
    minimized: false,

    setOnComplete: (fn) => set({ onComplete: fn }),
    setMinimized: (minimized) => set({ minimized }),

    enqueue: (files) => {
      const newItems: UploadItem[] = [];
      const toRun: Array<[string, File]> = [];
      for (const file of files) {
        const id = nextId();
        const v = validateFile(file);
        if (!v.ok) {
          newItems.push({
            id,
            filename: file.name,
            size: file.size,
            progress: 0,
            status: "error",
            error: v.error,
          });
          continue;
        }
        newItems.push({
          id,
          filename: file.name,
          size: file.size,
          progress: 0,
          status: "queued",
        });
        toRun.push([id, file]);
      }
      // Add items to the store BEFORE starting uploads, so the first status
      // patch inside run() targets an item that already exists.
      set((state) => ({ items: [...newItems, ...state.items], minimized: false }));
      for (const [id, file] of toRun) void run(id, file);
    },

    cancel: (id) => {
      const xhr = xhrs.get(id);
      patch(id, { status: "canceled" });
      xhr?.abort();
      xhrs.delete(id);
    },

    remove: (id) => {
      xhrs.get(id)?.abort();
      xhrs.delete(id);
      set((state) => ({ items: state.items.filter((it) => it.id !== id) }));
    },

    clearFinished: () =>
      set((state) => ({ items: state.items.filter((it) => !isFinished(it.status)) })),
  };
});

export { isFinished };
