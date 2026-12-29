import { analyzeWalkLimbs, paintEndPose, paintWalkFrame, WALK_FRAME, type WalkLimbAnalysis } from "@/domain/walkCycle";

export type WalkSpritePack = {
  analysis: WalkLimbAnalysis;
  stride: HTMLCanvasElement[];
  poses: Record<string, HTMLCanvasElement | null>;
  idle: HTMLCanvasElement | null;
};

function loadImage(src: string) {
  return new Promise<HTMLImageElement | null>((resolve) => {
    if (!src || typeof globalThis.Image === "undefined") {
      resolve(null);
      return;
    }
    const img = new globalThis.Image();
    img.onload = () => resolve(img);
    img.onerror = () => resolve(null);
    img.src = src;
  });
}

function framePixels(img: HTMLImageElement) {
  const canvas = globalThis.document.createElement("canvas");
  canvas.width = WALK_FRAME;
  canvas.height = WALK_FRAME;
  const ctx = canvas.getContext("2d", { willReadFrequently: true });
  if (!ctx) return null;
  const frames = Math.max(1, Math.round((img.naturalWidth || WALK_FRAME) / WALK_FRAME));
  const fw = Math.max(1, Math.floor((img.naturalWidth || WALK_FRAME) / frames));
  ctx.drawImage(img, 0, 0, fw, img.naturalHeight || WALK_FRAME, 0, 0, WALK_FRAME, WALK_FRAME);
  return ctx.getImageData(0, 0, WALK_FRAME, WALK_FRAME);
}

function canvasFrom(pixels: Uint8ClampedArray) {
  const canvas = globalThis.document.createElement("canvas");
  canvas.width = WALK_FRAME;
  canvas.height = WALK_FRAME;
  const ctx = canvas.getContext("2d");
  if (!ctx) return null;
  const image = ctx.createImageData(WALK_FRAME, WALK_FRAME);
  image.data.set(pixels);
  ctx.putImageData(image, 0, 0);
  return canvas;
}

export async function buildWalkSprites(src: string): Promise<WalkSpritePack | null> {
  const img = await loadImage(src);
  if (!img) return null;
  const frame = framePixels(img);
  if (!frame) return null;
  const analysis = analyzeWalkLimbs(frame.data);
  const stride: HTMLCanvasElement[] = [];
  const scratch = new Uint8ClampedArray(WALK_FRAME * WALK_FRAME * 4);
  for (let i = 0; i < 4; i += 1) {
    paintWalkFrame(frame.data, analysis, i, scratch);
    const canvas = canvasFrom(scratch);
    if (canvas) stride.push(canvas);
  }
  const poses: Record<string, HTMLCanvasElement | null> = {};
  for (const kind of ["anticipate", "breathe", "glance"] as const) {
    paintEndPose(frame.data, analysis, kind, scratch);
    poses[kind] = canvasFrom(scratch);
  }
  return { analysis, stride, poses, idle: canvasFrom(frame.data) };
}

export function drawWalkSprite(
  canvas: HTMLCanvasElement | null,
  pack: WalkSpritePack | null,
  pose: string,
  stride: number,
) {
  if (!canvas || !pack) return;
  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  canvas.width = WALK_FRAME;
  canvas.height = WALK_FRAME;
  ctx.imageSmoothingEnabled = false;
  let src = pack.idle;
  if (pose === "walk") src = pack.stride[stride] || pack.stride[0];
  else if (pose === "anticipate" || pose === "breathe" || pose === "glance") src = pack.poses[pose] || pack.idle;
  if (src) ctx.drawImage(src, 0, 0);
}
