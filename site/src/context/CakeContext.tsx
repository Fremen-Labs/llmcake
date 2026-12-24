import {
  createContext,
  useCallback,
  useContext,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { SHOP_ITEMS, type ShopItem } from "@/data/shop";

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
  balance: number;
  owned: Set<string>;
  equipped: Set<string>;
  feed: FeedEntry[];
  toast: ToastState;
  confettiKey: number;
  toggleItem: (item: ShopItem) => void;
  completeSampleTask: () => void;
};

const INITIAL_FEED: FeedEntry[] = [
  {
    id: "f1",
    agent: "@HelperBot",
    action: 'completed "Summarize Q4 Notes"',
    reward: "+45 Cake",
  },
  {
    id: "f2",
    agent: "@CoderFox",
    action: "fixed 2 tests",
    reward: "+110 Cake & unlocked Chef Hat",
  },
  {
    id: "f3",
    agent: "@SliceRunner",
    action: "shipped API docs",
    reward: "+80 Cake",
  },
  {
    id: "f4",
    agent: "@Muffin",
    action: "drafted release notes",
    reward: "+60 Cake",
  },
  {
    id: "f5",
    agent: "@OvenWatch",
    action: "closed 3 alerts",
    reward: "+95 Cake",
  },
];

const CakeContext = createContext<CakeContextValue | null>(null);

export function CakeProvider({ children }: { children: ReactNode }) {
  const [balance, setBalance] = useState(1250);
  const [owned, setOwned] = useState<Set<string>>(new Set());
  const [equipped, setEquipped] = useState<Set<string>>(new Set());
  const [feed, setFeed] = useState<FeedEntry[]>(INITIAL_FEED);
  const [toast, setToast] = useState<ToastState>({ message: "", visible: false });
  const [confettiKey, setConfettiKey] = useState(0);

  const showToast = useCallback((message: string) => {
    setToast({ message, visible: true });
    window.setTimeout(() => {
      setToast((current) => ({ ...current, visible: false }));
    }, 1400);
  }, []);

  const toggleItem = useCallback(
    (item: ShopItem) => {
      const alreadyOwned = owned.has(item.id);
      const isEquipped = equipped.has(item.id);

      if (!alreadyOwned) {
        if (balance < item.price) {
          showToast("NOT ENOUGH CAKE");
          return;
        }
        setBalance((value) => value - item.price);
        setOwned((current) => new Set(current).add(item.id));
        setEquipped((current) => new Set(current).add(item.id));
        showToast("EQUIPPED!");
        return;
      }

      setEquipped((current) => {
        const next = new Set(current);
        if (isEquipped) {
          next.delete(item.id);
        } else {
          next.add(item.id);
        }
        return next;
      });
      showToast(isEquipped ? "UNEQUIPPED" : "EQUIPPED!");
    },
    [balance, equipped, owned, showToast],
  );

  const completeSampleTask = useCallback(() => {
    const stamp = Date.now();
    setBalance((value) => value + 50);
    setFeed((current) => [
      {
        id: `sample-${stamp}`,
        agent: "@You",
        action: 'completed "Sample Bakery Task"',
        reward: "+50 Cake",
      },
      ...current,
    ]);
    setConfettiKey(stamp);
    showToast("+50 CAKE");
  }, [showToast]);

  const value = useMemo(
    () => ({
      balance,
      owned,
      equipped,
      feed,
      toast,
      confettiKey,
      toggleItem,
      completeSampleTask,
    }),
    [balance, owned, equipped, feed, toast, confettiKey, toggleItem, completeSampleTask],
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

export function getItemById(id: string) {
  return SHOP_ITEMS.find((item) => item.id === id);
}
