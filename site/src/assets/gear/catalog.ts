export type OverlaySlot = "aura" | "head" | "eyewear" | "neck" | "hand" | "feet";

export type AnchorNudge = { x?: number; y?: number };

export const SLOT_ANCHORS: Record<OverlaySlot, { top?: string; bottom?: string; left?: string; right?: string; transform?: string; width: string }> = {
  aura: { top: "8%", left: "50%", transform: "translateX(-50%)", width: "78%" },
  head: { top: "4%", left: "50%", transform: "translateX(-50%)", width: "46%" },
  eyewear: { top: "26%", left: "50%", transform: "translateX(-50%)", width: "52%" },
  neck: { top: "48%", left: "50%", transform: "translateX(-50%)", width: "44%" },
  hand: { top: "56%", right: "12%", width: "28%" },
  feet: { top: "54%", left: "50%", transform: "translateX(-50%)", width: "30%" },
};

export const gearOverlays: Record<string, { slot: OverlaySlot; scale?: number; offsetX?: number; offsetY?: number }> = {
  "chef-hat": { slot: "head", scale: 1 },
  "studio-headphones": { slot: "eyewear", scale: 1 },
  "sparkle-tattoo": { slot: "neck", scale: 0.85, offsetX: -22 },
  "pixel-heart-tattoo": { slot: "neck", scale: 0.85, offsetX: 22 },
  "arcade-sleeve-tattoo": { slot: "neck", scale: 0.85 },
  "cozy-apron": { slot: "neck", scale: 1 },
  "strawberry-bomber": { slot: "neck", scale: 1 },
  "cargo-pants": { slot: "feet", scale: 1 },
  "pleated-skirt": { slot: "feet", scale: 1 },
  "cozy-joggers": { slot: "feet", scale: 1 },
  "desk-plant": { slot: "hand", scale: 1 },
  "golden-whisk": { slot: "hand", scale: 1 },
  skateboard: { slot: "hand", scale: 1.05 },
  "arcade-cabinet": { slot: "hand", scale: 1 },
  "bonsai-kit": { slot: "hand", scale: 1 },
  "electric-guitar": { slot: "hand", scale: 1.05 },
};

export type SlotFit = {
  top?: string;
  bottom?: string;
  left?: string;
  right?: string;
  width: string;
  height?: string;
  transform?: string;
  grip?: boolean;
};

export type FitSlot = OverlaySlot | "clothing";

export type AvatarFit = Partial<Record<FitSlot, SlotFit>>;

const FRAME = 256;

function pct(n: number) {
  return `${(n / FRAME) * 100}%`;
}

function bandBox(data: Uint8ClampedArray, w: number, h: number, y0: number, y1: number) {
  let minx = w;
  let miny = h;
  let maxx = -1;
  let maxy = -1;
  const top = Math.max(0, y0);
  const bot = Math.min(h, y1);
  for (let y = top; y < bot; y += 1) {
    for (let x = 0; x < w; x += 1) {
      if (data[(y * w + x) * 4 + 3] > 16) {
        if (x < minx) minx = x;
        if (y < miny) miny = y;
        if (x > maxx) maxx = x;
        if (y > maxy) maxy = y;
      }
    }
  }
  if (maxx < 0) return null;
  return { minx, miny, maxx, maxy };
}

function boxCX(box: { minx: number; maxx: number }) {
  return (box.minx + box.maxx + 1) / 2;
}

function rightHand(data: Uint8ClampedArray, w: number, h: number, y0: number, y1: number, minX: number) {
  let maxx = -1;
  const ys: number[] = [];
  const top = Math.max(0, y0);
  const bot = Math.min(h, y1);
  for (let y = top; y < bot; y += 1) {
    for (let x = Math.max(0, minX); x < w; x += 1) {
      if (data[(y * w + x) * 4 + 3] > 16) {
        if (x > maxx) {
          maxx = x;
          ys.length = 0;
          ys.push(y);
        } else if (x === maxx) {
          ys.push(y);
        }
      }
    }
  }
  if (maxx < 0 || !ys.length) return null;
  return { x: maxx, y: ys[Math.floor(ys.length / 2)] };
}

