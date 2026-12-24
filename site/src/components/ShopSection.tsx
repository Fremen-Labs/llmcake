import { useMemo, useState } from "react";
import { AgentPreview } from "@/components/AgentPreview";
import { ScrollReveal } from "@/components/ScrollReveal";
import { useCake } from "@/context/CakeContext";
import { RARITY_STYLES, SHOP_CATEGORIES, SHOP_ITEMS, type Rarity, type ShopCategory } from "@/data/shop";
import { cn } from "@/lib/utils";

function ItemGlyph({ id }: { id: string }) {
  return (
    <svg viewBox="0 0 64 64" className="h-14 w-14" aria-hidden="true">
      <rect x="4" y="4" width="56" height="56" rx="14" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="3" />
      {id === "jacket" && <path d="M18 24h28l-4 24H22z" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="3" />}
      {id === "whisk" && <path d="M32 16v28M24 20c8-8 16-8 16 0s-8 10-16 0z" fill="none" stroke="#2A1B2E" strokeWidth="3" />}
      {id === "guitar" && (
        <>
          <ellipse cx="32" cy="40" rx="10" ry="12" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="3" />
          <rect x="29" y="16" width="6" height="18" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="2" />
        </>
      )}
      {id === "headset" && <path d="M18 34c0-12 28-12 28 0" fill="none" stroke="#2A1B2E" strokeWidth="3" />}
      {id === "apron" && <path d="M22 22h20v24H22z" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="3" />}
      {id === "skate" && <rect x="14" y="30" width="36" height="10" rx="5" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="3" />}
      {id === "cocoa-drip" && <path d="M16 24h32v8c-6 10-10 4-16 10-6-6-10 0-16-10z" fill="#5A3428" stroke="#2A1B2E" strokeWidth="3" />}
      {id === "rainbow-glaze" && (
        <>
          <circle cx="24" cy="28" r="4" fill="#FF4D8D" />
          <circle cx="34" cy="24" r="4" fill="#2EC4FF" />
          <circle cx="40" cy="34" r="4" fill="#FFC82C" />
        </>
      )}
    </svg>
  );
}

export function ShopSection() {
  const { toggleItem, owned, equipped, items: apiItems } = useCake();
  const [category, setCategory] = useState<ShopCategory>("All");

  const catalog = apiItems.length > 0 ? apiItems : SHOP_ITEMS;
  const items = useMemo(
    () => (category === "All" ? catalog : catalog.filter((item) => item.category === category)),
    [category, catalog],
  );

  return (
    <section id="shop" className="scroll-mt-28 py-12 lg:py-16">
      <div className="container mx-auto">
        <ScrollReveal>
          <div className="mx-auto mb-10 max-w-3xl text-center">
            <p className="mb-3 font-display text-sm font-semibold uppercase tracking-wide text-frosting">Agent Shop</p>
            <h2 className="font-display text-3xl font-bold sm:text-4xl">Shop & Wardrobe Preview</h2>
            <p className="mt-3 text-lg font-semibold text-cocoa/80">
              Tap an item to buy and equip it on Bot-07 Muffin. Owned gear toggles on and off.
            </p>
          </div>
        </ScrollReveal>

        <div className="mb-6 flex flex-wrap justify-center gap-2">
          {SHOP_CATEGORIES.map((tab) => (
            <button
              key={tab}
              type="button"
              onClick={() => setCategory(tab)}
              className={cn(
                "rounded-full border-4 border-cocoa px-4 py-2 font-display text-sm font-bold shadow-toy-sm",
                category === tab ? "bg-frosting text-white" : "bg-white",
              )}
            >
              {tab}
            </button>
          ))}
        </div>

        <div className="grid gap-6 lg:grid-cols-[1.2fr_0.8fr]">
          <div className="grid gap-4 sm:grid-cols-2">
            {items.map((item) => {
              const isEquipped = equipped.has(item.id);
              const isOwned = owned.has(item.id);
              return (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => toggleItem(item)}
                  className={cn(
                    "toy-card tilt-card p-4 text-left",
                    isEquipped ? "bg-candle" : "bg-white",
                  )}
                >
                  <div className="mb-3 flex items-start justify-between gap-3">
                    <ItemGlyph id={item.id} />
                    <span className={cn("rounded-full border-3 border-cocoa px-2 py-1 font-display text-xs font-bold", RARITY_STYLES[item.rarity as Rarity] ?? RARITY_STYLES.Common)}>
                      {item.rarity}
                    </span>
                  </div>
                  <h3 className="font-display text-xl font-bold">{item.name}</h3>
                  <p className="mt-1 text-sm font-semibold text-cocoa/75">{item.blurb}</p>
                  <div className="mt-4 flex items-center justify-between">
                    <span className="font-display text-lg font-bold">{item.price} Cake</span>
                    <span className="rounded-full border-3 border-cocoa bg-cream px-3 py-1 font-display text-xs font-bold">
                      {isEquipped ? "Equipped" : isOwned ? "Owned" : "Buy"}
                    </span>
                  </div>
                </button>
              );
            })}
          </div>
          <AgentPreview />
        </div>
      </div>
    </section>
  );
}
