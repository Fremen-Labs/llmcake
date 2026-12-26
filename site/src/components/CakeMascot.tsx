import { useEffect, useRef, useState } from "react";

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

function Px({
  x,
  y,
  w = 1,
  h = 1,
  fill,
  outline = false,
}: {
  x: number;
  y: number;
  w?: number;
  h?: number;
  fill: string;
  outline?: boolean;
}) {
  return <rect x={x} y={y} width={w} height={h} fill={fill} stroke={outline ? "#2a1b2e" : undefined} strokeWidth={outline ? 0.45 : undefined} />;
}

export function CakeMascot({ compact = false, showBadge = true }: CakeMascotProps) {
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
      <svg
        viewBox="0 0 48 40"
        className="h-auto w-full overflow-visible [image-rendering:pixelated]"
        shapeRendering="crispEdges"
        role="img"
        aria-label="Blocky voxel birthday cake mascot with frosting and a candle"
      >
        <g className="animate-twinkle">
          <Px x={4} y={6} w={2} h={2} fill="#ffc82c" />
          <Px x={3} y={7} w={4} h={1} fill="#ffc82c" />
        </g>
        <g className="animate-twinkle" style={{ animationDelay: "0.7s" }}>
          <Px x={42} y={8} w={2} h={2} fill="#2ec4ff" />
          <Px x={41} y={9} w={4} h={1} fill="#2ec4ff" />
        </g>

        <Px x={6} y={35} w={36} h={2} fill="#f3e6d3" />
        <Px x={10} y={33} w={28} h={2} fill="#fff7ea" outline />
        <Px x={10} y={35} w={28} h={1} fill="#2a1b2e" />

        <g className="animate-bob">
          <Px x={12} y={24} w={24} h={9} fill="#ffe0a3" outline />
          <Px x={12} y={24} w={24} h={2} fill="#ff4d8d" />
          <Px x={16} y={27} w={2} h={1} fill="#ffc82c" />
          <Px x={23} y={28} w={2} h={1} fill="#2ec4ff" />
          <Px x={30} y={27} w={2} h={1} fill="#fff7ea" />

          <Px x={15} y={16} w={18} h={8} fill="#ffe0a3" outline />
          <Px x={15} y={16} w={18} h={2} fill="#d45b62" />

          <Px x={19} y={19} w={2} h={2} fill="#2a1b2e" />
          <Px x={27} y={19} w={2} h={2} fill="#2a1b2e" />
          <Px x={17} y={21} w={2} h={1} fill="#ff4d8d" />
          <Px x={29} y={21} w={2} h={1} fill="#ff4d8d" />
          <Px x={22} y={22} w={4} h={1} fill="#2a1b2e" />
          <Px x={21} y={24} w={2} h={2} fill="#2ec4ff" />
          <Px x={25} y={24} w={2} h={2} fill="#2ec4ff" />
          <Px x={23} y={24} w={2} h={2} fill="#ffc82c" />

          <Px x={18} y={9} w={12} h={7} fill="#ffe0a3" outline />
          <Px x={18} y={9} w={12} h={2} fill="#ff4d8d" />
          <Px x={20} y={12} w={1} h={1} fill="#ffc82c" />
          <Px x={24} y={13} w={1} h={1} fill="#2ec4ff" />
          <Px x={27} y={12} w={1} h={1} fill="#fff7ea" />

          <g>
            <Px x={23} y={5} w={2} h={4} fill="#2ec4ff" />
            <g className="animate-flame">
              <Px x={23} y={2} w={2} h={3} fill="#ffc82c" />
              <Px x={23} y={3} w={2} h={1} fill="#fff7ea" />
            </g>
          </g>
        </g>
      </svg>
    </div>
  );
}