function medianSpan(data: Uint8ClampedArray, w: number, h: number, y0: number, y1: number) {
  const spans: number[] = [];
  const top = Math.max(0, y0);
  const bot = Math.min(h, y1);
  for (let y = top; y < bot; y += 1) {
    let minx = w;
    let maxx = -1;
    for (let x = 0; x < w; x += 1) {
      if (data[(y * w + x) * 4 + 3] > 16) {
        if (x < minx) minx = x;
        if (x > maxx) maxx = x;
      }
    }
    if (maxx >= 0) spans.push(maxx - minx + 1);
  }
  if (!spans.length) return 0;
  spans.sort((a, b) => a - b);
  return spans[Math.floor(spans.length / 2)];
}

export function fitFromImageData(data: Uint8ClampedArray, w: number, h: number): AvatarFit | null {
  const full = bandBox(data, w, h, 0, h);
  if (!full) return null;
  const bh = full.maxy - full.miny + 1;
  const y = (t: number) => full.miny + Math.round(bh * t);
  const face = bandBox(data, w, h, y(0.16), y(0.42)) || full;
  const chest = bandBox(data, w, h, y(0.4), y(0.68)) || full;
  const grip = bandBox(data, w, h, y(0.46), y(0.74)) || chest;
  const held = rightHand(data, w, h, y(0.3), y(0.78), chest.maxx + 1);
  const base = bandBox(data, w, h, y(0.74), full.maxy + 1) || full;
  const faceW = medianSpan(data, w, h, y(0.16), y(0.42)) || face.maxx - face.minx + 1;
  const chestW = medianSpan(data, w, h, y(0.4), y(0.68)) || chest.maxx - chest.minx + 1;
  const baseW = medianSpan(data, w, h, y(0.74), full.maxy + 1) || base.maxx - base.minx + 1;
  const legsW = medianSpan(data, w, h, y(0.78), full.maxy + 1) || baseW;
  const garmentW = Math.max(28, Math.min(Math.max(legsW * 1.45, bh * 0.28), bh * 0.36));
  const clothingTop = full.miny + Math.round(bh * 0.3);
  const bottomsTop = full.miny + Math.round(bh * 0.54);
  return {
    head: {
      top: pct(Math.max(0, full.miny - 6)),
      left: pct(boxCX(full)),
      width: pct(Math.max(22, faceW * 1.22)),
    },
    eyewear: {
      top: pct(face.miny),
      left: pct(boxCX(face)),
      width: pct(Math.max(20, faceW * 1.05)),
    },
    neck: {
      top: pct(full.miny + Math.round(bh * 0.34)),
      left: pct(boxCX(chest)),
      width: pct(Math.max(20, Math.min(chestW * 1.7, bh * 0.46))),
    },
    clothing: {
      top: pct(clothingTop),
      left: pct(boxCX(full)),
      width: pct(garmentW),
      height: pct(Math.round(bh * 0.28)),
    },
    hand: {
      top: pct(held ? held.y : grip.miny + (grip.maxy - grip.miny) * 0.08),
      left: pct((held ? held.x : grip.maxx) + 2),
      width: pct(Math.max(20, Math.min(chestW * 0.95, bh * 0.28))),
      grip: true,
    },
    feet: {
      top: pct(bottomsTop),
      left: pct(boxCX(full)),
      width: pct(garmentW),
      height: pct(Math.max(24, full.maxy - bottomsTop - Math.round(bh * 0.02))),
    },
  };
}

export function portraitSrc(character: string, cacheKey: number) {
  const v = cacheKey || 0;
  if (character) return `/v1/avatar/portraits/${character}.png?v=${v}`;
  return `/v1/avatar.png?v=${v}`;
}

export function spriteSrc(character: string, clip: string, cacheKey: number) {
  const v = cacheKey || 0;
  const action = clip || "idle";
  if (character) return `/v1/avatar/sprites/${character}/${action}.png?v=${v}`;
  return "";
}

export function spriteFrameIndex(elapsed: number, duration: number, frames: number, loop: boolean) {
  const n = Math.max(1, frames || 1);
  const d = Math.max(1, duration || 1);
  if (elapsed <= 0) return 0;
  if (!loop && elapsed >= d) return n - 1;
  const t = loop ? elapsed % d : elapsed;
  return Math.min(n - 1, Math.floor((t / d) * n));
}

