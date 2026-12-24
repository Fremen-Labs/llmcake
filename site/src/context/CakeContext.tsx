import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { getBalance, getFeed, getGear, postGear, type Claim, type GearItem } from "@/adapters/api";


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

type CakeContextValue = {
  balance: number | null;
  online: boolean;
  error: string;
  owned: Set<string>;
  equipped: Set<string>;
  items: GearItem[];
  feed: FeedEntry[];
  toast: ToastState;
  confettiKey: number;
  toggleItem: (item: { id: string }) => void;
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
  const [online, setOnline] = useState(false);
  const [error, setError] = useState("");
  const [owned, setOwned] = useState<Set<string>>(new Set());
  const [equipped, setEquipped] = useState<Set<string>>(new Set());
  const [items, setItems] = useState<GearItem[]>([]);
  const [feed, setFeed] = useState<FeedEntry[]>([]);
  const [toast, setToast] = useState<ToastState>({ message: "", visible: false });
  const [confettiKey, setConfettiKey] = useState(0);
  const [busy, setBusy] = useState(false);

  const showToast = useCallback((message: string) => {
    setToast({ message, visible: true });
    window.setTimeout(() => {
      setToast((current) => ({ ...current, visible: false }));
    }, 1400);
  }, []);

  const refresh = useCallback(async () => {
    try {
      const [bal, gear, claims] = await Promise.all([getBalance(), getGear(), getFeed()]);
      setBalance(bal.balance);
      setItems(gear);
      setOwned(new Set(gear.filter((item) => item.owned).map((item) => item.id)));
      setEquipped(new Set(gear.filter((item) => item.equipped).map((item) => item.id)));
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

  const toggleItem = useCallback(
    (item: { id: string }) => {
      if (busy) return;
      const alreadyOwned = owned.has(item.id);
      const isEquipped = equipped.has(item.id);
      const nextEquip = alreadyOwned ? !isEquipped : true;
      setBusy(true);
      void postGear(item.id, nextEquip)
        .then(async (result) => {
          if (result.insufficient) {
            showToast("NOT ENOUGH CAKE");
            return;
          }
          if (!result.ok) {
            showToast("The cake did not go through. Try again.");
            return;
          }
          await refresh();
          showToast(alreadyOwned ? (isEquipped ? "UNEQUIPPED" : "EQUIPPED!") : "EQUIPPED!");
          if (!alreadyOwned) setConfettiKey(Date.now());
        })
        .finally(() => setBusy(false));
    },
    [busy, equipped, owned, refresh, showToast],
  );

  const value = useMemo(
    () => ({
      balance,
      online,
      error,
      owned,
      equipped,
      items,
      feed,
      toast,
      confettiKey,
      toggleItem,
      balanceLabel: online && balance !== null ? `${balance.toLocaleString("en-US")} Cake` : "Cake off-line",
    }),
    [balance, online, error, owned, equipped, items, feed, toast, confettiKey, toggleItem],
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
