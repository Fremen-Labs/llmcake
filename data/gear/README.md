# Gear overlays

Wearable PNG overlays sit in HTML/CSS on the 256x256 avatar cell. Sprite sheets stay untouched.

## Authoring

- Square transparent canvas, 32x32 or 64x64.
- Head items: brim near y=85% of the item canvas. Slot origin is bottom center.
- Hand items: grip toward bottom-left at 20% / 80%. Slot origin is `20% 80%`.
- `offset_x`, `offset_y`, `scale`, and `rotation_deg` are percent of the cell, or unitless for scale and degrees.
- Tattoo `offset_x` values keep left and right chest marks split.

## Slots

Wearable slots, validated by the gear manifest: `head`, `eyewear`, `neck`, `hand`, `feet`.

`aura` and `fx` are client presentation layers. They are not gear manifest slots.

Canonical anchors, percent of the cell:

| Slot | left | top | width | origin |
|---|---|---|---|---|
| aura | 50 | 50 | 100 | center |
| head | 50 | 10 | 38 | bottom center |
| eyewear | 50 | 28 | 34 | center |
| neck | 50 | 48 | 28 | top center |
| hand | 78 | 58 | 30 | 20% 80% |
| feet | 50 | 92 | 42 | bottom center |
| fx | 50 | 50 | 100 | center |

Hand left is center-relative: `baseline.center_x_pct + (78 - 50) * widthScale`.

## Characters

186 vendored characters live in `data/avatars/manifest.json`. Each row stores median idle silhouette `bounds` with `bounds_source: "idle-median"`. Optional `anchor_offsets` use `dx`, `dy`, and `scale`. Legacy `x`/`y` still resolve as percent `dx`/`dy` when `dx`/`dy` are absent.

Bake bounds with `go run ./cmd/bake-avatar-bounds`. The bake fails if the manifest count, idle PNG, or decoded box is wrong. Do not edit sprite PNGs as part of that step.