export function measureAvatarFit(src: string): Promise<AvatarFit | null> {
  return new Promise((resolve) => {
    const img = new Image();
    img.onload = () => {
      try {
        const canvas = document.createElement("canvas");
        canvas.width = FRAME;
        canvas.height = FRAME;
        const ctx = canvas.getContext("2d", { willReadFrequently: true });
        if (!ctx) {
          resolve(null);
          return;
        }
        const sw = Math.min(img.naturalWidth || FRAME, FRAME);
        const sh = Math.min(img.naturalHeight || FRAME, FRAME);
        ctx.drawImage(img, 0, 0, sw, sh, 0, 0, FRAME, FRAME);
        resolve(fitFromImageData(ctx.getImageData(0, 0, FRAME, FRAME).data, FRAME, FRAME));
      } catch {
        resolve(null);
      }
    };
    img.onerror = () => resolve(null);
    img.src = src;
  });
}

export function measureSpriteFits(src: string, frames: number): Promise<(AvatarFit | null)[] | null> {
  return new Promise((resolve) => {
    if (!src) {
      resolve(null);
      return;
    }
    const img = new Image();
    img.onload = () => {
      try {
        const n = Math.max(1, frames || 1);
        const fw = Math.max(1, Math.floor((img.naturalWidth || FRAME) / n));
        const fh = img.naturalHeight || FRAME;
        const canvas = document.createElement("canvas");
        canvas.width = FRAME;
        canvas.height = FRAME;
        const ctx = canvas.getContext("2d", { willReadFrequently: true });
        if (!ctx) {
          resolve(null);
          return;
        }
        const fits: (AvatarFit | null)[] = [];
        for (let i = 0; i < n; i += 1) {
          ctx.clearRect(0, 0, FRAME, FRAME);
          ctx.drawImage(img, i * fw, 0, fw, fh, 0, 0, FRAME, FRAME);
          fits.push(fitFromImageData(ctx.getImageData(0, 0, FRAME, FRAME).data, FRAME, FRAME));
        }
        resolve(fits);
      } catch {
        resolve(null);
      }
    };
    img.onerror = () => resolve(null);
    img.src = src;
  });
}

export function overlayStyle(
  sku: string,
  offsets?: Record<string, AnchorNudge> | null,
  fit?: AvatarFit | null,
): Record<string, string | undefined> | null {
  const row = gearOverlays[sku];
  if (!row) return null;
  const fitted = fitForSku(sku, row.slot, fit);
  const anchor = fitted || SLOT_ANCHORS[row.slot];
  const nudge = offsets?.[row.slot] ?? {};
  const ox = (row.offsetX || 0) + (nudge.x || 0);
  const oy = (row.offsetY || 0) + (nudge.y || 0);
  const scale = row.scale || 1;
  const parts: string[] = [];
  if (fitted?.grip) parts.push("translate(-72%, 0)");
  else if (anchor.transform) parts.push(anchor.transform);
  else parts.push("translateX(-50%)");
  if (ox || oy) parts.push(`translate(${ox}%, ${oy}%)`);
  if (scale !== 1) parts.push(`scale(${scale})`);
  return {
    top: anchor.top,
    bottom: anchor.bottom,
    left: anchor.left,
    right: fitted ? undefined : anchor.right,
    width: anchor.width,
    height: fitted?.height || "auto",
    aspectRatio: fitted?.height ? "auto" : undefined,
    transform: parts.join(" ") || undefined,
  };
}

export type GearOverlayItem = {
  sku?: string;
  url?: string;
  slot?: string;
  anchor?: string;
  scale?: number;
  offset_x?: number;
  offset_y?: number;
  rotation_deg?: number;
};

export function overlaysFromManifest(ids: string[], items: GearOverlayItem[]) {
  if (!Array.isArray(ids) || !Array.isArray(items)) return [];
  const bySku: Record<string, GearOverlayItem> = {};
  for (const row of items) {
    if (row && row.sku) bySku[row.sku] = row;
  }
  return ids.map((id) => bySku[id]).filter((row) => row && row.url && row.slot);
}

