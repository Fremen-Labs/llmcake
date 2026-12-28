# Gear overlays

Wearable PNG overlays sit in HTML/CSS on the 256x256 avatar cell. Sprite sheets stay untouched.

## Authoring

- Square transparent canvas, 32x32 or 64x64.
- Head items: brim near y=85% of the item canvas. Slot origin is bottom center.
- Hand items: grip toward bottom-left at 20% / 80%. Slot origin is `20% 80%`.
- `offset_x`, `offset_y`, `scale`, and `rotation_deg` are percent of the cell, or unitless for scale and degrees.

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
| hand | 78 | 58 | 10.5 | 20% 80% |
| hand_left | 22 | 58 | 10.5 | 80% 80% |
| feet | 50 | 92 | 42 | bottom center |
| fx | 50 | 50 | 100 | center |

Desk objects sit on the right hand. Hobbies sit on the left hand. Hand left is center-relative: `baseline.center_x_pct + (22 - 50) * widthScale`. Right hand uses `(78 - 50) * widthScale`.

## Characters

185 vendored characters live in `data/avatars/manifest.json`. Each row stores median idle silhouette `bounds` with `bounds_source: "idle-median"`. Optional `anchor_offsets` use `dx`, `dy`, and `scale`. Legacy `x`/`y` still resolve as percent `dx`/`dy` when `dx`/`dy` are absent.

Hand overlays are 32x32 nearest-neighbor scales of Alex's 16x16 food icons, licensed CC BY 4.0. Credit: Alex, Free pixel food 16x16. A slight brown sepia is applied to the handheld sprites.

Tool overlays are 32x32 nearest-neighbor scales of RehanDev 500+ Pixel Tools Demo.zip sprites, with outlines and contrast matched to the food icons and brightness reduced. Personal and commercial use is allowed. Do not redistribute the raw asset files.

Hat overlays are 32x32 padded sprites from RehanDev 500+ Pixel Hats & Headwear Demo.zip. The same brown sepia and a lower contrast pass are baked into the PNGs. Personal and commercial use is allowed. Do not redistribute the raw asset files.

Bake bounds with `go run ./cmd/bake-avatar-bounds`. The bake fails if the manifest count, idle PNG, or decoded box is wrong. Do not edit sprite PNGs as part of that step.
