import { useCake } from "@/context/CakeContext";
import { SHOP_ITEMS } from "@/data/shop";
import { formatCake } from "@/lib/utils";

export function AgentPreview() {
  const { equipped, balance } = useCake();
  const has = (id: string) => equipped.has(id);

  return (
    <aside className="toy-card tilt-card overflow-hidden bg-cream p-5">
      <div className="mb-4 flex items-center justify-between gap-3">
        <div>
          <p className="font-display text-sm font-semibold uppercase tracking-wide text-frosting">Live preview</p>
          <h3 className="font-display text-2xl font-bold">Bot-07 “Muffin”</h3>
        </div>
        <div className="rounded-full border-4 border-cocoa bg-candle px-3 py-1 font-display text-sm font-bold shadow-toy-sm">
          {formatCake(balance)}
        </div>
      </div>

      <div className="relative mx-auto mb-4 h-[280px] w-full max-w-[280px] rounded-[1.4rem] border-4 border-cocoa bg-white">
        <svg viewBox="0 0 280 280" className="h-full w-full" aria-hidden="true">
          <rect x="18" y="18" width="244" height="244" rx="28" fill="#FFF7EA" />
          {has("rainbow-glaze") && (
            <g>
              <circle cx="48" cy="54" r="5" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="2" />
              <circle cx="232" cy="70" r="5" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="2" />
              <circle cx="58" cy="220" r="5" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="2" />
              <circle cx="220" cy="214" r="5" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="2" />
            </g>
          )}
          {has("cocoa-drip") && (
            <path d="M40 46c20 18 40 8 58 20 22-16 48-8 70 10 18-14 40-8 62 8v18c-20-12-40-8-58 4-24-16-50-12-72 4-18-12-38-10-60 4z" fill="#5A3428" opacity="0.85" />
          )}

          {has("skate") && (
            <g>
              <rect x="78" y="232" width="124" height="16" rx="8" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="3" />
              <circle cx="100" cy="252" r="8" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3" />
              <circle cx="180" cy="252" r="8" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3" />
            </g>
          )}

          <ellipse cx="140" cy="228" rx="54" ry="10" fill="#2A1B2E" opacity="0.15" />
          <rect x="92" y="118" width="96" height="96" rx="28" fill={has("jacket") ? "#FF4D8D" : "#2EC4FF"} stroke="#2A1B2E" strokeWidth="4" />
          {has("apron") && (
            <path d="M108 150h64v58c0 10-12 16-32 16s-32-6-32-16z" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="3" />
          )}
          <rect x="104" y="62" width="72" height="64" rx="22" fill="#FFF1C9" stroke="#2A1B2E" strokeWidth="4" />
          {has("apron") && (
            <g>
              <ellipse cx="140" cy="58" rx="34" ry="12" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="3" />
              <rect x="118" y="34" width="44" height="26" rx="10" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="3" />
            </g>
          )}
          {has("headset") && (
            <g>
              <path d="M100 86c0-28 80-28 80 0" fill="none" stroke="#2A1B2E" strokeWidth="6" />
              <rect x="88" y="82" width="18" height="28" rx="8" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="3" />
              <rect x="174" y="82" width="18" height="28" rx="8" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="3" />
            </g>
          )}
          <circle cx="124" cy="92" r="7" fill="#2A1B2E" />
          <circle cx="156" cy="92" r="7" fill="#2A1B2E" />
          <path d="M128 108c8 8 16 8 24 0" fill="none" stroke="#2A1B2E" strokeWidth="3" strokeLinecap="round" />
          <rect x="126" y="132" width="28" height="10" rx="5" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3" />

          {has("whisk") && (
            <g>
              <rect x="214" y="168" width="10" height="46" rx="4" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3" />
              <path d="M208 150c12-16 28-16 22 8-10 4-16 4-22-8z" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3" />
            </g>
          )}
          {has("guitar") && (
            <g>
              <ellipse cx="56" cy="198" rx="20" ry="22" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="3" />
              <ellipse cx="56" cy="172" rx="14" ry="16" fill="#FF7AAB" stroke="#2A1B2E" strokeWidth="3" />
              <circle cx="56" cy="198" r="5" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="2" />
              <rect x="52" y="112" width="8" height="50" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3" />
              <rect x="46" y="104" width="20" height="12" rx="3" fill="#2A1B2E" />
            </g>
          )}
        </svg>
      </div>

      <ul className="flex flex-wrap gap-2">
        {equipped.size === 0 ? (
          <li className="rounded-full border-3 border-cocoa bg-tile px-3 py-1 text-sm font-bold">No gear equipped</li>
        ) : (
          [...equipped].map((id) => (
            <li key={id} className="rounded-full border-3 border-cocoa bg-white px-3 py-1 text-sm font-bold">
              {SHOP_ITEMS.find((item) => item.id === id)?.name ?? id}
            </li>
          ))
        )}
      </ul>
    </aside>
  );
}
