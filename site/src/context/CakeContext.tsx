import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import {
  getBalance,
  getFeed,
  getGear,
  postGear,
  postWishlist,
  type Balance,
  type Claim,
  type GearItem,
} from "@/adapters/api";

export type FeedEntry = {
  id: string;
  agent: string;
  action: string;
  reward: string;
};

type ToastState = {
  message: string;
  visible: boolean;
};

const DEFAULT_BALANCE: Balance = {
  slices: 0,
  spent: 0,
  balance: 0,
  slices_per_cake: 7,
  full_cakes: 0,
  cake_progress: 0,
  baker_rank: 1,
  baker_rank_title: "Crumb Rookie",
  next_rank_slices: 5,
};

type CakeContextValue = {
  balance: number | null;
  balanceInfo: Balance;
  online: boolean;
  error: string;
  owned: Set<string>;
  equipped: Set<string>;
  wishlistId: string;
  items: GearItem[];
  feed: FeedEntry[];
  toast: ToastState;
  confettiKey: number;
  toggleItem: (item: { id: string }) => void;
  pinWishlist: (itemId: string) => void;
  balanceLabel: string;
};

const CakeContext = createContext<CakeContextValue | null>(null);

function claimsToFeed(claims: Claim[]): FeedEntry[] {
  return claims.map((claim) => ({
    id: claim.id,
    agent: "You",
    action: `got ${claim.cake_name}`,
    reward: claim.size_label,
  }));
}

export function CakeProvider({ children }: { children: ReactNode }) {
  const [balance, setBalance] = useState<number | null>(null);
  const [balanceInfo, setBalanceInfo] = useState<Balance>(DEFAULT_BALANCE);
  const [online, setOnline] = useState(false);
  const [error, setError] = useState("");
  const [owned, setOwned] = useState<Set<string>>(new Set());
  const [equipped, setEquipped] = useState<Set<string>>(new Set());
  const [wishlistId, setWishlistId] = useState("");
  const [items, setItems] = useState<GearItem[]>([]);
  const [feed, setFeed] = useState<FeedEntry[]>([]);
  const [toast, setToast] = useState<ToastState>({ message: "", visible: false });
  const [confettiKey, setConfettiKey] = useState(0);
  const [busy, setBusy] = useState(false);

  const showToast = useCallback((message: string) => {
    setToast({ message, visible: true });
    window.setTimeout(() => {
      setToast((current) => ({ ...current, visible: false }));
    }, 2200);
  }, []);

  const refresh = useCallback(async () => {
    try {
      const [bal, gear, claims] = await Promise.all([getBalance(), getGear(), getFeed()]);
      setBalance(bal.balance);
      setBalanceInfo(bal);
      setItems(gear.items);
      setWishlistId(gear.wishlist_id);
      setOwned(new Set(gear.items.filter((item) => item.owned).map((item) => item.id)));
      setEquipped(new Set(gear.items.filter((item) => item.equipped).map((item) => item.id)));
      setFeed(claimsToFeed(claims));
      setOnline(true);
      setError("");
    } catch {
      setOnline(false);
      setError("The bakery API is not reachable. Cake is not invented.");
      setBalance(null);
    }
  }, []);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  useEffect(() => {
    const KONAMI = [
      "ArrowUp",
      "ArrowUp",
      "ArrowDown",
      "ArrowDown",
      "ArrowLeft",
      "ArrowRight",
      "ArrowLeft",
      "ArrowRight",
      "b",
      "a",
    ];
    let cursor = 0;
    const onKeyDown = (event: KeyboardEvent) => {
      const expected = KONAMI[cursor];
      if (event.key === expected || event.key.toLowerCase() === expected) {
        cursor += 1;
        if (cursor === KONAMI.length) {
          cursor = 0;
          setConfettiKey(Date.now());
          showToast("30 LIVES UNLOCKED — STILL 0 FREE CAKE (ADR-0003)");
        }
      } else {
        cursor = event.key === KONAMI[0] ? 1 : 0;
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [showToast]);

  const toggleItem = useCallback(
    (item: { id: string }) => {
      if (busy) return;
      const alreadyOwned = owned.has(item.id);
      const isEquipped = equipped.has(item.id);
      const nextEquip = alreadyOwned ? !isEquipped : true;
      setBusy(true);
      void postGear(item.id, nextEquip)
        .then(async (result) => {
          if (result.rankLocked) {
            showToast(result.reason.toUpperCase());
            return;
          }
          if (result.insufficient) {
            showToast("NOT ENOUGH SLICES");
            return;
          }
          if (!result.ok) {
            showToast("The cake did not go through. Try again.");
            return;
          }
          await refresh();
          showToast(alreadyOwned ? (isEquipped ? "UNEQUIPPED" : "EQUIPPED!") : "UNLOCKED & EQUIPPED!");
          if (!alreadyOwned) setConfettiKey(Date.now());
        })
        .finally(() => setBusy(false));
    },
    [busy, equipped, owned, refresh, showToast],
  );

  const pinWishlist = useCallback(
    (itemId: string) => {
      void postWishlist(itemId).then((res) => {
        if (res.ok) {
          setWishlistId(res.wishlist_id);
          showToast(res.wishlist_id ? "PINNED TO WISHLIST ★" : "WISHLIST UNPINNED");
        }
      });
    },
    [showToast],
  );

  const value = useMemo(
    () => ({
      balance,
      balanceInfo,
      online,
      error,
      owned,
      equipped,
      wishlistId,
      items,
      feed,
      toast,
      confettiKey,
      toggleItem,
      pinWishlist,
      balanceLabel:
        online && balance !== null
          ? `${balance.toLocaleString("en-US")} ${balance === 1 ? "Slice" : "Slices"}`
          : "Cake off-line",
    }),
    [balance, balanceInfo, online, error, owned, equipped, wishlistId, items, feed, toast, confettiKey, toggleItem, pinWishlist],
  );

  return <CakeContext.Provider value={value}>{children}</CakeContext.Provider>;
}

export function useCake() {
  const context = useContext(CakeContext);
  if (!context) {
    throw new Error("useCake must be used within CakeProvider");
  }
  return context;
}
