"use client";

import { create } from "zustand";
import { persist } from "zustand/middleware";

export type ViewMode = "grid" | "list";

interface ViewState {
  assetView: ViewMode;
  setAssetView: (v: ViewMode) => void;
}

/** UI preferences persisted locally (not on the API). */
export const useViewStore = create<ViewState>()(
  persist(
    (set) => ({
      assetView: "grid",
      setAssetView: (assetView) => set({ assetView }),
    }),
    { name: "beaverdam-view" },
  ),
);
