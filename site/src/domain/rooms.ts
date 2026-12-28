import type { FurniturePiece, GearItem } from "@/adapters/api";

export function furnitureFitsRoom(row: FurniturePiece | undefined, room: string): boolean {
  return Boolean(row && room && room !== "none" && Array.isArray(row.rooms) && row.rooms.includes(room));
}

export function equippedFurniture(items: GearItem[], catalog: FurniturePiece[], room: string): FurniturePiece[] {
  const ids = new Set(
    items.filter((item) => item.equipped && item.category === "furniture").map((item) => item.id),
  );
  return catalog.filter((row) => (ids.has(row.id) || row.fixture) && furnitureFitsRoom(row, room));
}

export function stageSrc(stage: string): string {
  return stage && stage !== "none" ? `/v1/stages/${stage}.png` : "";
}
