export type Balance = {
  slices: number;
  spent: number;
  balance: number;
};

export type GearItem = {
  id: string;
  name: string;
  price: number;
  rarity: string;
  category: string;
  blurb: string;
  owned: boolean;
  equipped: boolean;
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

export async function getGear(): Promise<GearItem[]> {
  const response = await fetch("/v1/gear", { headers: { Accept: "application/json" } });
  if (!response.ok) throw new Error("gear");
  const body = await readJson(response);
  if (!body || !Array.isArray(body.items)) throw new Error("gear");
  return body.items as GearItem[];
}

export async function postGear(id: string, equip: boolean): Promise<{ ok: boolean; insufficient: boolean }> {
  const response = await fetch(`/v1/gear/${id}`, {
    method: "POST",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify({ equip }),
  });
  if (response.status === 422) {
    const body = await readJson(response);
    return { ok: false, insufficient: Boolean(body && body.error === "insufficient") };
  }
  if (!response.ok) return { ok: false, insufficient: false };
  return { ok: true, insufficient: false };
}

export async function getFeed(): Promise<Claim[]> {
  const response = await fetch("/v1/feed?limit=8&order=desc", { headers: { Accept: "application/json" } });
  if (!response.ok) throw new Error("feed");
  const body = await readJson(response);
  if (!body || !Array.isArray(body.claims)) throw new Error("feed");
  return body.claims as Claim[];
}
