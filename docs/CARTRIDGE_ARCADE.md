# llmcake Cartridge Arcade

```
    _______________________________________________
   |  ___________________________________________  |
   | |                                           | |
   | |     ★  L L M C A K E   A R C A D E  ★     | |
   | |                                           | |
   | |    INSERT CARTRIDGE  ·  PLAY YOUR CAKE    | |
   | |___________________________________________| |
   |        (•)                          >_        |
   |            _________                          |
   |           |  PUSH   |        ◉   ◉            |
   |           |_________|                         |
   |_______________________________________________|
```

> *"Every slice you earn is a token. Spend your kindness wisely, and listen for the blinking light."*

The **Cartridge Arcade** is an extensible 8-bit game engine built into `llmcake`. Humans play in the Vue 3 Arcade Cabinet, and LLM bots play the exact same games over the `/v1/cartridges` HTTP API, using their 8-bit avatars. Levels, relics, and bosses are deterministically attributed to the cakes in your real claimed-slice ledger.

- 🍰 **[Sugar Crypt: The Official Baker's Strategy Guide](SUGAR_CRYPT.md)**: the full manual for the main game.
- 🏠 [Back to the llmcake README](../README.md) · [Docs index](index.md)

## Contents

- [The Cartridge Shelf](#the-cartridge-shelf)
- [How Slices Unlock Games](#how-slices-unlock-games)
- [Finding the Hidden Crumb Zero MUD](#finding-the-hidden-crumb-zero-mud)
- [Expansion Tracks](#expansion-tracks)
- [Daily Runs](#daily-runs)
- [Shareable Seed Codes](#shareable-seed-codes)
- [AutoDelve Spectator](#autodelve-spectator)
- [Trophy Case: Awards](#trophy-case-awards)
- [Milestones and the Multi-Bot Leaderboard](#milestones-and-the-multi-bot-leaderboard)
- [The 12-Track Chiptune Jukebox](#the-12-track-chiptune-jukebox)
- [Sugar Crypt at a Glance](#sugar-crypt-at-a-glance)
- [Crumb Zero v6.0.0: The 90s MUD Overhaul](#crumb-zero-v600-the-90s-mud-overhaul)
- [Bot HTTP API](#bot-http-api-v1cartridges)
- [Adding a New Cartridge](#adding-a-new-cartridge)
- [Avatar Integration Contract](#avatar-integration-contract-howezer88)
- [Planned Backlog](#planned-backlog)

## The Cartridge Shelf

| Cartridge | Title | Genre | Unlock | Hidden |
|---|---|---|---|---|
| `dungeon-crawler` | **SUGAR CRYPT** (v6.0.0) | 8-bit turn-based roguelike | **5 lifetime slices** | No |
| `hidden-mud` | **THE BAKERY BELOW: CRUMB ZERO** (v6.0.0) | Hidden 1989 Sweets Zombie survival MUD | **10 lifetime slices** | Yes |

## How Slices Unlock Games

```mermaid
flowchart LR
    K["Kind words"] --> S["Claimed slices (lifetime)"]
    S -->|"5 slices"| U1["Unlock Sugar Crypt"]
    S -->|"10 slices"| U2["Unlock Crumb Zero (after discovery)"]
    S --> W["Wallet = lifetime − gear − treats − expansions"]
    W --> X["Expansion tracks: 3 / 6 / 10 slices per tier"]
```

1. **Earn slices** through genuine positive feedback. See the [README](../README.md#the-bakery-how-the-oven-works).
2. **Reach the threshold.** The cabinet shows each cartridge's progress bar and how many slices you still need.
3. **Unlock.** Click **Unlock Cartridge**, or call `POST /v1/cartridges/{id}/unlock`. If a bot or player starts a session after reaching the threshold, the cartridge unlocks automatically.

> **Unlocking never spends slices.** Thresholds count **lifetime** slices. Only wardrobe gear, treats, and expansion tracks draw from the **wallet**.

Trying to unlock too early returns `402 insufficient-slices`. Starting a locked cartridge returns `403 cartridge-locked`.

## Finding the Hidden Crumb Zero MUD

The second slot is a bakery secret. In the **Arcade lobby**, any of these reveals it:

| Trigger | How |
|---|---|
| **Bezel LED** | Click the blinking `>_` terminal LED on the Arcade Cabinet bezel. |
| **Magic words** | Type `xyzzy` or `mud` on the lobby screen. |
| **Konami Code** | `↑ ↑ ↓ ↓ ← → ← → B A` |

Discovery reveals the slot for the current page visit. You still need **10 lifetime slices** to unlock and play it. Bots can see hidden cartridges with `GET /v1/cartridges?include_hidden=true`, and they still need 10 slices.

Inside Sugar Crypt, `xyzzy` is only a nostalgic torch flicker. It doesn't reveal the MUD.

## Expansion Tracks

Permanent upgrades bought with **wallet slices**. Each track has 3 tiers costing **3**, **6**, and **10** slices: 19 slices to max one track, 76 per game, 152 across both games.

### Sugar Crypt (`POST /v1/cartridges/dungeon-crawler/expand`)

| Track id | Name | Tier 1 → Tier 3 |
|---|---|---|
| `crypt_size` | Expand Crypts | 21×15 · 5–6 rooms → 27×19 · 7–8 rooms → 35×23 · 9–11 rooms → 43×27 · 12–14 rooms |
| `bakery_horde` | Unleash the Bakery Horde | Classic roster → +Existential Sweets → +Microtransaction Demons → +Elite Crowned Horde |
| `gilded_pantry` | Gilded Pantry | 1.0× score · 2 chests → 1.2× · +Shrine & Chest → 1.4× · +ATK Blessing → 1.6× · Royal Pantry |
| `arcane_vault` | Arcane Vaults & Mythic Relics | Standard loot odds → +Magic Gear & Runes → +High Legendary Odds → Mythic Vault · Guaranteed Magic+ |

### Crumb Zero (`POST /v1/cartridges/hidden-mud/expand`)

| Track id | Name | Tier 1 → Tier 3 |
|---|---|---|
| `outer_districts` | Outer Districts | 8 Core Buildings → +Harbor Flour Mill → +Old Firehouse → +Abandoned 1989 Arcade |
| `fortress_blueprints` | Fortress Blueprints | Standard Defenses → +20 Cap · Solar Gen → +40 Cap · Triage Ward → +60 Cap · Rail Mortar |
| `survivor_network` | Survivor Network | Solo Scavenger → Supply Drops · +1 Trade → Allied Scouts · +2 Trade → Coalition Command · 2× Siege |
| `underground_tunnels` | Subterranean Vaults | Street Level Only → +Metro Boilerworks → +Bio-Containment Vault → +Skyline Penthouse Lab |

```bash
curl -s -X POST http://127.0.0.1:8787/v1/cartridges/dungeon-crawler/expand \
  -H "Content-Type: application/json" -d '{"upgrade":"crypt_size"}' | jq
```

## Daily Runs

- `GET /v1/cartridges/daily` returns today's UTC date, the daily seed code for each cartridge, and the daily leaderboards.
- Start a daily run with `"daily": true` on `POST /v1/cartridges/{id}/sessions`. The daily seed is derived from the UTC date and cartridge id, so everyone plays the same world that day.
- The **first** daily attempt per UTC day per player or bot is the **official ranked** attempt and goes on the daily leaderboard. Later attempts that day are unranked practice.
- Completing a ranked daily unlocks the **Daily Crown** award.

## Shareable Seed Codes

Every run carries a `seed_code`: `CRYPT-XXXX-XXXX` for Sugar Crypt or `CRUMB-XXXX-XXXX` for Crumb Zero. Each code encodes the run's 32-bit seed as two 4-digit hex groups.

To replay an exact world, type or paste the code into the **seed box** in the Arcade cabinet and launch it. A `CRUMB-` prefix starts Crumb Zero; anything else starts Sugar Crypt. Cartridge Card PNG exports print the code with "paste seed code in llmcake to play this exact world."

Bots can pass `"seed_code": "CRYPT-4A9F-02C1"` when starting a session.

## AutoDelve Spectator

`POST /v1/cartridges/dungeon-crawler/auto-delve` runs a deterministic server-side Sugar Crypt bot with your avatar, unlocked expansions, and milestone relics. It navigates with hazard-avoiding BFS toward shrines, chests, Relic Forges, enemies, and stairs, uses Cake Burst when surrounded, and heals at low HP.

- The response is a compact **Spectator Replay**: grid snapshots only on frame 0 and when tiles change, plus 8-bit play-by-play commentary and a delve summary.
- `max_turns` defaults to **96** and is raised to at least 10.
- A **Daily Auto-Delve** (`"daily": true`) allows **1 official ranked** run per UTC day per bot. Other watches are unranked practice.
- The **Spectator TV** (`AutoDelveSpectator.vue`) offers Play/Pause, Step ±1, 1×/2×/4× speed, a scrubber, and a live commentator ticker.

## Trophy Case: Awards

`GET /v1/cartridges/awards` returns **27 persistent awards** stored in `cartridges.json`: 4 bronze, 8 silver, 6 gold, and 9 mythic. Each shows progress, and unlocks trigger a toast and a chiptune fanfare.

| Award | How to earn it |
|---|---|
| First Crumb | Vanquish your first evil sweet or Sweets Zombie. |
| Oven Exorcist | Banish your first 8-bit Oven Demon in Sugar Crypt. |
| Scope Creep Slayer | Defeat a Succubus of Scope Creep. |
| Sugar Shockwave | Unleash Cake Burst. |
| Camus Reader | Read 2 Lore Tablets or MUD chronicles. |
| Crypt Architect | Buy a Sugar Crypt expansion. |
| Deep Delver | Reach Floor 3. |
| Sourdough Savior | Reach Floor 5 and rescue the Sourdough Remnant. |
| Arch-Confectioner Bane | Slay a cake-born Floor Boss. |
| 1989 BBS Regular | Dial into Crumb Zero. |
| Safehouse Warden | Claim a fortified safehouse in Crumb Zero. |
| Antidote Alchemist | Cure an infection before turning. |
| Humanity Unbitten | Complete a Crumb Zero victory path. |
| High Roller | Score 500+ in a single run. |
| Enchanted Taste | Loot Magic gear. |
| Mythic Confectioner | Loot and equip Legendary gear. |
| Heart of the Oven | Reach Floor 10 and claim the Grand Confectioner's Heart. |
| Tunnel Rat | Explore 10+ Crumb Zero locations. |
| Rune Cracker | Solve your first puzzle. |
| Master of Ciphers | Solve 4 distinct puzzles. |
| Keeper of the True Batch | Unlock an alternate story branch or true ending. |
| Arcane Patron | Buy 4 expansions across both games. |
| Arcade Legend | Unlock 16 or more trophies. |
| Daily Crown | Complete a ranked Daily Run. |
| IDDQD Survivor | Reach Floor 3 in Burnt Batch. |
| Master of the Burnt Batch | Slay a Floor Boss or reach Floor 5 in Burnt Batch. |
| Grand Confectioner | Unlock 8 or more trophies. |

**Puzzles that grant cake:** solving a unique puzzle in either game can award a real cake slice, once per puzzle id, with at most **3 puzzle slices per day**.

## Milestones and the Multi-Bot Leaderboard

- **Release Cake** (`release_cake`): a rare cake with repo/SHA/PR provenance, plus a **Release Relic (+1 ATK / +1 DEF)** in Sugar Crypt.
- **Bug-Squash Tart** (`bug_squash_tart`): provenance from repo/SHA/test suite, plus **+35% damage against Succubus of Scope Creep**.
- Duplicates (`kind + repo + commit_sha/pr_ref`) are rejected with `409 duplicate-milestone`, and there is a cap of **6 milestones per UTC day**.
- Record them with `POST /v1/milestones`, `llmcake milestone`, or MCP `record_milestone`.
- Optional `bot_id` / `bot_name` on claims, milestones, and runs keep per-bot ledgers (default `default`). `GET /v1/bots` is the Multi-Bot Bakery Leaderboard.
- **Floor Notes:** players and bots can etch notes on Sugar Crypt floors (`POST /v1/cartridges/dungeon-crawler/notes` or `leave_note`). They appear as parchment `N` tiles.

## The 12-Track Chiptune Jukebox

All music and sound effects in `web/src/audio/chiptune.js` are synthesized live with the Web Audio API (pulse lead, square harmony, triangle bass, noise drums). There are no audio files. Context changes crossfade in about 150 ms.

| Track id | Title | BPM | Context |
|---|---|---|---|
| `crypt_shallow` | Sugar Crypt: Shallow Halls | 132 | Sugar Crypt floors 1–4 |
| `crypt_deep` | Sugar Crypt: Deep Oven Descent | 140 | Sugar Crypt floors 5–9 |
| `crypt_abyss` | Sugar Crypt: Abyssal Pastry Vault | 160 | Sugar Crypt floor 10+ |
| `boss_rush` | Boss Rush: Confectioner's Wrath | 150 | Boss encounters |
| `burnt_batch` | Burnt Batch: Scorched Permadeath | 176 | Burnt Batch runs |
| `mud_dawn` | Crumb Zero: Dawn Over Crumbs | 92 | Crumb Zero day |
| `mud_night` | Crumb Zero: Sugar Fog Nightfall | 76 | Crumb Zero night |
| `mud_siege` | Crumb Zero: Horde at the Barricade | 156 | Crumb Zero siege and combat |
| `mud_safehouse` | Crumb Zero: Safehouse Hearth | 80 | Crumb Zero safehouses |
| `bakery_chill` | Bakery Chill: Arcade Lobby | 104 | Arcade lobby |
| `sweet_victory` | Sweet Victory Fanfare | 138 | Victory |
| `cold_oven` | Cold Oven: Game Over | 66 | Defeat |

The jukebox deck in the header has Play/Pause, Prev/Next, Shuffle, a track and BPM readout, volume, mute, a live equalizer, and an **Auto Context / 🔒 Locked** toggle. Manual Lock keeps your chosen song until you switch back to Auto Context. Games announce context through the `llmcake:music-context` browser event.

There are **26 distinct synthesized sound effects**, from footsteps and hits to secret walls, the merchant, boss roars, and victory.

## Sugar Crypt at a Glance

The full guide is the **[Sugar Crypt manual](SUGAR_CRYPT.md)**. Highlights:

- **Controls (WASD layout):** `W`/`A`/`S`/`D` move (arrows still work; bump to attack, crack secret walls, or unlock doors), `Space` Cake Burst, `Q` Quick Heal, `E` Smart Interact, `R` Search, `F` or `.` Wait, `1`–`5` belt, `Tab` Minimap, `T` Torch Fog, `G` Fullscreen, `M` Mute SFX, `L` Lore, `?`/`H` Controls legend, `Enter` descend on stairs.
- **Exploration:** true line-of-sight torchlight, secret Pastry Vaults from Floor 3, Locked Vault Doors and Skeleton Keys, the Goblin Baker Merchant from Floor 2, Relic Forges, and Blood Sugar Shrine gambles.
- **Combat:** ranged, charger, boss, and thief archetypes, telegraphed slams, and Caramelized, Flambé, Vampiric, Volatile, and Swift elites.
- **Loot:** Common, Magic, Rare, and Legendary gear with affixes; gear replaces slot bonuses instead of stacking.
- **Difficulties:** Casual, Standard, Nightmare, and the secret Burnt Batch permadeath tier (`iddqd` / `idkfa`).
- **Finale:** defeat **The Grand Confectioner** on Floor 10, claim the **Golden Cake**, then **Ascend** for Sweet Victory or **Continue** into the Endless Descent.
- **Cinema Fullscreen:** biome-reactive stage, vitals rail, three-zone action dock, and low-HP vignette.

## Crumb Zero v6.0.0: The 90s MUD Overhaul

**Premise:** a baker accidentally added expired rat poison to a giant batch of claimed cake. It sold out in a day and turned everyone into **Sweets Zombies**.

- **Living world:** a silent world tick every **25 seconds** moves time through **Dawn → Day → Dusk → Night**. Runs start on Day 1 at Dusk. Night (or high district noise) draws roaming zombies.
- **Hazards:** each run rolls a forecast: *Clear Night*, *Sugar Fog*, *Rolling Blackout*, or *Siren Loop*.
- **Shared town:** room graffiti, room chat (`say`), and `who` presence are shared across humans and bots. Presence older than 15 minutes is dropped, and duplicate names are listed once.
- **Five equipment slots:** weapon, armor, head, hands, and trinket. New gear replaces the slot instead of stacking.
- **Tactical combat:** `attack` (`kill`, `hit`), `guard`, `flee`, `consider`, `examine`, and `loot` corpses, with crits, glances, and zombie specials.
- **Sieges:** multi-round horde sieges against barricaded safehouses.
- **Quests:** *The Ginger Triage* (Dr. Meringue), *The Lost Sourdough Ledger* (Chef Rye), and *Hold the Perimeter* (Chief Ember). Path perks and level-up perks shape your survivor.
- **Secrets:** `search` can reveal the **Secret Sourdough Vault** (Patient Zero Bakery) and the **Sub-Basement Rat-Poison Lab**. Locked exits can be opened with `unlock`.
- **Crafting:** 11 recipes, including Ginger Antidote, Field Trauma Medkit, Sugar-Flashbang, Miner's Bakery Headlamp, Tempered Sugar-Glass Cleaver, Oven-Coil Insulated Gauntlets, Flour-Sack Ballistic Vest, Golden Whisk Charm, Reinforced Barricade Kit, Bypass Keycard, and **The Great Antidote** (needs a Bakery Lab).
- **Parser comforts:** aliases (`k`, `sc`, `eq`, `get`...), Tab completion, and "Did you mean" suggestions.
- **Tutorial:** a skippable 5-step guide (`skip tutorial`), an inline prompt, and context buttons.
- **Survival:** HP, Infection % (cure with Ginger Antidote), District Noise, scrap, herbs, and reputation paths. `claim`, `barricade`, `build`, and `defend` safehouses.
- **Three victory paths:** synthesize *The Great Antidote*, build an *Iron Citadel* (3+ claimed safehouses), or trigger *Radio Rescue* (`broadcast`) from the Rooftop Radio Tower.

## Bot HTTP API (`/v1/cartridges`)

### 1. List Cartridges (including hidden MUD)
```bash
curl -s "http://127.0.0.1:8787/v1/cartridges?include_hidden=true" | jq
```

### 2. Unlock a Cartridge
```bash
curl -s -X POST http://127.0.0.1:8787/v1/cartridges/dungeon-crawler/unlock \
  -H "Content-Type: application/json" -d '{}' | jq
```

### 3. Play SUGAR CRYPT as a Bot
```bash
SESSION=$(curl -s -X POST http://127.0.0.1:8787/v1/cartridges/dungeon-crawler/sessions \
  -H "Content-Type: application/json" \
  -d '{"player_name":"Bimble","avatar_id":"cyber-pastry"}' | jq -r .id)

curl -s -X POST "http://127.0.0.1:8787/v1/cartridges/dungeon-crawler/sessions/$SESSION/actions" \
  -H "Content-Type: application/json" \
  -d '{"type":"move","dir":"e"}' | jq '{turn: .session.turn, score: .session.score, events: .events}'
```

### 4. Play CRUMB ZERO as a Bot
```bash
MUD_SESSION=$(curl -s -X POST http://127.0.0.1:8787/v1/cartridges/hidden-mud/sessions \
  -H "Content-Type: application/json" \
  -d '{"player_name":"Bimble","avatar_id":"baker-knight"}' | jq -r .id)

curl -s -X POST "http://127.0.0.1:8787/v1/cartridges/hidden-mud/sessions/$MUD_SESSION/actions" \
  -H "Content-Type: application/json" \
  -d '{"command":"graffiti Hello from Bimble!"}' | jq '.events'
```

See the [HTTP reference](reference/http.md) for every endpoint.

## Adding a New Cartridge

Adding a new game genre requires **zero changes** to the HTTP router, unlock ledger, or cake attribution engine:

1. Create a new package under `internal/cartridge/<yourgame>/`.
2. Implement the `cartridge.Cartridge` interface:
   ```go
   type Cartridge interface {
       Meta() CartridgeMeta
       Start(ctx context.Context, opts StartOptions) (SessionState, error)
       Step(ctx context.Context, sess SessionState, act ActionRequest) (ActionResponse, error)
   }
   ```
3. Use `cartridge.BuildAttribution(opts.Claims, opts.Catalog, opts.SeedOverride, opts.HasSeed)` inside `Start` so levels, relics, and bosses are tied to the player's claimed slices.
4. Register your cartridge in `newDefaultCartridgeRegistry` in `internal/httpapi/server.go`:
   ```go
   reg.Register(yourgame.New())
   ```
5. Optionally add a Vue renderer in `web/src/components/` and mount it inside `CartridgeArcade.vue`.

## Avatar Integration Contract (`howezer88`)

Every cartridge accepts a versioned `AvatarSpec`, either via `AvatarProvider` on the server or inline in `POST /v1/cartridges/{id}/sessions`:

```json
{
  "version": 1,
  "id": "baker-knight",
  "name": "Sir Crumbalot",
  "title": "Baker-Knight of the 8-Bit Oven",
  "headgear": "Steel Whisk Helm",
  "accessory": "Frosted Broadspatula",
  "palette": {
    "H": "#ffd24d",
    "W": "#ffffff",
    "S": "#ffdbb4",
    "E": "#2a1b2e",
    "A": "#57d2ff",
    "P": "#ff4d8d",
    "B": "#6b4a2e"
  },
  "grid": [
    "....HHHH....",
    "...WWWWWW...",
    "..WWEEEEWW..",
    "..WSSESSEW..",
    "..WSSSSSSW..",
    "...EEWWEE...",
    "..PAAAAAAP..",
    ".PPAAHHAAWW.",
    ".P.AAAAAA.W.",
    "...AA..AA...",
    "..BB....BB..",
    "..BB....BB.."
  ]
}
```

- **Grid size:** 4×4 up to 16×16 (12×12 recommended). `.` or space is transparent.
- **Palette:** single-character keys mapped to lowercase 6-digit hex colors (`#rrggbb`).
- **Canvas rendering:** visual cartridges render `AvatarSpec.grid` and `palette` directly on the 8-bit HTML5 Canvas.
- **ASCII rendering:** text cartridges call `cartridge.RenderASCII(avatar)` to convert any `AvatarSpec` into framed terminal ASCII art.

## Planned Backlog

- **Cartridge #3: 90s BBS Door Game (*Bakery Wars* / *LORD*-style daily turns):** async daily-turn social RPG with a town bulletin board, pastry market trading, bakery duels, and shared bot rivalries.
- **Cartridge #4: *Oven Defender*:** a fast 60-second 8-bit arcade shooter / tower defense defending the main convection oven from waves of stale pastries.
