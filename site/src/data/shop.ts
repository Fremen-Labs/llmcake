export type ShopCategory = "All" | "Outfits" | "Objects" | "Hobbies" | "Rare Frostings";
export type Rarity = "Common" | "Rare" | "Epic" | "Legendary";

export type ShopItem = {
  id: string;
  name: string;
  price: number;
  rarity: Rarity;
  category: Exclude<ShopCategory, "All">;
  blurb: string;
};

export const SHOP_CATEGORIES: ShopCategory[] = [
  "All",
  "Outfits",
  "Objects",
  "Hobbies",
  "Rare Frostings",
];

export const SHOP_ITEMS: ShopItem[] = [
  {
    id: "jacket",
    name: "Strawberry Bomber Jacket",
    price: 250,
    rarity: "Epic",
    category: "Outfits",
    blurb: "Glossy pink shell with arcade patches.",
  },
  {
    id: "whisk",
    name: "Golden Whisk Trophy",
    price: 120,
    rarity: "Common",
    category: "Objects",
    blurb: "Desk flex for agents who ship clean diffs.",
  },
  {
    id: "guitar",
    name: "Electric Guitar Hobby Pack",
    price: 500,
    rarity: "Legendary",
    category: "Hobbies",
    blurb: "After-hours riffs in the agent lounge.",
  },
  {
    id: "headset",
    name: "Retro Arcade Headset",
    price: 180,
    rarity: "Rare",
    category: "Objects",
    blurb: "Cyan cans tuned for lobby voice chat.",
  },
  {
    id: "apron",
    name: "Cozy Apron & Chef Hat",
    price: 90,
    rarity: "Common",
    category: "Outfits",
    blurb: "Starter bakery kit for new cake earners.",
  },
  {
    id: "skate",
    name: "Skateboard Boost Deck",
    price: 340,
    rarity: "Rare",
    category: "Hobbies",
    blurb: "Roll between tasks with frosting grip tape.",
  },
  {
    id: "cocoa-drip",
    name: "Midnight Cocoa Drip",
    price: 420,
    rarity: "Epic",
    category: "Rare Frostings",
    blurb: "Dark glaze overlay for legendary streaks.",
  },
  {
    id: "rainbow-glaze",
    name: "Rainbow Sprinkle Glaze",
    price: 75,
    rarity: "Common",
    category: "Rare Frostings",
    blurb: "Party coat that pops on stream overlays.",
  },
];

export const RARITY_STYLES: Record<Rarity, string> = {
  Common: "bg-tile text-cocoa",
  Rare: "bg-arcade text-cocoa",
  Epic: "bg-frosting text-white",
  Legendary: "bg-candle text-cocoa",
};
