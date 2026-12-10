// The screenshots of the app the page shows: which capture each is cut from
// (scripts/capture/landing_shots_test.go names them), and the part of it
// kept, in CSS pixels, from its left and top edges (0 unless given).
// `narrow` is a closer crop for phones, where the whole desktop window
// would be too small to read. scripts/screens.mjs writes
// public/screens/<name>[-narrow]-<light|dark>-<1|2>x.webp from these, and
// src/components/Screen.astro declares the same sizes.

export interface Crop {
  left?: number;
  top?: number;
  width: number;
  height: number;
}

export interface Screen extends Crop {
  name: string;
  capture: string;
  /** The width of the whole capture in CSS pixels: 1280 on the desktop, 390 on the phone. */
  viewport: number;
  narrow?: Crop;
}

// The desktop's content column, between the rail and the right margin.
const column = { left: 276, width: 784 };

export const SCREENS = {
  overview: {
    name: "overview",
    capture: "overview-desktop",
    viewport: 1280,
    width: 1280,
    height: 780,
    narrow: { ...column, top: 60, height: 720 },
  },
  // The project screen's slab alone, holding quick add and its chips.
  quickAdd: { name: "quick-add", capture: "quickadd-desktop", viewport: 1280, left: 280, top: 61, width: 776, height: 288 },
  search: {
    name: "search",
    capture: "search-desktop",
    viewport: 1280,
    width: 1280,
    height: 562,
    narrow: { ...column, top: 60, height: 502 },
  },
  task: {
    name: "task",
    capture: "task-desktop",
    viewport: 1280,
    width: 1280,
    height: 760,
    // The task's panel alone.
    narrow: { left: 841, top: 0, width: 439, height: 760 },
  },
  phone: { name: "phone", capture: "overview-phone", viewport: 390, width: 390, height: 844 },
} satisfies Record<string, Screen>;