const HAND_GRIPS: Record<string, { x: number; y: number }> = {
  pickaxe_diamond: { x: 28, y: 86 },
};

const TOP_SKUS: Record<string, true> = { "cozy-apron": true, "strawberry-bomber": true };
const BOTTOM_SKUS: Record<string, true> = { "cargo-pants": true, "pleated-skirt": true, "cozy-joggers": true };
const GARMENT_CANVAS = 32;
const GARMENT_CONTENT: Record<string, { x: number; y: number; w: number; h: number }> = {
  "cozy-apron": { x: 6, y: 4, w: 20, h: 24 },
  "strawberry-bomber": { x: 10, y: 8, w: 12, h: 18 },
  "cargo-pants": { x: 6, y: 8, w: 20, h: 20 },
  "pleated-skirt": { x: 4, y: 8, w: 24, h: 20 },
  "cozy-joggers": { x: 6, y: 8, w: 20, h: 18 },
};

function pctNum(value?: string) {
  return value ? parseFloat(value) : 0;
}

function fitForSku(sku: string, slot: string, fit?: AvatarFit | null) {
  if (!fit) return null;
  if (TOP_SKUS[sku] && fit.clothing) return fit.clothing;
  if (BOTTOM_SKUS[sku] && fit.feet) return fit.feet;
  return slot ? fit[slot as OverlaySlot] ?? null : null;
}

function garmentBoxStyle(sku: string, fitted: SlotFit) {
  const content = GARMENT_CONTENT[sku];
  if (!content || !fitted.height || !fitted.top) return null;
  const boxW = pctNum(fitted.width);
  const boxH = pctNum(fitted.height);
  const imgW = (boxW * GARMENT_CANVAS) / content.w;
  const imgH = (boxH * GARMENT_CANVAS) / content.h;
  return {
    top: `${pctNum(fitted.top) - (content.y / GARMENT_CANVAS) * imgH}%`,
    width: `${imgW}%`,
    height: `${imgH}%`,
  };
}

export function pngOverlayStyle(
  item: GearOverlayItem,
  offsets?: Record<string, AnchorNudge> | null,
  fit?: AvatarFit | null,
) {
  if (!item) return {};
  const slot = item.anchor || item.slot || "";
  const sku = item.sku || "";
  const fitted = fitForSku(sku, slot, fit);
  const anchor = fitted || SLOT_ANCHORS[slot as OverlaySlot] || {};
  const nudge = offsets && offsets[slot] ? offsets[slot] : { x: 0, y: 0 };
  const garment = Boolean(TOP_SKUS[sku] || BOTTOM_SKUS[sku]);
  const ox = (garment ? 0 : item.offset_x || 0) + (nudge.x || 0);
  const oy = (garment ? 0 : item.offset_y || 0) + (nudge.y || 0);
  const scale = garment ? 1 : item.scale || 1;
  const rot = item.rotation_deg || 0;
  const grip = slot === "hand" ? HAND_GRIPS[sku] || { x: 50, y: 82 } : null;
  const parts: string[] = [];
  if (grip) parts.push(`translate(${-grip.x}%, ${-grip.y}%)`);
  else if (slot !== "hand") parts.push("translate(-50%, 0)");
  else if (anchor.transform) parts.push(anchor.transform);
  if (ox || oy) parts.push(`translate(${ox}%, ${oy}%)`);
  if (scale !== 1) parts.push(`scale(${scale})`);
  if (rot) parts.push(`rotate(${rot}deg)`);
  const style: Record<string, string | undefined> = { transform: parts.join(" ") || undefined };
  if (grip) style.transformOrigin = `${grip.x}% ${grip.y}%`;
  if (fitted) {
    const box = garment ? garmentBoxStyle(sku, fitted) : null;
    style.top = box?.top || fitted.top || "auto";
    style.bottom = box ? "auto" : fitted.bottom || "auto";
    style.left = fitted.left;
    style.right = "auto";
    style.width = box?.width || fitted.width;
    style.height = box?.height || fitted.height || "auto";
  }
  return style;
}
