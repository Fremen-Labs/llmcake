import { gearOverlays, overlayStyle, type AnchorNudge, type AvatarFit } from "@/assets/gear/catalog";

function Glyph({ id }: { id: string }) {
  switch (id) {
    case "chef-hat":
      return (
        <>
          <rect x="3" y="3" width="10" height="6" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="6" width="2" height="3" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="12" y="6" width="2" height="3" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="9" width="10" height="3" fill="#f3e6d3" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "studio-headphones":
      return (
        <>
          <rect x="3" y="3" width="10" height="2" fill="#2a1b2e" />
          <rect x="2" y="5" width="3" height="7" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="11" y="5" width="3" height="7" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "sparkle-tattoo":
      return (
        <>
          <rect x="7" y="3" width="2" height="2" fill="#ffc82c" />
          <rect x="5" y="5" width="6" height="2" fill="#ffc82c" />
          <rect x="7" y="7" width="2" height="4" fill="#ffc82c" />
        </>
      );
    case "pixel-heart-tattoo":
      return (
        <>
          <rect x="4" y="4" width="3" height="2" fill="#ff4d8d" />
          <rect x="9" y="4" width="3" height="2" fill="#ff4d8d" />
          <rect x="3" y="6" width="10" height="3" fill="#ff4d8d" />
          <rect x="5" y="9" width="6" height="2" fill="#ff4d8d" />
          <rect x="7" y="11" width="2" height="2" fill="#ff4d8d" />
        </>
      );
    case "arcade-sleeve-tattoo":
      return (
        <>
          <rect x="2" y="4" width="3" height="3" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="11" y="4" width="3" height="3" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="6" y="8" width="4" height="3" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "cozy-apron":
      return (
        <>
          <rect x="5" y="1" width="2" height="3" fill="#ffe0a3" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="1" width="2" height="3" fill="#ffe0a3" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="4" width="10" height="10" fill="#ffe0a3" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="6" y="8" width="4" height="3" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "strawberry-bomber":
      return (
        <>
          <rect x="2" y="3" width="12" height="10" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="3" width="3" height="10" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="11" y="3" width="3" height="10" fill="#fff7ea" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "cargo-pants":
      return (
        <>
          <rect x="3" y="3" width="10" height="3" fill="#6f7d52" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="6" width="4" height="8" fill="#6f7d52" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="4" height="8" fill="#6f7d52" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "pleated-skirt":
      return (
        <>
          <rect x="4" y="3" width="8" height="3" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="2" y="6" width="12" height="8" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="6" width="2" height="8" fill="#fff7ea" />
          <rect x="9" y="6" width="2" height="8" fill="#2ec4ff" />
        </>
      );
    case "cozy-joggers":
      return (
        <>
          <rect x="3" y="3" width="10" height="3" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="6" width="4" height="7" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="9" y="6" width="4" height="7" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "desk-plant":
      return (
        <>
          <rect x="5" y="2" width="6" height="4" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="7" y="6" width="2" height="3" fill="#6b4423" />
          <rect x="4" y="9" width="8" height="5" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "golden-whisk":
      return (
        <>
          <rect x="7" y="2" width="2" height="8" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="3" width="8" height="1" fill="#ffc82c" />
          <rect x="5" y="10" width="6" height="4" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "skateboard":
      return (
        <>
          <rect x="1" y="6" width="14" height="3" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="3" y="10" width="2" height="2" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="11" y="10" width="2" height="2" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "arcade-cabinet":
      return (
        <>
          <rect x="4" y="1" width="8" height="14" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="5" y="3" width="6" height="4" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "bonsai-kit":
      return (
        <>
          <rect x="7" y="6" width="2" height="5" fill="#6b4423" />
          <rect x="4" y="2" width="8" height="5" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="11" width="8" height="3" fill="#2ec4ff" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    case "electric-guitar":
      return (
        <>
          <rect x="7" y="1" width="2" height="7" fill="#ffc82c" stroke="#2a1b2e" strokeWidth="1" />
          <rect x="4" y="8" width="8" height="6" fill="#ff4d8d" stroke="#2a1b2e" strokeWidth="1" />
        </>
      );
    default:
      return null;
  }
}

export function GearLayers({
  equippedIds,
  treatIds,
  clip,
  offsets,
  fit,
  skipIds = [],
}: {
  equippedIds: string[];
  treatIds: string[];
  clip: string;
  offsets?: Record<string, AnchorNudge> | null;
  fit?: AvatarFit | null;
  skipIds?: string[];
}) {
  const showFx = clip === "celebrate" || clip === "victory" || treatIds.length > 0;
  return (
    <>
      <div className="gear-layer gear-layer-aura" aria-hidden="true">
        {treatIds.length ? (
          <div className={`gear-aura${treatIds.includes("frosting-refill") ? " shimmer" : ""}${treatIds.includes("hobby-club") ? " notes" : ""}`} />
        ) : null}
      </div>
      <div className="gear-layer gear-layer-body" aria-hidden="true">
        {equippedIds.map((id) => {
          if (skipIds.includes(id)) return null;
          const meta = gearOverlays[id];
          const style = overlayStyle(id, offsets, fit);
          if (!meta || !style) return null;
          return (
            <svg
              key={id}
              className="gear-item"
              data-sku={id}
              data-slot={meta.slot}
              style={style}
              viewBox="0 0 16 16"
              shapeRendering="crispEdges"
            >
              <Glyph id={id} />
            </svg>
          );
        })}
      </div>
      {showFx ? (
        <div className="gear-layer gear-layer-fx" aria-hidden="true">
          <span className="gear-spark gear-spark-a" />
          <span className="gear-spark gear-spark-b" />
          <span className="gear-spark gear-spark-c" />
        </div>
      ) : null}
    </>
  );
}
