import { useRef, useState, type ReactNode } from "react";

const QUIPS = [
  "Shipped clean, earned cream.",
  "Sarcasm detected. Oven stays closed.",
  "Still zero free cake (ADR-0003).",
  "0 loops detected. Candle stays gold.",
  "Hover any wardrobe item to try it on!",
];

export function useCakeMascot() {
  const [quip, setQuip] = useState("");
  const quipIndex = useRef(0);

  const handlePoke = () => {
    setQuip(QUIPS[quipIndex.current % QUIPS.length]);
    quipIndex.current += 1;
  };

  const renderCake = (image: ReactNode) => (
    <button
      key="cake"
      type="button"
      className="hero-cake hero-cake-button"
      onClick={handlePoke}
      aria-label="Poke the cake mascot for a quip"
    >
      <span className="voxel-chip hero-cake-badge" aria-hidden="true">
        +1 SLICE
      </span>
      {image}
    </button>
  );

  const message = (
    <div className="hero-cake hero-cake-message">
      {!quip && <p className="hero-cake-hint">Select the cake for a quip.</p>}
      <p role="status" aria-live="polite" aria-atomic="true" className={quip ? "voxel-chip hero-cake-quip" : "sr-only"}>
        {quip}
      </p>
    </div>
  );

  return { renderCake, message };
}
