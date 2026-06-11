import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from "vitest";
import { render, screen, fireEvent } from "@testing-library/react";

import SharePage from "@/app/s/[token]/page";
import { publicApi } from "@/lib/public-api";

vi.mock("next/navigation", () => ({
  useParams: () => ({ token: "tok-123" }),
}));

vi.mock("@/lib/public-api", () => ({
  publicApi: { get: vi.fn(), post: vi.fn() },
}));

const get = publicApi.get as unknown as Mock;
const post = publicApi.post as unknown as Mock;

const sharedAssetRaw = {
  asset: {
    ID: "asset-1",
    Filename: "poster.png",
    MimeType: "image/png",
    Status: "clean",
    AITags: [],
    Metadata: {},
  },
  view_url: "http://blob/view.png",
  download_url: "http://blob/dl.png",
};

function ok<T>(data: T, status = 200) {
  return { ok: true, status, data, error: null };
}
function fail(status: number) {
  return { ok: false, status, data: null, error: { code: "X", message: "x" } };
}

describe("SharePage", () => {
  beforeEach(() => {
    get.mockReset();
    post.mockReset();
  });
  afterEach(() => vi.clearAllMocks());

  it("shows assets directly for an unprotected link", async () => {
    get.mockImplementation(async (path: string) => {
      if (path === "/s/tok-123") return ok({ needs_password: false });
      if (path === "/s/tok-123/assets") return ok([sharedAssetRaw]);
      return fail(404);
    });

    render(<SharePage />);
    expect(await screen.findByText("poster.png")).toBeInTheDocument();
  });

  it("prompts for a password, rejects the wrong one, accepts the right one", async () => {
    get.mockImplementation(async (path: string) => {
      if (path === "/s/tok-123") return fail(401); // password required
      if (path === "/s/tok-123/assets") return ok([sharedAssetRaw]);
      return fail(404);
    });
    // First verify wrong, then correct.
    post.mockResolvedValueOnce(fail(401)).mockResolvedValueOnce(ok({ valid: true }));

    render(<SharePage />);

    const input = await screen.findByLabelText("Password");
    const unlock = screen.getByRole("button", { name: /unlock/i });

    fireEvent.change(input, { target: { value: "wrong" } });
    fireEvent.click(unlock);
    expect(await screen.findByText("Incorrect password.")).toBeInTheDocument();

    fireEvent.change(input, { target: { value: "right" } });
    fireEvent.click(unlock);
    expect(await screen.findByText("poster.png")).toBeInTheDocument();
  });

  it("shows an expired state", async () => {
    get.mockImplementation(async () => fail(410));
    render(<SharePage />);
    expect(await screen.findByText("Link expired")).toBeInTheDocument();
  });

  it("shows a not-found state for an invalid token", async () => {
    get.mockImplementation(async () => fail(404));
    render(<SharePage />);
    expect(await screen.findByText("Link not found")).toBeInTheDocument();
  });
});
