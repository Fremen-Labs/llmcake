export type Balance = {
  slices: number;
  spent: number;
  balance: number;
  slices_per_cake: number;
  full_cakes: number;
  cake_progress: number;
  baker_rank: number;
  baker_rank_title: string;
  next_rank_slices: number;
};

export type GearItem = {
  id: string;
  name: string;
  price: number;
  cost?: number;
  rarity: string;
  category: string;
  min_rank: number;
  blurb: string;
  owned: boolean;
  equipped: boolean;
};

export type GearResponse = {
  items: GearItem[];
  wishlist_id: string;
};

export type Claim = {
  id: string;
  cake_name: string;
  size_label: string;
  created_unix_ms: number;
};

export type Feed = {
  claims: Claim[];
};

async function readJson(response: Response) {
  try {
    return await response.json();
  } catch {
    return null;
  }
}

export async function getBalance(): Promise<Balance> {
  const response = await fetch("/v1/balance", { headers: { Accept: "application/json" } });
  if (!response.ok) throw new Error("balance");
  const body = await readJson(response);
  if (!body || typeof body.balance !== "number") throw new Error("balance");
  return body as Balance;
}

export type GearCatalog = {
  items: Array<GearItem & { slot?: string }>;
  slots: string[];
  palette: { skin: string[]; hair: string[]; bg: string[] };
  slot_items: Record<string, string[]>;
};

export async function getGearCatalog(): Promise<GearCatalog> {
  const response = await fetch("/v1/gear/catalog", { headers: { Accept: "application/json" } });
  if (!response.ok) throw new Error("catalog");
  const body = await readJson(response);
  if (!body || !Array.isArray(body.items)) throw new Error("catalog");
  return body as GearCatalog;
}

export async function getGear(): Promise<GearResponse> {
  const response = await fetch("/v1/gear", { headers: { Accept: "application/json" } });
  if (!response.ok) throw new Error("gear");
  const body = await readJson(response);
  if (!body || !Array.isArray(body.items)) throw new Error("gear");
  return {
    items: body.items as GearItem[],
    wishlist_id: typeof body.wishlist_id === "string" ? body.wishlist_id : "",
  };
}

export async function postGear(
  id: string,
  equip: boolean,
): Promise<{ ok: boolean; insufficient: boolean; rankLocked: boolean; reason: string }> {
  const response = await fetch(`/v1/gear/${encodeURIComponent(id)}`, {
    method: "POST",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify({ equip }),
  });
  if (response.status === 409) {
    const body = await readJson(response);
    return {
      ok: false,
      insufficient: false,
      rankLocked: true,
      reason: body && typeof body.reason === "string" ? body.reason : "Baker Rank too low",
    };
  }
  if (response.status === 422) {
    const body = await readJson(response);
    return {
      ok: false,
      insufficient: Boolean(body && body.error === "insufficient"),
      rankLocked: false,
      reason: "",
    };
  }
  if (!response.ok) return { ok: false, insufficient: false, rankLocked: false, reason: "" };
  return { ok: true, insufficient: false, rankLocked: false, reason: "" };
}

export async function postWishlist(itemId: string): Promise<{ ok: boolean; wishlist_id: string }> {
  const response = await fetch("/v1/gear/wishlist", {
    method: "POST",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify({ item_id: itemId }),
  });
  if (!response.ok) return { ok: false, wishlist_id: "" };
  const body = await readJson(response);
  return {
    ok: true,
    wishlist_id: body && typeof body.wishlist_id === "string" ? body.wishlist_id : "",
  };
}

export type AvatarClip = {
  frames: number;
  frame_width: number;
  frame_height: number;
  duration_ms: number;
  loop: boolean;
};

export type AvatarAnimations = {
  idle?: AvatarClip;
  wave?: AvatarClip;
  celebrate?: AvatarClip;
};

export type AvatarCharacter = {
  id: string;
  display_name: string;
  animations?: AvatarAnimations;
};

export async function getAvatarOptions(): Promise<{
  avatar: Record<string, unknown>;
  characters: AvatarCharacter[];
}> {
  const response = await fetch("/v1/avatar/options", { headers: { Accept: "application/json" } });
  if (!response.ok) throw new Error("avatar");
  const body = await readJson(response);
  if (!body || typeof body.avatar !== "object" || body.avatar === null) throw new Error("avatar");
  const characters = Array.isArray(body.characters) ? (body.characters as AvatarCharacter[]) : [];
  return { avatar: body.avatar as Record<string, unknown>, characters };
}

export async function patchAvatar(avatar: Record<string, unknown>): Promise<boolean> {
  const response = await fetch("/v1/avatar", {
    method: "PATCH",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify(avatar),
  });
  return response.ok;
}

export async function getFeed(): Promise<Claim[]> {
  const response = await fetch("/v1/feed?limit=8&order=desc", { headers: { Accept: "application/json" } });
  if (!response.ok) throw new Error("feed");
  const body = await readJson(response);
  if (!body || !Array.isArray(body.claims)) throw new Error("feed");
  return body.claims as Claim[];
}
