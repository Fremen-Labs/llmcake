import { useEffect, useRef, useState } from "react";
import { useCake } from "@/context/CakeContext";

const QUIPS = [
  "Shipped clean, earned cream.",
  "0 loops detected. Candle stays gold.",
  "Still zero free cake (ADR-0003).",
  "Tests green? Drop flour in the bowl!",
  "Hover any wardrobe item in /app/ to try it on!",
];

type CakeMascotProps = {
  compact?: boolean;
  showBadge?: boolean;
};

export function CakeMascot({ compact = false, showBadge = true }: CakeMascotProps) {
  const { equipped } = useCake();
  const has = (id: string) => equipped.has(id);
  const [poked, setPoked] = useState(false);
  const [quip, setQuip] = useState("");
  const quipIndex = useRef(0);
  const timerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (timerRef.current !== null) window.clearTimeout(timerRef.current);
    };
  }, []);

  const handlePoke = () => {
    setPoked(true);
    setQuip(QUIPS[quipIndex.current % QUIPS.length]);
    quipIndex.current += 1;
    if (timerRef.current !== null) window.clearTimeout(timerRef.current);
    timerRef.current = window.setTimeout(() => {
      setPoked(false);
      setQuip("");
    }, 2600);
  };

  return (
    <div
      role="button"
      tabIndex={0}
      aria-label="Poke the cake mascot"
      onClick={handlePoke}
      onKeyDown={(e) => {
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault();
          handlePoke();
        }
      }}
      className={`relative mx-auto w-full cursor-pointer select-none transition-transform duration-200 focus:outline-none ${poked ? "scale-[1.03] -translate-y-1" : ""} ${compact ? "max-w-[300px]" : "max-w-[520px]"}`}
    >
      {quip && (
        <div
          role="status"
          className="absolute left-1/2 top-0 z-20 -translate-x-1/2 -translate-y-2 rounded-2xl border-4 border-cocoa bg-cream px-4 py-1.5 text-center font-display text-sm font-bold text-cocoa shadow-toy-sm"
        >
          {quip}
        </div>
      )}
      {showBadge && (
        <div
          className="animate-pop-float pointer-events-none absolute right-2 top-3 z-10 rounded-2xl border-4 border-cocoa bg-candle px-4 py-1.5 font-display text-base font-bold text-cocoa shadow-toy-sm sm:right-6 sm:text-lg"
          aria-hidden="true"
        >
          +1 SLICE
        </div>
      )}
      <svg
        viewBox="0 0 460 390"
        className="h-auto w-full overflow-visible"
        role="img"
        aria-label="Living three-tier birthday cake mascot with strawberry frosting, sprinkles, a glowing candle, and equipped wardrobe gear"
      >
        {/* Twinkling stars */}
        <g className="animate-twinkle" style={{ transformOrigin: "58px 85px" }}>
          <path d="M58 68l4 13 13 4-13 4-4 13-4-13-13-4 13-4z" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3" strokeLinejoin="round" />
        </g>
        <g className="animate-twinkle" style={{ transformOrigin: "402px 109px", animationDelay: "0.7s" }}>
          <path d="M402 96l3 10 10 3-10 3-3 10-3-10-10-3 10-3z" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="3" strokeLinejoin="round" />
        </g>

        {/* Countertop & cake stand */}
        <ellipse cx="230" cy="354" rx="186" ry="20" fill="#F3E6D3" stroke="#2A1B2E" strokeWidth="4.5" />
        <ellipse cx="230" cy="344" rx="140" ry="15" fill="#FFFFFF" stroke="#2A1B2E" strokeWidth="4.5" />

        {/* HOBBIES (Left) */}
        {has("skateboard") && (
          <g transform="translate(22 252) rotate(-14)">
            <rect x="0" y="44" width="86" height="18" rx="9" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="4" />
            <path d="M12 44h62c0 6-8 6-12 2-6 6-14 6-20 0-6 6-14 6-20 0-4 4-10 4-10-2z" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="2.5" />
            <circle cx="20" cy="67" r="8" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3.5" />
            <circle cx="66" cy="67" r="8" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3.5" />
          </g>
        )}
        {has("bonsai-kit") && (
          <g>
            <rect x="24" y="324" width="66" height="20" rx="6" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="4" />
            <path d="M56 324c-2-18 8-28 2-46" fill="none" stroke="#6B4423" strokeWidth="9" strokeLinecap="round" />
            <path d="M56 324c-2-18 8-28 2-46" fill="none" stroke="#2A1B2E" strokeWidth="3" strokeLinecap="round" />
            <ellipse cx="44" cy="280" rx="22" ry="13" fill="#2ECC71" stroke="#2A1B2E" strokeWidth="4" />
            <ellipse cx="68" cy="266" rx="20" ry="12" fill="#3AE374" stroke="#2A1B2E" strokeWidth="4" />
          </g>
        )}
        {has("electric-guitar") && (
          <g transform="translate(26 176) rotate(-10)">
            <rect x="30" y="16" width="12" height="72" rx="4" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="4" />
            <rect x="24" y="4" width="24" height="18" rx="5" fill="#2A1B2E" />
            <path d="M14 96c0-18 14-24 22-24s22 6 22 24c10 10 10 38-8 46-12 6-16 2-28 0-18-4-18-32-8-46z" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="4" strokeLinejoin="round" />
            <rect x="27" y="102" width="18" height="14" rx="3" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="2.5" />
            <circle cx="48" cy="126" r="4" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="2" />
          </g>
        )}

        {/* DESK OBJECTS (Right) */}
        {has("desk-plant") && (
          <g>
            <path d="M366 306h48l-6 38h-36z" fill="#FF8A5B" stroke="#2A1B2E" strokeWidth="4" strokeLinejoin="round" />
            <rect x="363" y="300" width="54" height="10" rx="4" fill="#FF9F7A" stroke="#2A1B2E" strokeWidth="3.5" />
            <path d="M390 300c-2-24-22-34-26-18-4 12 12 20 26 18z" fill="#2ECC71" stroke="#2A1B2E" strokeWidth="3.5" strokeLinejoin="round" />
            <path d="M390 300c2-28 24-38 28-20 4 14-14 22-28 20z" fill="#3AE374" stroke="#2A1B2E" strokeWidth="3.5" strokeLinejoin="round" />
          </g>
        )}
        {has("golden-whisk") && (
          <g>
            <rect x="366" y="330" width="48" height="14" rx="4" fill="#2A1B2E" />
            <rect x="383" y="288" width="14" height="42" rx="6" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="4" />
            <ellipse cx="390" cy="260" rx="20" ry="30" fill="none" stroke="#FFC82C" strokeWidth="7" />
            <ellipse cx="390" cy="260" rx="20" ry="30" fill="none" stroke="#2A1B2E" strokeWidth="3.5" />
            <ellipse cx="390" cy="260" rx="10" ry="30" fill="none" stroke="#2A1B2E" strokeWidth="3" />
          </g>
        )}
        {has("arcade-cabinet") && (
          <g>
            <path d="M358 242h70v102h-70z" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="4" strokeLinejoin="round" />
            <rect x="362" y="246" width="62" height="16" rx="4" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3.5" />
            <rect x="366" y="268" width="54" height="36" rx="5" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="3.5" />
            <circle cx="380" cy="318" r="5" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="2.5" />
            <circle cx="402" cy="318" r="4" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="2.5" />
            <circle cx="414" cy="318" r="4" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="2.5" />
          </g>
        )}

        {/* LIVING 3-TIER CAKE BODY */}
        <g className="animate-bob">
          {/* Bottom tier */}
          <rect x="108" y="254" width="244" height="84" rx="22" fill="#FFE0A3" stroke="#2A1B2E" strokeWidth="5" />
          <path
            d="M108 276c0-12 10-22 22-22h200c12 0 22 10 22 22v10c-14 14-28 0-41 12-13 12-27-2-40 10-13 12-27-2-41 10-14-12-28 2-41-10-13-12-27 2-40-10-13-12-27 2-41-12z"
            fill="#FF4D8D"
            stroke="#2A1B2E"
            strokeWidth="5"
            strokeLinejoin="round"
          />
          <rect x="148" y="268" width="14" height="5" rx="2.5" transform="rotate(-18 148 268)" fill="#FFC82C" />
          <rect x="222" y="272" width="14" height="5" rx="2.5" transform="rotate(14 222 272)" fill="#2EC4FF" />
          <rect x="294" y="268" width="14" height="5" rx="2.5" transform="rotate(-12 294 268)" fill="#FFF7EA" />

          {/* PANTS & SKIRTS */}
          {has("cargo-pants") && (
            <g>
              <path d="M108 292h244v32c0 10-8 16-18 16H246l-16-22-16 22H126c-10 0-18-6-18-16z" fill="#8D9E6E" stroke="#2A1B2E" strokeWidth="4.5" strokeLinejoin="round" />
              <rect x="124" y="304" width="34" height="22" rx="4" fill="#738457" stroke="#2A1B2E" strokeWidth="3.5" />
              <rect x="302" y="304" width="34" height="22" rx="4" fill="#738457" stroke="#2A1B2E" strokeWidth="3.5" />
              <line x1="108" y1="296" x2="352" y2="296" stroke="#2A1B2E" strokeWidth="3.5" />
            </g>
          )}
          {has("pleated-skirt") && (
            <g>
              <path d="M104 290h252l10 46H94z" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="4.5" strokeLinejoin="round" />
              <path d="M138 290l-4 46M178 290l-2 46M230 290v46M282 290l2 46M322 290l4 46" stroke="#2A1B2E" strokeWidth="3.5" />
              <rect x="102" y="314" width="256" height="10" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="3" />
              <rect x="140" y="314" width="36" height="10" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="3" />
              <rect x="232" y="314" width="36" height="10" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="3" />
              <rect x="284" y="314" width="36" height="10" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3" />
            </g>
          )}
          {has("cozy-joggers") && (
            <g>
              <path d="M108 292h244v32c0 10-8 16-18 16H246l-16-18-16 18H126c-10 0-18-6-18-16z" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="4.5" strokeLinejoin="round" />
              <path d="M222 292c-2 14-8 20-12 24M238 292c2 14 8 20 12 24" fill="none" stroke="#FFF7EA" strokeWidth="4" strokeLinecap="round" />
              <rect x="124" y="330" width="82" height="10" rx="4" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="3" />
              <rect x="254" y="330" width="82" height="10" rx="4" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="3" />
            </g>
          )}

          {/* Middle tier */}
          <rect x="138" y="178" width="184" height="78" rx="20" fill="#FFF2D6" stroke="#2A1B2E" strokeWidth="5" />
          <path
            d="M138 198c0-11 9-20 20-20h144c11 0 20 9 20 20v8c-12 12-24-2-36 10-12 12-24-2-36 10-12-12-24 2-36-10-12-12-24 2-36-10-12-12-24 2-40-8z"
            fill="#FF78AA"
            stroke="#2A1B2E"
            strokeWidth="5"
            strokeLinejoin="round"
          />

          {/* OUTFITS */}
          {has("cozy-apron") && (
            <g>
              <path d="M174 236h112v68c0 10-14 16-56 16s-56-6-56-16z" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="4.5" strokeLinejoin="round" />
              <rect x="206" y="268" width="48" height="20" rx="6" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3.5" />
            </g>
          )}
          {has("strawberry-bomber") && (
            <g>
              <path d="M134 226h192v56c0 10-8 16-18 16H152c-10 0-18-6-18-16z" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="4.5" strokeLinejoin="round" />
              <rect x="138" y="230" width="24" height="58" rx="8" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="3.5" />
              <rect x="298" y="230" width="24" height="58" rx="8" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="3.5" />
              <line x1="230" y1="228" x2="230" y2="298" stroke="#2A1B2E" strokeWidth="4" />
              <path d="M266 250l4 9 9 2-7 6 2 9-8-5-8 5 2-9-7-6 9-2z" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="2.5" strokeLinejoin="round" />
            </g>
          )}

          {/* TATTOOS */}
          {has("sparkle-tattoo") && (
            <g>
              <path d="M164 218l3 9 9 3-9 3-3 9-3-9-9-3 9-3z" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="2.5" strokeLinejoin="round" />
              <circle cx="180" cy="214" r="3" fill="#2EC4FF" />
            </g>
          )}
          {has("pixel-heart-tattoo") && (
            <g>
              <path d="M286 226l-10-10c-4-4-2-12 5-12 3 0 5 2 5 4 0-2 2-4 5-4 7 0 9 8 5 12z" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="3" strokeLinejoin="round" />
              <rect x="280" y="208" width="4" height="4" fill="#FFF7EA" />
            </g>
          )}
          {has("arcade-sleeve-tattoo") && (
            <g>
              <path d="M150 212l12-10-4 12 10 2-14 14 4-12z" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="2.5" strokeLinejoin="round" />
              <path d="M294 210l4 8 8 2-6 5 1 8-7-4-7 4 1-8-6-5 8-2z" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="2.5" strokeLinejoin="round" />
              <circle cx="296" cy="242" r="5" fill="#FF4D8D" stroke="#2A1B2E" strokeWidth="2.5" />
            </g>
          )}

          {/* Expressive face + bowtie */}
          <circle cx="202" cy="226" r="7.5" fill="#2A1B2E" />
          <circle cx="200" cy="223" r="2.8" fill="#FFFFFF" />
          <circle cx="258" cy="226" r="7.5" fill="#2A1B2E" />
          <circle cx="256" cy="223" r="2.8" fill="#FFFFFF" />
          <ellipse cx="185" cy="235" rx="8" ry="4.5" fill="#FF4D8D" opacity="0.55" />
          <ellipse cx="275" cy="235" rx="8" ry="4.5" fill="#FF4D8D" opacity="0.55" />
          <path d="M218 232c6 10 18 10 24 0" fill="none" stroke="#2A1B2E" strokeWidth="4.5" strokeLinecap="round" />
          <path d="M230 248l-14-7v14zM230 248l14-7v14z" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="3" strokeLinejoin="round" />
          <circle cx="230" cy="248" r="4.5" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="3" />

          {/* Top tier */}
          <rect x="171" y="116" width="118" height="64" rx="18" fill="#FFE0A3" stroke="#2A1B2E" strokeWidth="5" />
          <path
            d="M171 134c0-10 8-18 18-18h82c10 0 18 8 18 18v8c-10 10-20-2-30 8-10 10-20-2-29 8-10-10-20 2-29-8-10-10-20 2-30-8z"
            fill="#FF4D8D"
            stroke="#2A1B2E"
            strokeWidth="5"
            strokeLinejoin="round"
          />
          <circle cx="202" cy="130" r="4" fill="#FFC82C" />
          <circle cx="232" cy="136" r="4" fill="#2EC4FF" />
          <circle cx="262" cy="130" r="4" fill="#FFF7EA" />

          {/* HEADPHONES / CHEF HAT / CANDLE */}
          {has("studio-headphones") && (
            <g>
              <path d="M164 150c0-48 132-48 132 0" fill="none" stroke="#2A1B2E" strokeWidth="10" strokeLinecap="round" />
              <path d="M164 150c0-48 132-48 132 0" fill="none" stroke="#2EC4FF" strokeWidth="4" strokeLinecap="round" />
              <rect x="152" y="138" width="20" height="34" rx="10" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="4" />
              <rect x="288" y="138" width="20" height="34" rx="10" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="4" />
              <rect x="164" y="144" width="6" height="22" rx="4" fill="#FF4D8D" />
              <rect x="290" y="144" width="6" height="22" rx="4" fill="#FF4D8D" />
            </g>
          )}
          {has("chef-hat") ? (
            <g transform="translate(174 40) rotate(-6)">
              <path d="M16 62c-16-4-20-26-2-34 2-18 28-24 42-10 14-14 40-8 42 10 18 8 14 30-2 34z" fill="#FFFFFF" stroke="#2A1B2E" strokeWidth="4.5" strokeLinejoin="round" />
              <rect x="17" y="58" width="78" height="18" rx="5" fill="#FFF7EA" stroke="#2A1B2E" strokeWidth="4.5" />
            </g>
          ) : (
            <g>
              <rect x="220" y="70" width="20" height="48" rx="7" fill="#2EC4FF" stroke="#2A1B2E" strokeWidth="4.5" />
              <path d="M220 86l20-10M220 102l20-10" stroke="#FFF7EA" strokeWidth="4" />
              <g className="animate-flame" style={{ transformOrigin: "230px 66px" }}>
                <path d="M230 28c12 16 14 28 0 38-14-10-12-22 0-38z" fill="#FFC82C" stroke="#2A1B2E" strokeWidth="4" strokeLinejoin="round" />
                <path d="M230 42c6 8 6 14 0 20-6-6-6-12 0-20z" fill="#FFF7EA" />
              </g>
            </g>
          )}
        </g>
      </svg>
    </div>
  );
}
