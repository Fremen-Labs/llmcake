import { useEffect, useRef, useState } from "react";
import { siteAsset } from "@/lib/utils";

const QUIPS = [
  "Shipped clean, earned cream.",
  "0 loops detected. Candle stays gold.",
  "Still zero free cake (ADR-0003).",
  "Tests green? Drop flour in the bowl!",
  "Hover any wardrobe item in /app/ to try it on the avatar!",
];

type CakeMascotProps = {
  compact?: boolean;
  showBadge?: boolean;
};

export function CakeMascot({ compact = false, showBadge = true }: CakeMascotProps) {
  const [poked, setPoked] = useState(false);
  const [quip, setQuip] = useState("");
  const [reduceMotion, setReduceMotion] = useState(false);
  const quipIndex = useRef(0);
  const timerRef = useRef<number | null>(null);

  useEffect(() => {
    const media = window.matchMedia("(prefers-reduced-motion: reduce)");
    const sync = () => setReduceMotion(media.matches);
    sync();
    media.addEventListener("change", sync);
    return () => {
      media.removeEventListener("change", sync);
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
      className={`relative mx-auto w-full cursor-pointer select-none focus:outline-none ${poked ? "-translate-y-1" : ""} ${compact ? "max-w-[300px]" : "max-w-[520px]"}`}
    >
      {quip && (
        <div
          role="status"
          className="voxel-chip absolute left-1/2 top-0 z-20 -translate-x-1/2 -translate-y-2 bg-cream px-3 py-1.5 text-center text-sm"
        >
          {quip}
        </div>
      )}
      {showBadge && (
        <div
          className="animate-pop-float voxel-chip pointer-events-none absolute right-2 top-3 z-10 bg-candle px-3 py-1.5 text-sm sm:right-6 sm:text-base"
          aria-hidden="true"
        >
          +1 SLICE
        </div>
      )}
      <img
        src={siteAsset(reduceMotion ? "voxel-cake-still.png" : "voxel-cake-bounce.gif")}
        alt="Bouncing voxel birthday cake mascot with frosting, a candle, and confetti"
        width={439}
        height={390}
        className="h-auto w-full [image-rendering:pixelated]"
        draggable={false}
      />
    </div>
  );
}
