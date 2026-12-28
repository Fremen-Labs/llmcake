export type ShopCategorySlug =
  | "all"
  | "tattoos"
  | "outfits_hats"
  | "desk_objects"
  | "hobbies";

export type Rarity = "common" | "uncommon" | "epic" | "legendary";

export const SHOP_CATEGORIES: { id: ShopCategorySlug; label: string }[] = [
  { id: "all", label: "All" },
  { id: "tattoos", label: "Tattoos" },
  { id: "outfits_hats", label: "Hats" },
  { id: "desk_objects", label: "Desk Objects" },
  { id: "hobbies", label: "Hobbies" },
];

export const RARITY_STYLES: Record<Rarity, string> = {
  common: "bg-tile text-cocoa",
  uncommon: "bg-arcade text-cocoa",
  epic: "bg-frosting text-white",
  legendary: "bg-candle text-cocoa",
};

export function rarityLabel(rarity: string): string {
  const lower = rarity.toLowerCase();
  return lower.charAt(0).toUpperCase() + lower.slice(1);
}
