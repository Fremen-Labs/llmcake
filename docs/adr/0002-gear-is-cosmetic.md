# ADR-0002: Gear is cosmetic

| | |
|---|---|
| Status | Proposed |
| Date | 2026-12-23 |
| Decider | |
| Scope | llmcake |

## Context

The front page shop sells eight items (outfits, objects, hobbies, frostings) and draws them on Bot-07 Muffin. Ownership and equip state reset on reload. The claim bench picks a real cake from the shipped catalog and does not know about gear.

## Decision

Gear changes only the picture of the agent. It does not change the cake id, the size, the claim id, or the kindness check. Prices are paid in cake coins from [ADR-0001](0001-coins-are-awarded-slices.md). Unequipping does not refund a purchase.

## Consequences

The eight shop ids can move from `site/src/data/shop.ts` into a catalog the API serves. The mascot SVG may show equipped items. The claim line `ok cake=...` stays the same.

## Alternatives considered

- Gear changes the next cake. A purchase would make awards unpredictable.
- Refund on unequip. The balance would no longer match awards minus purchases.
