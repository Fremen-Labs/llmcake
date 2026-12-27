type Cell = [number, number, number, number, string];

const INK = "#2a1b2e";

function cells(rows: Cell[]) {
  return rows.map(([x, y, w, h, fill], i) => (
    <rect key={i} x={x} y={y} width={w} height={h} fill={fill} />
  ));
}

const GLYPHS: Record<string, Cell[]> = {
  slice: [
    [3, 4, 10, 9, "#ffe0a3"],
    [3, 4, 10, 2, "#ff4d8d"],
    [5, 8, 1, 1, "#2a1b2e"],
    [9, 8, 1, 1, "#2a1b2e"],
    [6, 10, 4, 1, "#2a1b2e"],
    [2, 13, 12, 1, INK],
  ],
  cake: [
    [7, 1, 2, 2, "#ffc82c"],
    [7, 3, 2, 3, "#fff7ea"],
    [5, 6, 6, 3, "#ffe0a3"],
    [5, 6, 6, 1, "#ff4d8d"],
    [3, 9, 10, 4, "#ffe0a3"],
    [3, 9, 10, 1, "#ff4d8d"],
    [2, 13, 12, 1, "#ffc82c"],
    [1, 14, 14, 1, INK],
  ],
  oven: [
    [2, 3, 12, 11, "#f3e6d3"],
    [3, 5, 10, 6, "#2a1b2e"],
    [4, 6, 8, 4, "#ffc82c"],
    [4, 12, 2, 1, "#ff4d8d"],
    [7, 12, 2, 1, "#2ec4ff"],
    [10, 12, 2, 1, "#ffc82c"],
  ],
  bowl: [
    [3, 5, 10, 2, "#fff7ea"],
    [2, 7, 12, 5, "#f3e6d3"],
    [4, 8, 2, 2, "#ffc82c"],
    [7, 8, 2, 2, "#ff4d8d"],
    [10, 8, 2, 2, "#2ec4ff"],
    [3, 12, 10, 1, INK],
  ],
  "sparkle-tattoo": [
    [7, 2, 2, 2, "#ffc82c"],
    [5, 4, 6, 2, "#ffc82c"],
    [3, 6, 10, 2, "#ffc82c"],
    [5, 8, 6, 2, "#ffc82c"],
    [7, 10, 2, 2, "#ffc82c"],
    [11, 3, 2, 2, "#2ec4ff"],
  ],
  "cozy-apron": [
    [5, 2, 6, 2, "#fff7ea"],
    [4, 4, 8, 9, "#ffe0a3"],
    [6, 7, 4, 3, "#ffc82c"],
    [3, 5, 2, 2, "#fff7ea"],
    [11, 5, 2, 2, "#fff7ea"],
  ],
  "desk-plant": [
    [6, 2, 4, 3, "#2ec4ff"],
    [4, 4, 3, 3, "#7adfff"],
    [9, 4, 3, 3, "#2ec4ff"],
    [7, 6, 2, 3, "#6b4423"],
    [5, 9, 6, 4, "#ff4d8d"],
    [4, 9, 8, 1, "#ffc82c"],
  ],
  "pixel-heart-tattoo": [
    [4, 4, 3, 2, "#ff4d8d"],
    [9, 4, 3, 2, "#ff4d8d"],
    [3, 6, 10, 3, "#ff4d8d"],
    [4, 9, 8, 2, "#ff4d8d"],
    [6, 11, 4, 2, "#ff4d8d"],
    [7, 13, 2, 1, "#ff4d8d"],
    [5, 6, 1, 1, "#fff7ea"],
  ],
  "cargo-pants": [
    [4, 3, 8, 3, "#6f7d52"],
    [4, 6, 3, 7, "#6f7d52"],
    [9, 6, 3, 7, "#6f7d52"],
    [4, 8, 3, 2, "#5b6843"],
    [9, 8, 3, 2, "#5b6843"],
  ],
  "pleated-skirt": [
    [3, 3, 10, 2, "#ff4d8d"],
    [3, 5, 2, 7, "#ff4d8d"],
    [6, 5, 2, 7, "#fff7ea"],
    [9, 5, 2, 7, "#2ec4ff"],
    [12, 5, 1, 7, "#ff4d8d"],
    [3, 12, 10, 1, "#ffc82c"],
  ],
  "chef-hat": [
    [4, 3, 8, 5, "#fff7ea"],
    [3, 5, 2, 3, "#fff7ea"],
    [11, 5, 2, 3, "#fff7ea"],
    [4, 8, 8, 2, "#f3e6d3"],
    [4, 10, 8, 2, "#ffe0a3"],
  ],
  "cozy-joggers": [
    [4, 3, 8, 3, "#2ec4ff"],
    [4, 6, 3, 6, "#2ec4ff"],
    [9, 6, 3, 6, "#2ec4ff"],
    [4, 12, 3, 1, "#fff7ea"],
    [9, 12, 3, 1, "#fff7ea"],
  ],
  "studio-headphones": [
    [2, 4, 2, 8, "#2ec4ff"],
    [12, 4, 2, 8, "#2ec4ff"],
    [4, 6, 1, 4, "#ff4d8d"],
    [11, 6, 1, 4, "#ff4d8d"],
  ],
  "arcade-sleeve-tattoo": [
    [3, 3, 3, 3, "#2ec4ff"],
    [7, 5, 2, 2, "#ffc82c"],
    [10, 3, 3, 2, "#ff4d8d"],
    [4, 8, 8, 2, "#2a1b2e"],
    [5, 11, 2, 2, "#2ec4ff"],
    [9, 11, 3, 2, "#ffc82c"],
  ],
  "golden-whisk": [
    [7, 2, 2, 8, "#ffc82c"],
    [5, 3, 6, 1, "#ffc82c"],
    [4, 5, 8, 1, "#ffc82c"],
    [5, 7, 6, 1, "#ffc82c"],
    [6, 10, 4, 3, "#ffc82c"],
  ],
  skateboard: [
    [2, 6, 12, 3, "#2ec4ff"],
    [3, 7, 10, 1, "#ff4d8d"],
    [3, 10, 2, 2, "#ffc82c"],
    [11, 10, 2, 2, "#ffc82c"],
  ],
  "strawberry-bomber": [
    [3, 4, 10, 8, "#ff4d8d"],
    [3, 4, 2, 8, "#fff7ea"],
    [11, 4, 2, 8, "#fff7ea"],
    [7, 4, 2, 8, "#2a1b2e"],
    [9, 7, 2, 2, "#ffc82c"],
  ],
  "arcade-cabinet": [
    [4, 2, 8, 12, "#ff4d8d"],
    [5, 3, 6, 2, "#ffc82c"],
    [5, 6, 6, 4, "#2ec4ff"],
    [6, 11, 1, 1, "#ffc82c"],
    [9, 11, 1, 1, "#fff7ea"],
  ],
  "bonsai-kit": [
    [7, 3, 2, 6, "#6b4423"],
    [4, 3, 4, 3, "#2ec4ff"],
    [8, 2, 4, 3, "#7adfff"],
    [4, 10, 8, 3, "#2ec4ff"],
    [5, 13, 6, 1, INK],
  ],
  "electric-guitar": [
    [7, 1, 2, 7, "#ffc82c"],
    [6, 1, 4, 2, "#2a1b2e"],
    [4, 8, 8, 5, "#ff4d8d"],
    [6, 10, 4, 2, "#fff7ea"],
    [11, 9, 1, 1, "#ffc82c"],
  ],
  "ball-cap": [
    [4, 4, 8, 5, "#2ec4ff"],
    [2, 9, 12, 3, "#6b4423"],
    [7, 3, 2, 2, "#fff7ea"],
  ],
  "round-glasses": [
    [1, 6, 6, 5, "#2ec4ff"],
    [9, 6, 6, 5, "#2ec4ff"],
    [7, 8, 2, 1, "#2a1b2e"],
  ],
  "jean-vest": [
    [3, 2, 3, 3, "#3a5c8c"],
    [10, 2, 3, 3, "#3a5c8c"],
    [4, 4, 8, 3, "#fff7ea"],
    [3, 6, 10, 8, "#3a5c8c"],
    [7, 8, 2, 2, "#ffc82c"],
  ],
  "crumb-tattoo": [
    [6, 6, 4, 4, "#ffc82c"],
    [7, 5, 2, 1, "#ffc82c"],
    [7, 10, 2, 1, "#ffc82c"],
  ],
  "apron-skirt": [
    [4, 3, 8, 3, "#ffe0a3"],
    [6, 4, 4, 2, "#ffc82c"],
    [2, 6, 12, 8, "#fff7ea"],
  ],
  "coffee-mug": [
    [3, 4, 8, 10, "#fff7ea"],
    [4, 5, 6, 3, "#6b4423"],
    [11, 6, 3, 5, "#ffc82c"],
  ],
  spatula: [
    [4, 1, 8, 6, "#fff7ea"],
    [6, 7, 3, 8, "#6b4423"],
  ],
  "beanie": [
    [4, 4, 8, 6, "#ff4d8d"],
    [4, 9, 8, 3, "#fff7ea"],
  ],
  "bucket-hat": [
    [4, 4, 8, 5, "#fff7ea"],
    [2, 9, 12, 3, "#6b4423"],
  ],
  "visor": [
    [2, 8, 12, 3, "#2ec4ff"],
  ],
  "bandana": [
    [3, 6, 10, 5, "#ff4d8d"],
    [12, 7, 2, 3, "#6b4423"],
  ],
  "paper-toque": [
    [4, 3, 8, 6, "#fff7ea"],
    [3, 9, 10, 2, "#ffc82c"],
  ],
  "beret": [
    [3, 5, 10, 5, "#b42846"],
    [7, 3, 2, 2, "#6b4423"],
  ],
  "headband-ears": [
    [2, 3, 3, 4, "#ffe0a3"],
    [11, 3, 3, 4, "#ffe0a3"],
    [4, 7, 8, 2, "#fff7ea"],
  ],
  "party-cone": [
    [6, 2, 4, 10, "#ffc82c"],
    [7, 5, 1, 1, "#ff4d8d"],
  ],
  "chef-cloche": [
    [3, 5, 10, 6, "#fff7ea"],
    [7, 3, 2, 2, "#ffc82c"],
  ],
  "crown-crumb": [
    [2, 6, 12, 5, "#ffc82c"],
    [3, 3, 2, 4, "#ffc82c"],
    [7, 2, 2, 5, "#ffc82c"],
    [11, 3, 2, 4, "#ffc82c"],
  ],
  "sleep-mask": [
    [2, 6, 12, 4, "#fff7ea"],
    [4, 7, 3, 2, "#2a1b2e"],
    [9, 7, 3, 2, "#2a1b2e"],
  ],
  "pixel-shades": [
    [1, 6, 6, 4, "#2a1b2e"],
    [9, 6, 6, 4, "#2a1b2e"],
  ],
  "safety-goggles": [
    [2, 6, 5, 4, "#ffc82c"],
    [9, 6, 5, 4, "#ffc82c"],
  ],
  "visor-tint": [
    [1, 6, 14, 4, "#2ec4ff"],
  ],
  "heart-frames": [
    [1, 6, 6, 4, "#ff4d8d"],
    [9, 6, 6, 4, "#ff4d8d"],
  ],
  "earmuffs": [
    [1, 5, 3, 6, "#ff4d8d"],
    [12, 5, 3, 6, "#ff4d8d"],
    [4, 5, 8, 2, "#fff7ea"],
  ],
  "gold-monocle": [
    [8, 5, 5, 5, "#ffc82c"],
  ],
  "aviators": [
    [1, 6, 6, 4, "#ffc82c"],
    [9, 6, 6, 4, "#ffc82c"],
  ],
  "work-shirt": [
    [3, 3, 10, 10, "#5a6a7a"],
    [9, 6, 3, 2, "#fff7ea"],
  ],
  "hoodie": [
    [3, 2, 10, 11, "#ff4d8d"],
    [6, 5, 1, 4, "#fff7ea"],
    [9, 5, 1, 4, "#fff7ea"],
  ],
  "cardigan": [
    [3, 3, 10, 10, "#6b4423"],
    [7, 4, 2, 9, "#fff7ea"],
  ],
  "baker-coat": [
    [3, 3, 10, 10, "#fff7ea"],
    [6, 6, 1, 1, "#6b4423"],
    [9, 6, 1, 1, "#6b4423"],
  ],
  "overalls-bib": [
    [4, 2, 2, 4, "#3a5c8c"],
    [10, 2, 2, 4, "#3a5c8c"],
    [3, 6, 10, 7, "#3a5c8c"],
  ],
  "pinafore": [
    [4, 2, 2, 4, "#7ec8b0"],
    [10, 2, 2, 4, "#7ec8b0"],
    [3, 6, 10, 7, "#fff7ea"],
  ],
  "raincoat": [
    [3, 3, 10, 10, "#2ec4ff"],
    [7, 6, 2, 2, "#ffc82c"],
  ],
  "puffer-vest": [
    [3, 4, 10, 8, "#b42846"],
    [7, 5, 2, 6, "#6b4423"],
  ],
  "varsity-letter": [
    [2, 3, 12, 10, "#fff7ea"],
    [2, 3, 2, 10, "#ff4d8d"],
    [12, 3, 2, 10, "#ff4d8d"],
  ],
  "cape": [
    [3, 3, 10, 10, "#ff4d8d"],
  ],
  "trench-coat": [
    [3, 3, 10, 10, "#c49a6c"],
    [3, 8, 10, 2, "#6b4423"],
  ],
  "jean-shorts": [
    [3, 4, 10, 3, "#3a5c8c"],
    [3, 7, 4, 5, "#3a5c8c"],
    [9, 7, 4, 5, "#3a5c8c"],
  ],
  "baker-trousers": [
    [3, 3, 10, 3, "#fff7ea"],
    [3, 6, 4, 7, "#fff7ea"],
    [9, 6, 4, 7, "#fff7ea"],
  ],
  "track-pants": [
    [3, 3, 10, 3, "#3a3a42"],
    [3, 6, 4, 7, "#3a3a42"],
    [9, 6, 4, 7, "#3a3a42"],
  ],
  "overall-pants": [
    [3, 3, 10, 3, "#3a5c8c"],
    [3, 6, 4, 7, "#3a5c8c"],
    [9, 6, 4, 7, "#3a5c8c"],
  ],
  "denim-skirt": [
    [4, 3, 8, 3, "#3a5c8c"],
    [2, 6, 12, 7, "#3a5c8c"],
  ],
  "tennis-skirt": [
    [4, 3, 8, 3, "#fff7ea"],
    [2, 6, 12, 7, "#fff7ea"],
    [2, 12, 12, 1, "#2ec4ff"],
  ],
  "cargo-shorts": [
    [3, 4, 10, 3, "#6f7d52"],
    [3, 7, 4, 5, "#6f7d52"],
    [9, 7, 4, 5, "#6f7d52"],
  ],
  "painter-pants": [
    [3, 3, 10, 3, "#fff7ea"],
    [3, 6, 4, 7, "#fff7ea"],
    [9, 6, 4, 7, "#fff7ea"],
  ],
  "tutu": [
    [3, 4, 10, 2, "#ff4d8d"],
    [2, 6, 12, 6, "#ff8cb4"],
  ],
  "culottes": [
    [3, 4, 10, 3, "#6b4423"],
    [2, 7, 5, 5, "#6b4423"],
    [9, 7, 5, 5, "#6b4423"],
  ],
  "skater-skirt": [
    [4, 3, 8, 3, "#2ec4ff"],
    [2, 6, 12, 7, "#2ec4ff"],
  ],
  "wide-leg-jeans": [
    [3, 3, 10, 3, "#3a5c8c"],
    [2, 6, 5, 7, "#3a5c8c"],
    [9, 6, 5, 7, "#3a5c8c"],
  ],
  "maxi-skirt": [
    [4, 3, 8, 3, "#6b4423"],
    [2, 6, 12, 8, "#6b4423"],
  ],
  "sprinkle-mark": [
    [5, 6, 2, 2, "#ff4d8d"],
    [8, 5, 2, 2, "#2ec4ff"],
    [9, 8, 2, 2, "#ffc82c"],
  ],
  "star-stamp": [
    [7, 4, 2, 8, "#2ec4ff"],
    [4, 7, 8, 2, "#2ec4ff"],
  ],
  "whisk-tattoo": [
    [7, 3, 2, 8, "#ffc82c"],
    [5, 4, 6, 1, "#ffc82c"],
  ],
  "controller-tattoo": [
    [4, 6, 8, 4, "#2ec4ff"],
  ],
  "doughnut-crest": [
    [5, 5, 6, 6, "#ffc82c"],
    [7, 7, 2, 2, "#fff7ea"],
  ],
  "arcade-cuff": [
    [2, 7, 12, 3, "#2ec4ff"],
  ],
  "rolling-pin-sleeve": [
    [6, 2, 4, 12, "#fff7ea"],
    [5, 2, 6, 2, "#6b4423"],
  ],
  "frosting-sleeve": [
    [5, 2, 6, 12, "#ff4d8d"],
    [7, 5, 2, 2, "#2ec4ff"],
  ],
  "recipe-book": [
    [4, 2, 8, 12, "#6b4423"],
    [5, 3, 6, 10, "#fff7ea"],
  ],
  "rolling-pin": [
    [2, 7, 12, 3, "#fff7ea"],
    [2, 7, 2, 3, "#6b4423"],
    [12, 7, 2, 3, "#6b4423"],
  ],
  "timer-egg": [
    [5, 3, 6, 10, "#7ec8b0"],
    [6, 6, 4, 3, "#fff7ea"],
  ],
  "piping-bag": [
    [5, 2, 6, 8, "#ff4d8d"],
    [6, 10, 4, 4, "#ffc82c"],
  ],
  "cartridge": [
    [4, 2, 8, 12, "#8c8c94"],
    [5, 4, 6, 3, "#fff7ea"],
  ],
  "desk-lamp": [
    [3, 2, 10, 4, "#2ec4ff"],
    [7, 6, 2, 6, "#6b4423"],
  ],
  "mug-warmer": [
    [3, 6, 10, 5, "#ffc82c"],
  ],
  "floppy-disk": [
    [4, 2, 8, 12, "#2ec4ff"],
    [5, 3, 6, 3, "#fff7ea"],
  ],
  "donut-box": [
    [3, 5, 10, 8, "#ff4d8d"],
    [7, 2, 2, 3, "#ffc82c"],
  ],
  "yarn-ball": [
    [4, 3, 8, 8, "#ff4d8d"],
    [11, 9, 3, 4, "#ff8cb4"],
  ],
  "jump-rope": [
    [3, 10, 2, 3, "#ffc82c"],
    [11, 10, 2, 3, "#ffc82c"],
    [4, 4, 8, 2, "#ff4d8d"],
  ],
  "stylus-pen": [
    [7, 2, 2, 10, "#2ec4ff"],
    [7, 12, 2, 2, "#ffc82c"],
  ],
  "handheld-console": [
    [4, 2, 8, 12, "#2ec4ff"],
    [5, 3, 6, 4, "#6b4423"],
  ],
  "paint-palette": [
    [3, 4, 10, 8, "#6b4423"],
    [5, 6, 2, 2, "#ff4d8d"],
    [9, 6, 2, 2, "#2ec4ff"],
  ],
  "ukulele": [
    [7, 1, 2, 6, "#6b4423"],
    [5, 7, 6, 6, "#fff7ea"],
  ],
  "fishing-rod": [
    [4, 12, 2, 3, "#6b4423"],
    [5, 3, 2, 10, "#6b4423"],
    [7, 3, 6, 1, "#2ec4ff"],
  ],
  "keytar": [
    [2, 6, 12, 5, "#b42846"],
    [3, 7, 10, 2, "#fff7ea"],
  ],
  "trophy-cup": [
    [4, 3, 8, 6, "#ffc82c"],
    [6, 9, 4, 3, "#6b4423"],
  ],
};

export function VoxelGlyph({
  id,
  className = "h-10 w-10",
  title,
}: {
  id: string;
  className?: string;
  title?: string;
}) {
  const rows = GLYPHS[id] ?? GLYPHS.slice;
  return (
    <svg
      viewBox="0 0 16 16"
      className={`${className} [image-rendering:pixelated]`}
      shapeRendering="crispEdges"
      role={title ? "img" : "presentation"}
      aria-hidden={title ? undefined : true}
      aria-label={title}
    >
      {title ? <title>{title}</title> : null}
      <rect x="0" y="0" width="16" height="16" fill="#fff7ea" />
      {cells(rows)}
    </svg>
  );
}
