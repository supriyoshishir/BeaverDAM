import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from "vitest";

import { api } from "@/lib/api";
import { useUploadStore } from "@/lib/upload";

vi.mock("@/lib/api", () => ({ api: { post: vi.fn() } }));

// Fake XHR that lets the test drive progress + completion manually.
class FakeXHR {
  static instances: FakeXHR[] = [];
  upload: { onprogress: ((e: ProgressEvent) => void) | null } = { onprogress: null };
  onload: (() => void) | null = null;
  onerror: (() => void) | null = null;
  onabort: (() => void) | null = null;
  status = 0;
  constructor() {
    FakeXHR.instances.push(this);
  }
  open() {}
  setRequestHeader() {}
  send() {}
  abort() {
    this.onabort?.();
  }
}

async function waitFor(cond: () => boolean) {
  const deadline = Date.now() + 2000;
  while (Date.now() < deadline) {
    if (cond()) return;
    await new Promise((r) => setTimeout(r, 5));
  }
  throw new Error("waitFor timed out");
}

describe("upload store", () => {
  beforeEach(() => {
    FakeXHR.instances = [];
    vi.stubGlobal("XMLHttpRequest", FakeXHR);
    useUploadStore.setState({ items: [], minimized: false, onComplete: undefined });
    (api.post as Mock).mockReset();
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("runs the SAS flow, tracks progress, and confirms the upload", async () => {
    (api.post as Mock).mockImplementation(async (path: string) => {
      if (path.endsWith("/upload-url")) {
        return {
          asset_id: "asset-1",
          upload_url: "http://blob.local/x",
          blob_path: "p",
          expires_at: "",
        };
      }
      if (path.endsWith("/confirm-upload")) {
        return {
          asset: { ID: "asset-1", Filename: "photo.png", Status: "processing", AITags: [], Metadata: {} },
        };
      }
      return {};
    });

    const onComplete = vi.fn();
    useUploadStore.getState().setOnComplete(onComplete);

    const file = new File([new Uint8Array(100)], "photo.png", { type: "image/png" });
    useUploadStore.getState().enqueue([file]);

    // upload-url resolves, then the XHR is created.
    await waitFor(() => FakeXHR.instances.length === 1);
    const xhr = FakeXHR.instances[0];

    // Drive a progress event and assert it's reflected in the store.
    xhr.upload.onprogress?.({ lengthComputable: true, loaded: 50, total: 100 } as ProgressEvent);
    expect(useUploadStore.getState().items[0].progress).toBe(50);
    expect(useUploadStore.getState().items[0].status).toBe("uploading");

    // Complete the PUT → confirm runs → done.
    xhr.status = 201;
    xhr.onload?.();

    await waitFor(() => useUploadStore.getState().items[0].status === "done");
    const item = useUploadStore.getState().items[0];
    expect(item.assetId).toBe("asset-1");
    expect(onComplete).toHaveBeenCalledTimes(1);
    expect(onComplete.mock.calls[0][0].id).toBe("asset-1");
  });

  it("rejects unsupported files without contacting the API", () => {
    const bad = new File([new Uint8Array(10)], "malware.xyz");
    useUploadStore.getState().enqueue([bad]);
    const item = useUploadStore.getState().items[0];
    expect(item.status).toBe("error");
    expect(api.post).not.toHaveBeenCalled();
  });
});
