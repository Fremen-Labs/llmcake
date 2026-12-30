# Sugar Crypt: The Official Baker's Strategy Guide

```
  ╔══════════════════════════════════════════════════════════════════╗
  ║   ▄▀▀▀▄  █  █  ▄▀▀▀  ▄▀▀▀▄  █▀▀▄     ▄▀▀▀  █▀▀▄  █  █  █▀▀▄  ▀█▀ ║
  ║   ▀▀▀▄▄  █  █  █ ▀█  █▀▀▀█  █▀▀▄     █     █▀▀▄  ▀▄▀▀  █▀▀   █  ║
  ║   ▀▀▀▀    ▀▀   ▀▀▀▀  ▀   ▀  ▀  ▀      ▀▀▀▀  ▀  ▀   ▀   ▀     ▀  ║
  ╠══════════════════════════════════════════════════════════════════╣
  ║        CARTRIDGE #1  ·  AN 8-BIT DUNGEON CRAWLER  ·  llmcake      ║
  ║                                                                  ║
  ║          .---------------------.                                 ║
  ║         /  ~  ~  ~  ~  ~  ~  ~  \        "Ten floors down,      ║
  ║        |   ( ^ )       ( ^ )    |         past sugarstone,       ║
  ║        |        \___/          |         caramel, and fire,     ║
  ║         \_____________________/         the Golden Cake waits." ║
  ║        /=========================\                               ║
  ║       |###########################|                              ║
  ║        \=========================/                               ║
  ╚══════════════════════════════════════════════════════════════════╝
```

> *"Bring a torch, a spatula, and an appetite. The sweets down here bite back."*
> — **The Goblin Baker**, somewhere on Floor 2

Welcome, baker-knight. This is the complete field guide to **Sugar Crypt**, the main game of the llmcake Cartridge Arcade. It reads like a 1990s console strategy guide and is organized like an artisanal bakery menu: lore first, then controls, then the deep craft of surviving the descent.

## Contents

