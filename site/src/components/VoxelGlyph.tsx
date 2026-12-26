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
    [4, 3, 8, 2, "#2a1b2e"],
    [3, 5, 2, 6, "#2ec4ff"],
    [11, 5, 2, 6, "#2ec4ff"],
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
