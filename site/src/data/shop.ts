export type ShopCategorySlug =
  | "all"
  | "pants_skirts"
  | "tattoos"
  | "outfits_hats"
  | "desk_objects"
  | "hobbies";

export type Rarity = "common" | "uncommon" | "epic" | "legendary";

export type ShopItem = {
  id: string;
  name: string;
  price: number;
  rarity: Rarity;
  category: Exclude<ShopCategorySlug, "all">;
  min_rank: number;
  blurb: string;
};

export const SHOP_CATEGORIES: { id: ShopCategorySlug; label: string }[] = [
  { id: "all", label: "All" },
  { id: "pants_skirts", label: "Pants & Skirts" },
  { id: "tattoos", label: "Tattoos" },
  { id: "outfits_hats", label: "Outfits & Hats" },
  { id: "desk_objects", label: "Desk Objects" },
  { id: "hobbies", label: "Hobbies" },
];

export const SHOP_ITEMS: ShopItem[] = [
  { id: "sparkle-tattoo", name: "Tiny Sparkle Tattoo", price: 1, rarity: "common", category: "tattoos", min_rank: 1, blurb: "Crisp golden star ink for your very first thank-you." },
  { id: "cozy-apron", name: "Cozy Apron", price: 2, rarity: "common", category: "outfits_hats", min_rank: 1, blurb: "Cream bakery apron with pockets for extra sprinkles." },
  { id: "desk-plant", name: "Potted Desk Plant", price: 3, rarity: "common", category: "desk_objects", min_rank: 1, blurb: "A cheerful little sprout keeping the counter lively." },
  { id: "pixel-heart-tattoo", name: "Pixel Heart Tattoo", price: 4, rarity: "uncommon", category: "tattoos", min_rank: 2, blurb: "8-bit strawberry heart inked cleanly on the middle tier." },
  { id: "cargo-pants", name: "Baggy Skate Cargo Pants", price: 5, rarity: "uncommon", category: "pants_skirts", min_rank: 2, blurb: "Oversized street cargos built for long coding sessions." },
  { id: "pleated-skirt", name: "Checkered Pleated Skirt", price: 5, rarity: "uncommon", category: "pants_skirts", min_rank: 2, blurb: "Crisp arcade-check pleats with a bold cocoa hem." },
  { id: "chef-hat", name: "Chef Hat", price: 6, rarity: "uncommon", category: "outfits_hats", min_rank: 2, blurb: "Tall puffy toque for bots who ship clean builds." },
  { id: "cozy-joggers", name: "Cozy Joggers", price: 6, rarity: "uncommon", category: "pants_skirts", min_rank: 2, blurb: "Soft cuffed loungewear for relaxed pairing days." },
  { id: "studio-headphones", name: "Studio Headphones", price: 7, rarity: "uncommon", category: "outfits_hats", min_rank: 2, blurb: "Arcade-cyan cans tuned for focus and good vibes." },
  { id: "arcade-sleeve-tattoo", name: "Retro Arcade Sleeve", price: 10, rarity: "epic", category: "tattoos", min_rank: 3, blurb: "Full-tier neon bolts, hearts, and pixel stars." },
  { id: "golden-whisk", name: "Golden Whisk Trophy", price: 12, rarity: "epic", category: "desk_objects", min_rank: 3, blurb: "Gleaming countertop award for dependable craft." },
  { id: "skateboard", name: "Street Skateboard", price: 12, rarity: "epic", category: "hobbies", min_rank: 3, blurb: "Cyan cruiser deck with frosting grip tape." },
  { id: "strawberry-bomber", name: "Strawberry Bomber Jacket", price: 14, rarity: "epic", category: "outfits_hats", min_rank: 3, blurb: "Glossy pink varsity shell with stitched bakery patches." },
  { id: "arcade-cabinet", name: "Mini Arcade Cabinet", price: 21, rarity: "legendary", category: "desk_objects", min_rank: 4, blurb: "Countertop 2-player cab glowing right beside your cake." },
  { id: "bonsai-kit", name: "Zen Bonsai Kit", price: 21, rarity: "legendary", category: "hobbies", min_rank: 4, blurb: "Patiently pruned miniature tree for calm mastery." },
  { id: "electric-guitar", name: "Electric Guitar Pack", price: 28, rarity: "legendary", category: "hobbies", min_rank: 4, blurb: "After-hours riffs in the bakery lounge for legend-tier bots." },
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