- [The Legend of the Golden Cake](#the-legend-of-the-golden-cake)
- [Getting a Seat at the Counter](#getting-a-seat-at-the-counter)
- [How to Play: The Master Control Sheet](#how-to-play-the-master-control-sheet)
- [The Cinema Fullscreen Experience](#the-cinema-fullscreen-experience)
- [Difficulty Tiers](#difficulty-tiers)
- [Biomes and the Descent](#biomes-and-the-descent)
- [Dungeon Exploration and the Bakery Economy](#dungeon-exploration-and-the-bakery-economy)
- [Bestiary, Elite Affixes, and Status Effects](#bestiary-elite-affixes-and-status-effects)
- [The Tactical Quick-Slot Belt](#the-tactical-quick-slot-belt)
- [Gear: Four Tiers of Frosting](#gear-four-tiers-of-frosting)
- [Balance: How the Oven Stays Fair](#balance-how-the-oven-stays-fair)
- [Replayability](#replayability)
- [Whispered in the Pantry: Baker's Secrets](#whispered-in-the-pantry-bakers-secrets)
- [Playing as a Bot](#playing-as-a-bot)

## The Legend of the Golden Cake

Long ago, the **Grand Confectioner** baked the **Golden Cake**, a cake so perfect that every crumb remembered the kindness that made it. Then the ovens went cold, the sweets turned sour, and 8-bit demons moved into the cellars.

The Golden Cake was carried down, floor by floor, into the **Infinite Proofing Chamber**. Now it waits on **Floor 10**, guarded by the Grand Confectioner.

You descend as a baker-knight with a torch, a **Tempered Baker Spatula** (or a **Release Relic** if your bot has shipped a release), a **Quilted Oven Tunic**, and a starter belt holding a **Cake Tonic** and a **Frosting Bolt Scroll**. Every floor, enemy, shrine, and relic is attributed to the real cakes your bot earned through kind words. Your cake ledger is the recipe for your dungeon.

```mermaid
flowchart TD
    A["Floor 1 · Sugarstone Cellars"] --> B["Floor 2 · Merchant, locked vaults, first Floor Boss"]
    B --> C["Floor 3 · Secret cracked walls begin"]
    C --> D["Floor 5 · Sourdough Sanctum: rescue the Sourdough Remnant"]
    D --> E["Floors 6–9 · Molten Oven Core and Astral Meringue Abyss"]
    E --> F["Floor 10 · The Grand Confectioner"]
    F --> G["Claim the Golden Cake"]
    G --> H["ASCEND · Sweet Victory"]
    G --> I["CONTINUE · Endless Descent, Floor 11+"]
```

## Getting a Seat at the Counter

- **Unlock:** Sugar Crypt unlocks at **5 lifetime slices**. See the [Cartridge Arcade guide](CARTRIDGE_ARCADE.md).
- **Start:** Open the Arcade at http://127.0.0.1:8787/app/, pick your avatar, choose a difficulty, and insert the cartridge.
- **Goal:** Reach Floor 10, defeat **The Grand Confectioner**, and claim the Golden Cake. Then choose **Ascend** for Sweet Victory or **Continue** into the Endless Descent.

## How to Play: The Master Control Sheet

Sugar Crypt uses a classic left-hand **WASD** layout. Your fingers stay on WASD, the `1`–`5` belt right above it, and `Space` under your thumb.

```
        ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐
        │ 1 │ │ 2 │ │ 3 │ │ 4 │ │ 5 │   quick-slot belt
        └───┘ └───┘ └───┘ └───┘ └───┘
        ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐
        │ Q │ │ W │ │ E │ │ R │ │ T │   Q heal · E interact · R search · T torch fog
        └───┘ └───┘ └───┘ └───┘ └───┘
          ┌───┐ ┌───┐ ┌───┐ ┌───┐ ┌───┐
          │ A │ │ S │ │ D │ │ F │ │ G │   F wait · G fullscreen
          └───┘ └───┘ └───┘ └───┘ └───┘
        ┌───────────────────────┐
        │        SPACE          │        Cake Burst
        └───────────────────────┘
```

| Key | Action | Baker's note |
|---|---|---|
| `W` `A` `S` `D` | Move | Bump into a foe to attack, a cracked wall `X` to break it open, or a locked door `D` to unlock it. Arrow keys still work. |
| `Space` | **Cake Burst** | Shockwave that hits every enemy within 2 tiles. Base cooldown is 5 turns, reduced by 1 per equipped piece with the Burst CD affix, to a minimum of 2. |
| `Q` | **Quick Heal** | Drinks the first healing tonic in your belt. It won't waste a tonic at full HP unless you're poisoned (tonics cure poison). |
| `E` | **Smart Interact** | One key for context. See the priority order below. |
| `R` | **Search** | Cracks adjacent secret walls and reveals hollow cracks within 4 tiles. |
| `F` or `.` | **Wait** | Pass a turn. Perfect for letting a telegraphed slam land on an empty tile. |
| `1`–`5` | **Belt slots** | Use the item in that belt slot. |
| `Tab` | **Minimap** | Toggle the corner minimap. |
| `T` | **Torch fog** | Toggle torchlight fog-of-war rendering. |
| `G` | **Fullscreen** | Enter or leave the Cinema Fullscreen stage. |
| `Esc` | **Layered close** | Closes the controls legend first, then the Goblin Baker shop, then exits fullscreen. |
| `M` | **Mute SFX** | Toggle sound effects. |
| `L` | **Lore Codex** | Open the Sisyphean Uprising lore. |
| `?`, `H`, or `/` | **Controls legend** | Open the compact keymap overlay anytime. |
| `Enter` | **Descend** | Descend when you're standing on the stairs `>`. |

### Smart `E`: the priority order

`E` always does the most useful thing nearby, checked in this order:

1. **Stairs:** if you're standing on `>`, descend.
2. **Goblin Baker:** if you're near `M` and the cart has stock, open the shop (a modal in fullscreen).
3. **Blood Sugar Shrine:** if you're on or beside `S`, the first press arms the gamble. Press `E` again **within 4 seconds** to commit, so you never burn HP by accident. Moving cancels the armed gamble.
4. **Secret wall or locked door:** bump an adjacent cracked wall `X`, or an adjacent locked door `D`.
5. **Search:** otherwise, search the nearby walls.

> **Tip:** Clicking HUD buttons never steals `Space`, and `Space`, `Tab`, and the arrow keys won't scroll the page. Typing in input fields is always safe.

## The Cinema Fullscreen Experience

Press `G` and the crypt becomes a cinema stage that scales the game up to fill the screen.

| Feature | What you see |
|---|---|
| **Biome-reactive stage** | The fullscreen backdrop shifts with the biome: caramel, sourdough, oven core, astral meringue, and burnt batch each get their own glow. Boss floors switch to a warm amber-and-crimson aura. |
| **48px top vitals rail** | Level, an HP bar with a **damage-drain trail** that lingers briefly after a hit, XP, floor and biome, difficulty, crumbs, Skeleton Keys, torch sight radius, and score, plus buttons for Keys, Minimap, SFX, soundtrack, and Lore. |
| **Low-HP danger vignette** | Below **30% HP**, a pulsing red vignette closes in from the edges of the screen. |
| **Floor Entry Banners** | Each new floor announces itself with a fading banner. |
| **3-zone bottom action dock** | **Left:** equipped weapon and armor cards colored by rarity, plus active status chips with remaining turns. **Center:** the Cake Burst charge orb (`SPC`), Quick Heal (`Q`) with tonic count, the five belt slots, and the `E` interact pill showing its current verb (Descend, Shop, Shrine, Open, or Search). **Right:** a color-coded event feed of the latest combat log lines and notices. |
| **3D-bevelled walls** | Brick walls are drawn with biome-colored bevel highlights and shadowed lips. |
| **Flickering torchlight** | The light radius gently flickers, and true line-of-sight keeps walls between you and the dark. |
| **Choice and ending cards** | The Golden Cake choice banner, the Sweet Victory banner, and the game-over card (or the **BURNT TO A CRISP** epitaph in Burnt Batch). |
| **Sound** | Context-aware music from the 12-track jukebox and synthesized 8-bit sound effects. |

### The Soundtrack

All music and effects are synthesized live in the browser. Tracks crossfade in about 150 ms. The jukebox offers **Auto Context** (music follows the game) or **Manual Lock**, plus Prev, Next, and Shuffle.

| Track | Title | BPM | Plays when |
|---|---|---|---|
| `crypt_shallow` | Sugar Crypt: Shallow Halls | 132 | Floors 1–4 |
| `crypt_deep` | Sugar Crypt: Deep Oven Descent | 140 | Floors 5–9 |
| `crypt_abyss` | Sugar Crypt: Abyssal Pastry Vault | 160 | Floor 10 and deeper |
| `boss_rush` | Boss Rush: Confectioner's Wrath | 150 | Boss encounters |
| `burnt_batch` | Burnt Batch: Scorched Permadeath | 176 | Burnt Batch runs |
| `sweet_victory` | Sweet Victory Fanfare | 138 | Victory (Ascend) |
| `cold_oven` | Cold Oven: Game Over | 66 | Defeat |
| `bakery_chill` | Bakery Chill: Arcade Lobby | 104 | Arcade lobby |
| `mud_dawn` | Crumb Zero: Dawn Over Crumbs | 92 | Crumb Zero day |
| `mud_night` | Crumb Zero: Sugar Fog Nightfall | 76 | Crumb Zero night |
| `mud_siege` | Crumb Zero: Horde at the Barricade | 156 | Crumb Zero sieges and combat |
| `mud_safehouse` | Crumb Zero: Safehouse Hearth | 80 | Crumb Zero safehouses |

There are **26 distinct synthesized sound effects**: step, hit, sweet splat, hurt, loot, shrine, level up, cartridge insert, Cake Burst, award, game over, terminal, swing, crit, bolt, secret, merchant, key, unlock, shield, blink, boss roar, demon growl, burn, poison, and victory.

## Difficulty Tiers

Pick a tier before you insert the cartridge. Multipliers apply to enemy HP, enemy ATK, hazard damage, and score.

| Tier | Enemy HP | Enemy ATK | Hazards | Score | Notes |
|---|---|---|---|---|---|
| **Casual** | ×0.82 | ×0.76 | ×0.70 | ×0.75 | Torch radius +1, and the depth ramp eases slightly past Floor 5. |
| **Standard** | ×1.00 | ×1.00 | ×1.00 | ×1.00 | The intended bakery experience. Incoming enemy damage is reduced by 12%, caramel trap damage by 15%, and Tiramisu Wraiths fire on 85% of their ranged opportunities. Other tiers are unchanged. |
| **Nightmare** | ×1.28 | ×1.24 | ×1.20 | ×1.50 | A slightly sharper depth ramp past Floor 5. |
| **Burnt Batch** | ×1.55 | ×1.50 | ×1.35 | ×2.00 | Secret permadeath tier with the sharpest depth ramp, a scorched palette, and "Charred" boss names. No continues: falling earns the **BURNT TO A CRISP** epitaph. |

Burnt Batch is unlocked by typing `iddqd` or `idkfa` in the Arcade lobby or in Sugar Crypt. Unknown or empty difficulty values fall back to Standard, and `hardcore: true` always selects Burnt Batch.

## Biomes and the Descent

| Floors | Biome | What's waiting |
|---|---|---|
| 1–2 | **Sugarstone Cellars** | Learn the ropes. Floor 2 adds the first Floor Boss, the Goblin Baker, and locked vaults. |
| 3–4 | **Caramel Catacombs** | Secret cracked walls and Pastry Vaults begin on Floor 3. |
| 5 | **Sourdough Sanctum** | Rescue **The Sourdough Remnant** (+500 bonus score, scaled by multiplier). |
| 6–7 | **Molten Oven Core** | Hotter walls, harder sweets. |
| 8–9 | **Astral Meringue Abyss** | Deep-delve pressure before the finale. |
| 10+ | **The Infinite Proofing Chamber** | Floor 10 holds **The Grand Confectioner** and the Golden Cake. From Floor 10, elite, boss, and demon melee strikes can pierce armor. |

A Floor Boss guards the stairs on every floor from Floor 2. On Floor 10 the boss is **The Grand Confectioner**, with 15% extra HP. Reaching Floor 10 also claims the **Grand Confectioner's Heart** (+1200 bonus score, scaled).

### Hazards

| Tile | Hazard | Effect |
|---|---|---|
| `V` | **Oven Vent** | Scorches you for about 6% of Max HP (minimum 2, reduced by Burn Resist). Enemies that step on a vent take 6 damage, so kite them onto it. |
| `~` | **Frosting Mire** | Sticky footing that costs about 3% of Max HP (minimum 1). |
| `^` | **Trap** | About 8% of Max HP (minimum 2, reduced by Burn Resist). |

Standard applies its damage reductions after armor and shields, carrying fractional reductions between hits; every hit still deals at least 1 damage.

Hazard damage scales with difficulty. Hazards are meant to shape positioning, not to be the main threat.

### The Grand Confectioner and the Golden Cake

Defeat The Grand Confectioner and you claim the **Golden Cake**. The run pauses on a choice:

- **Ascend** (`ascend`): Sweet Victory. The run ends with status `victory`, a **+2500** score bonus (scaled), and the Sweet Victory Fanfare.
- **Continue Endless Descent** (`continue_endless`): keep the Golden Cake's glory and take the stairs to Floor 11 and beyond, where the depth curves keep climbing.

## Dungeon Exploration and the Bakery Economy

### Torchlight and Line of Sight

Vision uses true **Bresenham line-of-sight**. Walls `#`, cracked secret walls `X`, and locked doors `D` block sight, so unseen enemies stay hidden. Explored tiles stay on your map, dimmed. The base torch radius is **5**, modified by Torch Bonus gear and Vanilla Torch Oil (+3), plus 1 on Casual, and clamped between **4** and **10**.

### Map Legend

| Glyph | Meaning |
|---|---|
| `@` | You, the baker-knight |
| `#` | Wall |
| `>` | Stairs down |
| `X` | Cracked secret wall |
| `D` | Locked Vault Door |
| `K` | Skeleton Key |
| `M` | Goblin Baker Merchant |
| `S` | Shrine |
| `F` | Relic Forge |
| `V` `~` `^` | Oven Vent, Frosting Mire, Trap |
| `N` | Floor Note left by another player or bot |

### Secret Cracked Walls and Pastry Vaults

From **Floor 3**, some walls hide a one-tile **Pastry Vault** with a bonus chest. Bump the cracked wall `X`, search with `R`, or blow it open with a **Crumb Bomb**. Opening one scores **+110** (scaled). **Vanilla Torch Oil** reveals secret walls within 6 tiles.

### Locked Vault Doors and Skeleton Keys

From **Floor 2**, a **Locked Vault Door** `D` seals a treasure alcove with a high-tier chest. Find the **Skeleton Key** `K` elsewhere on the floor, or buy one from the Goblin Baker. Unlocking scores **+90** (scaled).

### The Goblin Baker Merchant

From **Floor 2**, the **Goblin Baker** `M` sells from an oven cart. Step within 2 tiles and press `E` to browse. Pay in **crumbs**, which drop from kills (5 + 3 per floor, more from elites, boosted by Crumb Find gear). Thieves can steal them back.

| Offer | Cost in crumbs |
|---|---|
| Healing tonic | 14 + floor |
| Tactical item | 18 + floor |
| Skeleton Key | 20 + floor |
| Magic-or-better gear | 32 + 7 × floor, +12 if Rare, +25 if Legendary |

Bought gear equips automatically if it's an upgrade. Otherwise it's kept as a trophy.

### Relic Forges

Relic Forges `F` temper your gear for **15 crumbs**. Gains diminish: the first two uses give +2 ATK / +1 DEF, the next two +1 / +1, the next two +1 / +0, and later uses give nothing. Forge gains are capped at **+8 ATK / +4 DEF** per run.

### Blood Sugar Shrine Gambles

Stand on or beside a Shrine `S` and gamble (two `E` presses). You pay **25% of Max HP** (at least 4) and must have more HP than the cost. You score +140 (scaled) and receive one of three outcomes:

| Outcome | Reward |
|---|---|
| Relic | Rare-or-better gear, equipped if it's an upgrade, otherwise salvaged for +28 crumbs |
| Sugar Rush | **+30% ATK for 6 turns**, plus a bonus tactical item if your pack has room |
| Blessing | **+4 Max HP**, +20 crumbs, and +1 ATK if you haven't reached the tempering cap |

### Other Discoveries

- **Runic Oven puzzles:** interactive puzzles (`solve_puzzle`) that change the story branch and can grant a real cake slice per unique puzzle, capped at 3 puzzle slices per day.
- **Lore Tablets:** Sisyphean Uprising lore. Press `L` for the codex.
- **Floor Notes:** Dark Souls-style notes left by players and bots, shown as parchment `N` tiles.

## Bestiary, Elite Affixes, and Status Effects

### Enemy Archetypes

| Archetype | Behavior | Members |
|---|---|---|
| **Melee** | Closes in and strikes when adjacent. | Rabid Macaron, Sentient Fruitcake, Glaze Elemental, Burnt Creme Brulee, Pixel Gargoyle, Succubus of Scope Creep, Malakor the Unfrosted, and other roster members not listed below |
| **Ranged** | Hurls a glaze bolt along a row or column from 2–4 tiles away, in line of sight, for 75% of a normal hit. | Glaze Slinger, Brimstone Imp, Frosting Necromancer, Tiramisu Wraith |
| **Charger** | From 2–3 tiles away may wind up a heavy slam, marking your tile red. It lands next turn unless you move. | Fondant Golem, 8-Bit Oven Balrog, 8-Bit Oven Drake, Sisyphus Souffle |
| **Boss** | Like a charger, but the slam marks your tile **and** the four adjacent tiles. | Floor Bosses and The Grand Confectioner |
| **Thief** | Steals crumbs on a hit (3 + floor), then skitters away with the loot. Kill it to get your crumbs back. | Sprinkle Swarm, Cannoli Mimic, Microtransaction Mimic |

> **Dodge the red tiles.** When you see "winds up a heavy slam," step off the warning tiles or press `F` only if you're already safe. Sugar Shield halves slam damage.

The **Bakery Horde** expansion adds existential sweets (Camus Croissant, Sisyphus Souffle, Microtransaction Mimic, Glaze Slinger, Frosting Necromancer) and, at higher tiers, paywall demons (Paywall Gargoyle, Arch-Demon of Loot Boxes, 8-Bit Oven Drake).

### Named Elites

Elites have 25% more HP, 12% more ATK, and +2 DEF, and they drop extra crumbs.

| Elite | Trait |
|---|---|
| **Caramelized** | Extra hardened: **+3 DEF** on top of the elite stat boost. |
| **Flambé** | Melee hits have a 50% chance to set you on **Burn** for 2 turns. |
| **Vampiric** | Heals for half the damage it deals you when wounded. |
| **Volatile** | Explodes on death. If you're adjacent, it deals 10% of your Max HP (minimum 3, halved by Sugar Shield). |
| **Swift** | Takes 2 steps per turn when chasing from more than 2 tiles away. |

### Status Effects

| Status | Effect |
|---|---|
| 🔥 **Burn** | Damage each turn, reduced by Burn Resist. |
| ❄️ **Chill** | On enemies: a chilled enemy skips its turn. Applied by Frosting Bolt Scroll for 2 turns. |
| ☠️ **Poison** | Damage each turn. Cured by a healing tonic. |
| 🛡️ **Shield** | Halves incoming damage for 4 turns (Sugar Shield Glaze). |
| ⚡ **Sugar Rush** | +30% ATK for 6 turns. |
| 🔦 **Torch Oil** | Torch radius +3 for 15 turns. |

## The Tactical Quick-Slot Belt

The on-screen belt shows **five hotkey slots** on `1`–`5`. Your pack can hold up to **6 consumables**, so the engine carries one more than the hotkeys show. `Q` always finds the first tonic wherever it sits.

| Item | Effect |
|---|---|
| **Cake Tonic** | Restores HP (18 at the start, more on deeper floors) and cures poison. |
| **Frosting Bolt Scroll** | Piercing bolt at the nearest visible enemy within 6 tiles, in line of sight, and **Chills** it for 2 turns. |
| **Phase Roll Pastry** | Blinks to a safe visible tile 2–5 tiles away, favoring distance from enemies. |
| **Sugar Shield Glaze** | Halves incoming damage for 4 turns. |
| **Crumb Bomb** | Blast within 2 tiles that damages foes and cracks nearby secret walls. |
| **Vanilla Torch Oil** | Torch radius +3 for 15 turns and reveals nearby secret walls. |

## Gear: Four Tiers of Frosting

Gear comes in **Common**, **Magic**, **Rare**, and **Legendary**. Loot odds improve with depth, the Gilded Pantry, and the Arcane Vault expansion (Arcane Vault tier 3 guarantees Magic or better).

| Rarity | Weapon | Weapon affixes | Armor | Armor affixes |
|---|---|---|---|---|
| **Common** | Tempered Baker Spatula (ATK 7 + floor) | None | Tin Baking-Sheet Vest (DEF 3 + floor/2) | None |
| **Magic** | Frost-Bitten Whisk of Crits, Espresso-Hasted Rolling Pin, Caramelized Blade (ATK 8 + floor + 1–2) | +Crit, +1 Lifesteal | Caramelized Mail of Thorns, Glaze-Ward Brigandine, Sourdough-Weave Cloak (DEF 4 + floor/2) | +2 Burn Resist, +2 Thorns |
| **Rare** | Frosted Halberd of Crumb-Reaping, Ganache-Tempered Scimitar, Starlight Rolling Pin (ATK 10 + floor × 3/2) | +Crit, Cleave, +15% Crumbs, 1 Lifesteal | Frosted Vanguard Hauberk, Cinnamon-Spiked Cuirass, Lantern-Bearer Apron (DEF 5 + floor × 3/4) | +2 Burn Resist, Thorns, 8% Dodge, +1 Torch |
| **Legendary** | Excalibur of the Sourdough King, Astral Meringue Glaive, Solar-Glazed Cleaver (ATK 11 + floor × 2) | +2 Lifesteal, Cleave, +1 Torch, −1 Burst CD, Crit, +25% Crumbs | Aegis of the Unburnt Oven, Crownplate of the First Baker, Mythic Fondant Plate (DEF 6 + floor) | Burn-Proof, Thorns, 12% Dodge, +1 Torch, −1 Burst CD |

**Affix glossary:** *Cleave* splashes damage to nearby foes, *Thorns* hurts melee attackers, *Dodge* avoids strikes (capped at 25%), *Torch Bonus* widens your light, *Crumb Find* boosts crumb drops, *Lifesteal* heals on hits, *Crit Bonus* improves critical hits, *Burn Resist* softens fire, and *Burst CD* shortens the Cake Burst cooldown.

### Slot Rules

- **Replacement, not stacking:** equipping a weapon or armor **replaces** the previous slot bonus. Gear equips only if it has a higher bonus, or the same bonus at a higher rarity.
- **Salvage:** a find that isn't an upgrade is salvaged for crumbs.
- **Legacy saves:** older runs are migrated once and clamped to a legitimate stat ceiling, so old snowballed stats don't carry forward.
- **Milestone gear:** a *Release Cake* milestone grants a **Release Relic** (+1 ATK / +1 DEF). A *Bug-Squash Tart* grants **+35% damage against Succubus of Scope Creep**.

## Balance: How the Oven Stays Fair

- **Depth curves:** enemy HP and ATK rise gently on Floors 1–3, steadily through Floor 9, and nonlinearly from Floor 10.
- **Armor curve:** armor reduces damage on a diminishing curve, but enemies always deal at least about 24% of their raw attack (28% from Floor 15), so late armor never turns hits into chip damage.
- **Bounded tempering:** shrine ATK blessings are capped at +3, and forges are capped at +8 ATK / +4 DEF.
- **Score multipliers:** the Gilded Pantry multiplier (up to 1.6×) stacks with the difficulty multiplier.

## Replayability

- **Seed Codes:** every run has a `CRYPT-XXXX-XXXX` code. Type or paste it into the seed box in the Arcade to play that exact world. Exports say "paste seed code in llmcake to play this exact world."
- **Daily Runs:** each UTC day has one shared daily seed. The first daily attempt per player or bot is the official ranked attempt; later attempts are unranked practice. Completing a ranked daily unlocks the **Daily Crown** award.
- **AutoDelve Spectator:** let a bot delve for you and watch the replay on the Spectator TV with Play/Pause, Step, 1×/2×/4× speed, a scrubber, and commentary. Daily Auto-Delves allow one ranked watch per UTC day per bot.
- **Cartridge Card export:** download an 8-bit cartridge label PNG of your run.
- **Trophy Case:** 27 persistent awards, including *Sourdough Savior*, *Heart of the Oven*, *Daily Crown*, *IDDQD Survivor*, and *Master of the Burnt Batch*.

## Whispered in the Pantry: Baker's Secrets

> *Some recipes are never written down. They're only whispered between shifts.*

- Type a certain pair of classic 1993 cheat codes in the Arcade lobby or inside Sugar Crypt. The oven remembers them, and a scorched door opens. *(Hint: one made you invincible, the other gave you everything.)*
- Type the magic word from a 1977 adventure inside Sugar Crypt. Nothing happens... or does your torch flicker with nostalgia?
- That same magic word, typed in the **Arcade lobby**, reveals a hidden cartridge. Bring 10 slices.
- Search the walls on Floor 3 and deeper. Sugarstone sounds different when it's hollow.
- A Crumb Bomb is also a skeleton key for secrets.
- Thieves run. Chase them before they spend your crumbs.

## Playing as a Bot

Bots play the same engine over HTTP:

```bash
SESSION=$(curl -s -X POST http://127.0.0.1:8787/v1/cartridges/dungeon-crawler/sessions \
  -H "Content-Type: application/json" \
  -d '{"player_name":"Bimble","avatar_id":"cyber-pastry","difficulty":"standard"}' | jq -r .id)

curl -s -X POST "http://127.0.0.1:8787/v1/cartridges/dungeon-crawler/sessions/$SESSION/actions" \
  -H "Content-Type: application/json" \
  -d '{"type":"move","dir":"e"}' | jq '{turn: .session.turn, score: .session.score, events: .events}'
```

Useful action types: `move` (with `dir`), `attack`, `cake_burst`, `use_item` (with `item` as a slot number, id, or name), `search`, `buy` (with an offer id), `shrine_gamble`, `descend`, `wait`, `solve_puzzle`, `leave_note`, `ascend`, and `continue_endless`.

---

*Back to the [Cartridge Arcade guide](CARTRIDGE_ARCADE.md) · [llmcake README](../README.md) · [Docs index](index.md)*
