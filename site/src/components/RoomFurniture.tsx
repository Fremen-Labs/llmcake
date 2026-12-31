import { useEffect, useMemo, useRef, useState } from "react";
import type { FurniturePiece, FurnitureSlot } from "@/adapters/api";

const PLATE = 512;

function slotWidth(row: FurniturePiece, slot: FurnitureSlot, box: { w: number; h: number }): number {
  const stageAspect = box.h > 0 ? box.w / box.h : 0;
  const spriteAspect = Number(row.width) > 0 && Number(row.height) > 0 ? Number(row.width) / Number(row.height) : 0;
  if (!(spriteAspect > 0) || !(stageAspect > 0)) return slot.width;
  return slot.height * spriteAspect / stageAspect;
}

function slotFor(row: FurniturePiece, room: string): FurnitureSlot | null {
  const slot = row.slots && room ? row.slots[room] : undefined;
  if (!slot || !(slot.width > 0) || !(slot.height > 0)) return null;
  return slot;
}

export function RoomFurniture({ pieces, room }: { pieces: FurniturePiece[]; room: string }) {
  const layer = useRef<HTMLDivElement>(null);
  const [box, setBox] = useState({ w: PLATE, h: PLATE });

  useEffect(() => {
    const el = layer.current;
    if (!el) return;
    const measure = () => {
      const w = el.clientWidth;
      const h = el.clientHeight;
      if (w > 0 && h > 0) setBox({ w, h });
    };
    measure();
    if (typeof globalThis.ResizeObserver !== "function") return;
    const observer = new globalThis.ResizeObserver(measure);
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  const placed = useMemo(() => {
    const scale = (box.h / PLATE) * 0.82;
    const seen = new Set<string>();
    return pieces.filter((row, index, all) => {
      if (!row || !row.url) return false;
      if (room !== "kitchen") return true;
      if (seen.has(row.id)) return false;
      seen.add(row.id);
      // Do not draw an identical sprite twice when two entries occupy the same slot.
      return !all.slice(0, index).some((prev) => prev && prev.url === row.url &&
        JSON.stringify(prev.slots?.[room]) === JSON.stringify(row.slots?.[room]));
    }).map((row) => {
      const slot = slotFor(row, room);
      if (slot) {
        const top = slot.anchor === "bottom" && Number.isFinite(Number(slot.bottom_y))
          ? Number(slot.bottom_y) - slot.height
          : slot.top;
        const fitted = room === "bedroom" || room === "living_room" || room === "bathroom" || room === "kitchen";
        const width = fitted ? slotWidth(row, slot, box) : null;
        return {
          ...row,
          style: {
            left: `${width == null ? slot.left : slot.left + (slot.width - width) / 2}%`,
            top: `${top}%`,
            height: `${slot.height}%`,
            width: width == null ? "auto" : `${width}%`,
            zIndex: Number.isFinite(slot.z) ? slot.z : 2,
          },
        };
      }
      const srcW = Number(row.width) > 0 ? Number(row.width) : 96;
      const srcH = Number(row.height) > 0 ? Number(row.height) : 96;
      const pw = srcW * scale;
      const ph = srcH * scale;
      const x = Number.isFinite(Number(row.x)) ? Number(row.x) : 2;
      const y = Number.isFinite(Number(row.y)) ? Number(row.y) : 50;
      const left = Math.max(0, Math.min((x / 100) * box.w, box.w - pw));
      const top = Math.max(0, Math.min((y / 100) * box.h, box.h - ph));
      return {
        ...row,
        style: {
          height: `${ph}px`,
          width: `${pw}px`,
          left: `${left}px`,
          top: `${top}px`,
          zIndex: 2,
        },
      };
    });
  }, [box, pieces, room]);

  return (
    <div ref={layer} className="room-furniture-layer">
      {placed.map((piece) => (
        <img
          key={piece.id}
          alt=""
          className="room-furniture"
          data-testid={`room-furniture-${piece.id}`}
          draggable={false}
          src={piece.url}
          style={piece.style}
        />
      ))}
    </div>
  );
}
