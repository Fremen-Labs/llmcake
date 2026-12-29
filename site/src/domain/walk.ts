export const WALK_STEP_PX = 2;

export type WalkLayout = {
  datums?: {
    floor_y?: number;
    floor_bottom_y?: number;
  };
  avatar?: {
    left?: number;
    bottom_y?: number;
  };
};

export type WalkFurniture = {
  id?: string;
  slots?: Record<string, {
    left: number;
    top: number;
    width: number;
    height: number;
    bottom_y?: number;
    anchor: string;
    z: number;
  }>;
};

export type WalkRange = {
  min: number;
  max: number;
  home: number;
  standY: number;
};

export type WalkPace = {
  stepPx: number;
  stepMs: number;
  pauseMs: number;
  startDir: number;
  startDelayMs: number;
};

export type WalkState = {
  pace: WalkPace;
  x: number;
  min: number;
  max: number;
  home: number;
  dir: number;
  face: number;
  nextAt: number;
  pauseUntil: number;
  pendingTurn: boolean;
  walking: boolean;
  stride: number;
  pose: string;
};

export function hashSeed(text: string) {
  const s = String(text || "baker");
  let h = 2166136261;
  for (let i = 0; i < s.length; i += 1) {
    h ^= s.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return h >>> 0;
}

export function walkPace(seed: string): WalkPace {
  const h = hashSeed(seed);
  return {
    stepPx: WALK_STEP_PX,
    stepMs: 96 + (h % 7) * 12,
    pauseMs: 380 + ((h >>> 4) % 8) * 70,
    startDir: (h & 1) === 0 ? 1 : -1,
    startDelayMs: (h >>> 8) % 480,
  };
}

function finite(n: number) {
  return Number.isFinite(n);
}

function slotBox(piece: WalkFurniture | undefined, room: string) {
  const slot = piece && piece.slots && room ? piece.slots[room] : null;
  if (!slot) return null;
  const width = Number(slot.width);
  const height = Number(slot.height);
  const left = Number(slot.left);
  if (!(width > 0) || !(height > 0) || !finite(left)) return null;
  const bottomY = Number(slot.bottom_y);
  const top = slot.anchor === "bottom" && finite(bottomY) ? bottomY - height : Number(slot.top);
  if (!finite(top)) return null;
  const z = Number(slot.z);
  return {
    left,
    right: left + width,
    top,
    bottom: top + height,
    z: finite(z) ? z : 0,
  };
}

function mergeRanges(ranges: number[][]) {
  const rows = ranges.slice().sort((a, b) => a[0] - b[0]);
  const out: number[][] = [];
  for (const row of rows) {
    const last = out[out.length - 1];
    if (!last || row[0] > last[1]) out.push([row[0], row[1]]);
    else last[1] = Math.max(last[1], row[1]);
  }
  return out;
}

export function walkableRange(
  layout: WalkLayout | undefined,
  furniture: WalkFurniture[] | undefined,
  room: string,
  avatarHalfPct = 8,
): WalkRange {
  const home = Number(layout?.avatar?.left);
  const homeLeft = finite(home) ? home : (room === "kitchen" ? 70 : 50);
  const stand = Number(layout?.avatar?.bottom_y);
  const standY = finite(stand) ? stand : 84;
  const floorY = Number(layout?.datums?.floor_y);
  const floorBottom = Number(layout?.datums?.floor_bottom_y);
  const floorTop = finite(floorY) ? floorY * 100 : 40;
  const floorEnd = finite(floorBottom) ? floorBottom * 100 : 100;
  const half = Math.max(4, Number(avatarHalfPct) || 8);
  const plateMin = half + 1.5;
  const plateMax = 100 - half - 1.5;
  const bandTop = Math.max(floorTop, standY - 12);
  const bandBottom = Math.min(floorEnd, standY + 3);

  const blockers: number[][] = [];
  for (const piece of furniture || []) {
    const box = slotBox(piece, room);
    if (!box || box.z < 0) continue;
    if (box.bottom < bandTop || box.top > bandBottom) continue;
    blockers.push([box.left - half, box.right + half]);
  }

  const merged = mergeRanges(blockers);
  const open: { min: number; max: number }[] = [];
  let cursor = plateMin;
  for (const [a, b] of merged) {
    const left = Math.max(plateMin, a);
    const right = Math.min(plateMax, b);
    if (right <= cursor) continue;
    if (left > cursor) open.push({ min: cursor, max: Math.min(plateMax, left) });
    cursor = Math.max(cursor, right);
  }
  if (cursor < plateMax) open.push({ min: cursor, max: plateMax });

  const usable = open.filter((seg) => seg.max - seg.min >= 6);
  let chosen = usable.find((seg) => homeLeft >= seg.min && homeLeft <= seg.max);
  if (!chosen) {
    chosen = usable.slice().sort((a, b) => (b.max - b.min) - (a.max - a.min))[0];
  }
  if (!chosen) {
    return { min: homeLeft, max: homeLeft, home: homeLeft, standY };
  }
  const min = Math.max(chosen.min, plateMin);
  const max = Math.min(chosen.max, plateMax);
  return {
    min,
    max,
    home: Math.min(max, Math.max(min, homeLeft)),
    standY,
  };
}

export function snapPx(value: number, step = WALK_STEP_PX) {
  const n = Number(value) || 0;
  const s = step > 0 ? step : 1;
  return Math.round(n / s) * s;
}

export function pctToPx(pct: number, stageW: number) {
  return (Number(pct) / 100) * stageW;
}

export function createWalkState({
  seed,
  range,
  stageW,
  now = 0,
}: {
  seed: string;
  range: WalkRange;
  stageW: number;
  now?: number;
}): WalkState {
  const pace = walkPace(seed);
  const width = Math.max(1, Number(stageW) || 512);
  const homePx = snapPx(pctToPx(range.home, width));
  const minPx = snapPx(pctToPx(range.min, width));
  const maxPx = snapPx(pctToPx(range.max, width));
  return {
    pace,
    x: homePx,
    min: Math.min(minPx, maxPx),
    max: Math.max(minPx, maxPx),
    home: homePx,
    dir: pace.startDir,
    face: pace.startDir < 0 ? -1 : 1,
    nextAt: now + pace.startDelayMs,
    pauseUntil: now + pace.startDelayMs,
    pendingTurn: false,
    walking: false,
    stride: 0,
    pose: "idle",
  };
}

export function advanceWalk(state: WalkState, now: number, paused: boolean): WalkState {
  if (paused || state.max - state.min < state.pace.stepPx) {
    return { ...state, walking: false, pose: "idle", nextAt: now + state.pace.stepMs };
  }
  if (now < state.pauseUntil) {
    const beat = Math.floor((state.pauseUntil - now) / 180) % 2;
    return { ...state, walking: false, pose: state.pendingTurn ? (beat ? "glance" : "breathe") : "idle" };
  }
  if (state.pendingTurn) {
    const dir = -state.dir;
    return {
      ...state,
      dir,
      face: dir < 0 ? -1 : 1,
      pendingTurn: false,
      walking: true,
      stride: 0,
      pose: "walk",
      nextAt: now + state.pace.stepMs,
    };
  }
  if (now < state.nextAt) return state;
  let x = state.x + state.dir * state.pace.stepPx;
  let walking = true;
  let pauseUntil = state.pauseUntil;
  let pendingTurn = false;
  let pose = "walk";
  const stride = ((state.stride || 0) + 1) % 4;
  if (x <= state.min || x >= state.max) {
    x = Math.min(state.max, Math.max(state.min, x));
    pauseUntil = now + state.pace.pauseMs;
    pendingTurn = true;
    walking = false;
    pose = "anticipate";
  }
  return {
    ...state,
    x,
    pauseUntil,
    pendingTurn,
    walking,
    stride,
    pose,
    nextAt: now + state.pace.stepMs,
  };
}

export function walkShiftPx(state: WalkState | null) {
  if (!state) return 0;
  return state.x - state.home;
}

export function walkFace(state: WalkState | null) {
  return state && state.face < 0 ? -1 : 1;
}
