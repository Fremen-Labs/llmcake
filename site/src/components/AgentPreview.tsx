import { CakeMascot } from "@/components/CakeMascot";
import { useCake } from "@/context/CakeContext";
import { SHOP_ITEMS } from "@/data/shop";

export function AgentPreview() {
  const { equipped, balanceInfo, balanceLabel, items, wishlistId, pinWishlist } = useCake();
  const catalog = items.length > 0 ? items : SHOP_ITEMS.map((it) => ({ ...it, owned: false, equipped: false }));
  const unowned = catalog.filter((it) => !it.owned);
  const target = (wishlistId ? unowned.find((it) => it.id === wishlistId) : undefined) ?? unowned[0] ?? null;
  const pct = target && target.price > 0 ? Math.min(100, Math.round((balanceInfo.balance / target.price) * 100)) : 100;
  const remaining = target ? Math.max(0, target.price - balanceInfo.balance) : 0;
  const slots = Array.from({ length: balanceInfo.slices_per_cake || 7 }, (_, i) => i < balanceInfo.cake_progress);

  return (
    <aside className="toy-card overflow-hidden bg-cream p-5">
      <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
        <div>
          <p className="font-display text-xs font-bold uppercase tracking-wide text-frosting">
            Rank {balanceInfo.baker_rank} · {balanceInfo.baker_rank_title}
          </p>
          <h3 className="font-display text-2xl font-bold">Living Cake Mascot</h3>
        </div>
        <div className="rounded-full border-4 border-cocoa bg-candle px-3 py-1 font-display text-sm font-bold shadow-toy-sm">
          {balanceLabel}
        </div>
      </div>

      <div className="mb-4 rounded-[1.4rem] border-4 border-cocoa bg-white p-3">
        <CakeMascot compact showBadge={false} />
      </div>

      {/* Mixing Bowl 7-slice meter */}
      <div className="mb-4 rounded-2xl border-3 border-cocoa bg-white p-3.5">
        <div className="mb-2 flex items-center justify-between text-xs font-bold uppercase">
          <span className="font-display text-frosting">Mixing Bowl · Next Full Cake</span>
          <span className="font-display">{balanceInfo.cake_progress}/{balanceInfo.slices_per_cake} slices</span>
        </div>
        <div className="grid grid-cols-7 gap-1.5">
          {slots.map((filled, idx) => (
            <span
              key={idx}
              className={`grid h-8 place-items-center rounded-lg border-3 border-cocoa font-display text-xs font-bold ${
                filled ? "bg-frosting text-white" : "bg-cream text-cocoa/50"
              }`}
            >
              {idx + 1}
            </span>
          ))}
        </div>
      </div>

      {/* Pinned Wishlist */}
      {target && (
        <div className="mb-4 rounded-2xl border-3 border-cocoa bg-white p-3.5">
          <div className="mb-1 flex items-center justify-between gap-2">
            <span className="font-display text-xs font-bold uppercase text-frosting">Pinned Wishlist</span>
            {wishlistId && (
              <button
                type="button"
                onClick={() => pinWishlist("")}
                className="font-display text-xs font-bold underline"
              >
                Unpin
              </button>
            )}
          </div>
          <p className="font-display text-base font-bold">{target.name}</p>
          <p className="mb-2 text-xs font-semibold text-cocoa/75">
            {Math.min(balanceInfo.balance, target.price)}/{target.price} slices
            {remaining > 0 ? ` — ${remaining} left` : balanceInfo.baker_rank < target.min_rank ? ` — Needs Rank ${target.min_rank}` : " — Ready!"}
          </p>
          <div className="h-4 overflow-hidden rounded-full border-3 border-cocoa bg-cream">
            <div
              className="h-full bg-gradient-to-r from-arcade to-frosting transition-all"
              style={{ width: `${pct}%` }}
            />
          </div>
        </div>
      )}

      <ul className="flex flex-wrap gap-2">
        {equipped.size === 0 ? (
          <li className="rounded-full border-3 border-cocoa bg-tile px-3 py-1 text-xs font-bold">No gear equipped</li>
        ) : (
          [...equipped].map((id) => (
            <li key={id} className="rounded-full border-3 border-cocoa bg-white px-3 py-1 text-xs font-bold">
              {catalog.find((item) => item.id === id)?.name ?? id}
            </li>
          ))
        )}
      </ul>
    </aside>
  );
}
